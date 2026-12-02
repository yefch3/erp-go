package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sgao19/erp-go/services/mail/internal/store"
)

// issue #694：把信拖进文件夹，偶尔报错、信没归进去。
//
// 页面只等十五秒，而挪信要等这个信箱唯一的那条连接——它常常正被后台下载占着。
// 页面等不及走了以后，服务器照样把信挪了，自己的账却因为「调用方已经取消」
// 没记上。这个文件钉的是那之后的每一步：账必须记完；再拖一次不能报失败；
// 没成的要说得出为什么、日志里要查得到。

// scriptedHost 在那台记账的假服务器上加一层戏。
type scriptedHost struct {
	*folderHost
	// beforeMove 在服务器真的挪之前叫一下。页面等不及走了、另一次请求抢先
	// 挪完了，都发生在「排队等连接」这个空当里。
	beforeMove func()
	// rejectMove 设了之后 MOVE 一律用它拒绝。
	rejectMove error
	// beforeFolderOp 同理，给建 / 改名 / 删文件夹用。
	beforeFolderOp func()
	// trashHas 是服务器回收站里最近那些信的 Message-ID。
	trashHas map[string]bool
	// silentMove 是「挪了但不说新号」的服务器：MOVE 回 OK，不带 COPYUID。
	// 对一个不存在的号它同样回 OK——那是空操作，不是错误。
	silentMove bool
	// findUID 设了之后，按 Message-ID 的搜索由它回答（Gmail 那一类肯搜的）。
	findUID func(folder, messageID string) (uint32, bool, error)
}

func (h *scriptedHost) MoveMessages(ctx context.Context, acct MailAccount, from string, uids []uint32, to string) (map[uint32]uint32, error) {
	if h.beforeMove != nil {
		h.beforeMove()
	}
	if h.rejectMove != nil {
		h.calls++
		return nil, h.rejectMove
	}
	if h.silentMove {
		h.calls++
		return map[uint32]uint32{}, nil
	}
	return h.folderHost.MoveMessages(ctx, acct, from, uids, to)
}

func (h *scriptedHost) FindUIDByMessageID(ctx context.Context, acct MailAccount, folder, messageID string) (uint32, bool, error) {
	if h.findUID != nil {
		return h.findUID(folder, messageID)
	}
	return h.folderHost.FindUIDByMessageID(ctx, acct, folder, messageID)
}

func (h *scriptedHost) CreateFolder(ctx context.Context, acct MailAccount, name string) error {
	if h.beforeFolderOp != nil {
		h.beforeFolderOp()
	}
	return h.folderHost.CreateFolder(ctx, acct, name)
}

func (h *scriptedHost) RenameFolder(ctx context.Context, acct MailAccount, oldName, newName string) error {
	if h.beforeFolderOp != nil {
		h.beforeFolderOp()
	}
	return h.folderHost.RenameFolder(ctx, acct, oldName, newName)
}

func (h *scriptedHost) DeleteFolder(ctx context.Context, acct MailAccount, name string) error {
	if h.beforeFolderOp != nil {
		h.beforeFolderOp()
	}
	return h.folderHost.DeleteFolder(ctx, acct, name)
}

func (h *scriptedHost) RecentMessageIDs(_ context.Context, _ MailAccount, folder string, _ uint32) (map[string]bool, error) {
	if folder == "已删除" && h.trashHas != nil {
		return h.trashHas, nil
	}
	return map[string]bool{}, nil
}

// 263 对一个已经不在原处的 UID 的原话（生产日志里抄的）。
var errHostCannotMove = errors.New("UID MOVE can't move those messages or to that name")

// lockedBuffer 接日志。服务里有后台协程也会写日志，不加锁在 -race 下会报。
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func (f *folderFixture) captureLogs() *lockedBuffer {
	out := &lockedBuffer{}
	f.svc.log = slog.New(slog.NewTextHandler(out, nil))
	return out
}

type mailRow struct {
	id      int64
	folder  string
	uid     int64
	deleted bool
	read    bool
}

func (f *folderFixture) rowByID(t *testing.T, id int64) (mailRow, bool) {
	t.Helper()
	r := mailRow{id: id}
	err := f.pool.QueryRow(context.Background(), `SELECT folder, imap_uid, deleted_at IS NOT NULL, is_read
		FROM email_inbound WHERE tenant_id=$1 AND id=$2`, f.tenantID, id).Scan(&r.folder, &r.uid, &r.deleted, &r.read)
	if err != nil {
		return mailRow{}, false
	}
	return r, true
}

func (f *folderFixture) rowsOf(t *testing.T, messageID string) []mailRow {
	t.Helper()
	rows, err := f.pool.Query(context.Background(), `SELECT id, folder, imap_uid, deleted_at IS NOT NULL, is_read
		FROM email_inbound WHERE tenant_id=$1 AND message_id=$2 ORDER BY id`, f.tenantID, messageID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []mailRow
	for rows.Next() {
		var r mailRow
		if err := rows.Scan(&r.id, &r.folder, &r.uid, &r.deleted, &r.read); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

func (f *folderFixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

// 页面等不及走了，服务器这边排到了连接、把信挪了。挪了就得把账记完。
//
// 不记的后果是生产上那一串：库里那行还指着收件箱里一个已经不存在的号，对账
// 发现「收件箱里少了它」，目标文件夹这一轮又没轮到同步，于是它被当成「不见了」
// 放进回收站——一封人明明归了类的信。
func TestAMoveIsRecordedEvenThoughTheCallerGaveUp(t *testing.T) {
	for _, tc := range []struct {
		name string
		me   int64
		move func(ctx context.Context, f *folderFixture, mail, folder int64)
	}{
		{"拖拽和批量「移动到」", 9201, func(ctx context.Context, f *folderFixture, mail, folder int64) {
			_, _ = f.svc.MoveInboundBatch(ctx, f.tenantID, f.me, []int64{mail}, folder, true)
		}},
		{"弹窗里的「移动到」", 9202, func(ctx context.Context, f *folderFixture, mail, folder int64) {
			_ = f.svc.MoveInbound(ctx, f.tenantID, f.me, mail, folder)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFolderFixture(t, tc.me)
			fd, err := f.svc.CreateMailFolder(context.Background(), f.tenantID, f.me, f.account, 0, "项目A")
			if err != nil {
				t.Fatal(err)
			}
			mail := f.insertMail(t, "INBOX", 31, "拖到一半页面放弃的")

			// 页面的那次请求：服务器刚要动手，它就取消了。
			request, giveUp := context.WithCancel(context.Background())
			defer giveUp()
			f.svc.UseMailbox(&scriptedHost{folderHost: f.host, beforeMove: giveUp})

			// 返回什么没人看了——调用方已经走了。要紧的是库。
			tc.move(request, f, mail, fd.ID)

			if len(f.host.moves) != 1 {
				t.Fatalf("服务器上应该挪了一次：%v", f.host.moves)
			}
			row, ok := f.rowByID(t, mail)
			if !ok {
				t.Fatal("那一行没了")
			}
			if row.folder != "项目A" || row.uid != 1031 {
				t.Errorf("信在服务器上已经挪进了项目A，库里那一行必须跟过去；实际还指着 (%s, %d)", row.folder, row.uid)
			}
			if v := f.viewsOf(t, mail); len(v) != 1 || v[0] != "F:项目A" {
				t.Errorf("它应该出现在「项目A」里，实际视图 %v", v)
			}
		})
	}
}

// 页面等不及，人又拖了一次。两次请求都在排队等那条连接：第一次挪完、账也记了；
// 第二次手里还是旧号，服务器对一个已经不在的号直接拒绝。
//
// 从前这一下报的是「移动了 0 封，1 封没成功」——而那封信明明已经在它该在的地方。
func TestDraggingTheSameMailAgainIsNotReportedAsAFailure(t *testing.T) {
	t.Run("拖拽和批量「移动到」", func(t *testing.T) {
		f := newFolderFixture(t, 9203)
		ctx := context.Background()
		fd, err := f.svc.CreateMailFolder(ctx, f.tenantID, f.me, f.account, 0, "项目A")
		if err != nil {
			t.Fatal(err)
		}
		mail := f.insertMail(t, "INBOX", 41, "拖了两次的")
		f.svc.UseMailbox(&scriptedHost{folderHost: f.host, rejectMove: errHostCannotMove, beforeMove: func() {
			// 第一次请求就在这个空当里挪完了：行已经指着目的地。
			f.exec(t, `UPDATE email_inbound SET folder='项目A', imap_uid=1041 WHERE id=$1`, mail)
		}})

		out, err := f.svc.MoveInboundBatch(ctx, f.tenantID, f.me, []int64{mail}, fd.ID, true)
		if err != nil {
			t.Fatal(err)
		}
		if out.Moved != 1 || len(out.Failed) != 0 {
			t.Errorf("信已经在项目A里了，这次应该算成功：moved=%d failed=%v reason=%q", out.Moved, out.Failed, out.Reason)
		}
		if row, _ := f.rowByID(t, mail); row.folder != "项目A" || row.uid != 1041 {
			t.Errorf("第一次记好的位置不该被第二次动到，实际 (%s, %d)", row.folder, row.uid)
		}
	})

	t.Run("弹窗里的「移动到」", func(t *testing.T) {
		f := newFolderFixture(t, 9204)
		ctx := context.Background()
		fd, err := f.svc.CreateMailFolder(ctx, f.tenantID, f.me, f.account, 0, "项目A")
		if err != nil {
			t.Fatal(err)
		}
		mail := f.insertMail(t, "INBOX", 42, "拖了两次的")
		f.svc.UseMailbox(&scriptedHost{folderHost: f.host, rejectMove: errHostCannotMove, beforeMove: func() {
			f.exec(t, `UPDATE email_inbound SET folder='项目A', imap_uid=1042 WHERE id=$1`, mail)
		}})
		if err := f.svc.MoveInbound(ctx, f.tenantID, f.me, mail, fd.ID); err != nil {
			t.Errorf("信已经在项目A里了，这次应该算成功：%v", err)
		}
	})
}

// 行已经不在老位置上了（上一次请求把它改到了目的地），再收尾一次不能把它当成
// 「同步抢先收进来的年轻副本」清掉——那是这封信在库里唯一的一行。
//
// 会给新号又肯按 Message-ID 搜索的服务器（Gmail 那一类）上，重复的那次请求
// 走的正是这条路：MOVE 一个不存在的号是空操作，搜索在目的地找到那封信，收尾
// 时发现「目的位置被同一封信占着」。
func TestRepointingARowThatAlreadyMovedDoesNotDestroyIt(t *testing.T) {
	f := newFolderFixture(t, 9205)
	ctx := context.Background()
	mail := f.insertMail(t, "项目A", 1081, "已经挪完的")

	err := f.svc.mergeRepoint(ctx, f.tenantID, f.account, "INBOX", 81, "项目A", 1081, "已经挪完的@mid")
	if !errors.Is(err, errRepointSourceGone) {
		t.Errorf("老位置上没有行，应该原样说出来，实际 %v", err)
	}
	if row, ok := f.rowByID(t, mail); !ok || row.folder != "项目A" || row.uid != 1081 {
		t.Fatalf("目的地那一行就是这封信本身，不能被清掉：ok=%v row=%+v", ok, row)
	}
}

// 列表一行是一条会话，会话里常有自己回的信（在「已发送」里）。拖这条会话时，
// 自己的回信本来就不该动——但它也不是「失败」。
//
// 从前每拖一条带回信的会话都会弹「移动了 1 封，1 封没成功」。
func TestDraggingAConversationDoesNotCountMyOwnRepliesAsFailures(t *testing.T) {
	f := newFolderFixture(t, 9206)
	ctx := context.Background()
	fd, err := f.svc.CreateMailFolder(ctx, f.tenantID, f.me, f.account, 0, "项目A")
	if err != nil {
		t.Fatal(err)
	}
	got := f.insertThreadMail(t, "INBOX", 51, "客户来信", "thr-R")
	mine := f.insertThreadMail(t, "SENT", 52, "我的回信", "thr-R")

	out, err := f.svc.MoveInboundBatch(ctx, f.tenantID, f.me, []int64{got}, fd.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if out.Moved != 1 || len(out.Failed) != 0 || out.Reason != "" {
		t.Errorf("客户那封挪过去，自己的回信不算失败：moved=%d failed=%v reason=%q", out.Moved, out.Failed, out.Reason)
	}
	if row, _ := f.rowByID(t, mine); row.folder != "SENT" || row.uid != 52 {
		t.Errorf("已发送的那封不该动，实际 (%s, %d)", row.folder, row.uid)
	}

	// 直接点名一封已发送的：照旧挪不了，而且要说得出为什么。
	out, err = f.svc.MoveInboundBatch(ctx, f.tenantID, f.me, []int64{mine}, fd.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Failed) != 1 || !strings.Contains(out.Reason, "已发送") {
		t.Errorf("点名挪已发送的应该失败并说明原因：failed=%v reason=%q", out.Failed, out.Reason)
	}
}

// 没挪成要说得出为什么，日志里要留得下。
//
// issue 里原话：「失败时有明确的报错」「后端保留异常记录」。从前页面上只有
// 「N 封没成功」，没有原因。
func TestAFailedMoveSaysWhyAndLeavesATrace(t *testing.T) {
	t.Run("邮箱服务器拒绝", func(t *testing.T) {
		f := newFolderFixture(t, 9207)
		ctx := context.Background()
		logs := f.captureLogs()
		fd, err := f.svc.CreateMailFolder(ctx, f.tenantID, f.me, f.account, 0, "项目A")
		if err != nil {
			t.Fatal(err)
		}
		mail := f.insertMail(t, "INBOX", 61, "服务器不让挪的")
		// 信在收件箱里好好的：这是服务器真的不让挪，不是信已经不在了。
		f.host.serves = map[string][]RawMessage{"INBOX": {{UID: 61}}}
		f.svc.UseMailbox(&scriptedHost{folderHost: f.host, rejectMove: errors.New("NO [OVERQUOTA] quota exceeded")})

		out, err := f.svc.MoveInboundBatch(ctx, f.tenantID, f.me, []int64{mail}, fd.ID, true)
		if err != nil {
			t.Fatal(err)
		}
		if out.Moved != 0 || len(out.Failed) != 1 || out.Failed[0] != mail {
			t.Fatalf("应该算失败：moved=%d failed=%v", out.Moved, out.Failed)
		}
		if !strings.Contains(out.Reason, "邮箱服务器拒绝") || !strings.Contains(out.Reason, "quota exceeded") {
			t.Errorf("原因要带上服务器的原话，实际 %q", out.Reason)
		}
		if row, _ := f.rowByID(t, mail); row.folder != "INBOX" || row.uid != 61 {
			t.Errorf("没挪成的信应该原地不动，实际 (%s, %d)", row.folder, row.uid)
		}
		if !strings.Contains(logs.String(), "batch move rejected by host") {
			t.Errorf("被服务器拒绝要记日志，实际日志：\n%s", logs.String())
		}

		// 弹窗那条路同理：错误里带着原因。
		err = f.svc.MoveInbound(ctx, f.tenantID, f.me, mail, fd.ID)
		if err == nil || !strings.Contains(err.Error(), "MAIL_MOVE_FAILED") || !strings.Contains(err.Error(), "quota exceeded") {
			t.Errorf("单封移动被拒要报 MAIL_MOVE_FAILED 并带原话，实际 %v", err)
		}
	})

	t.Run("服务器上挪了但库里没记上", func(t *testing.T) {
		f := newFolderFixture(t, 9208)
		ctx := context.Background()
		logs := f.captureLogs()
		fd, err := f.svc.CreateMailFolder(ctx, f.tenantID, f.me, f.account, 0, "项目A")
		if err != nil {
			t.Fatal(err)
		}
		mail := f.insertMail(t, "INBOX", 71, "要挪的")
		// 目的位置被另一封不同的信占着：收尾那一步改不动。
		f.insertMail(t, "项目A", 1071, "占着位置的另一封")

		out, err := f.svc.MoveInboundBatch(ctx, f.tenantID, f.me, []int64{mail}, fd.ID, true)
		if err != nil {
			t.Fatal(err)
		}
		if len(out.Failed) != 1 || out.Failed[0] != mail {
			t.Fatalf("没记上的要报出来：moved=%d failed=%v", out.Moved, out.Failed)
		}
		if !strings.Contains(out.Reason, "没记上") {
			t.Errorf("原因要说清「挪了但没记上」，实际 %q", out.Reason)
		}
		// 从前这一支一个字都不记：生产上被掐断的 20 次没有一次在日志里留下
		// 「账没记上」这句话，只能靠对着 nginx 的时间去猜。
		if !strings.Contains(logs.String(), "moved on host but could not record it") {
			t.Errorf("挪了但没记上必须记日志，实际日志：\n%s", logs.String())
		}
	})
}

// 生产上还留着的那一对：收件箱里一行指着一个早就不在的号，文件夹里另有一行
// 是同一封信（同步后来收进来的）。人看到收件箱里那封「还在」，于是再拖一次——
// 从前永远是「0 封成功」，那一行再也拖不动。
//
// 现在：服务器说挪不了 → 去问一句收件箱里到底还有没有这个号 → 没有，而目的地
// 已经有同一封信 → 两行并成一行，留下带着已读状态的那一行。
func TestDraggingAStaleInboxRowOntoItsFiledCopyMergesThem(t *testing.T) {
	f := newFolderFixture(t, 9209)
	ctx := context.Background()
	fd, err := f.svc.CreateMailFolder(ctx, f.tenantID, f.me, f.account, 0, "项目A")
	if err != nil {
		t.Fatal(err)
	}
	stale := f.insertMail(t, "INBOX", 91, "一封信两行")
	f.exec(t, `UPDATE email_inbound SET is_read = TRUE WHERE id=$1`, stale)
	f.insertMail(t, "项目A", 300, "一封信两行")
	// 服务器的收件箱里确实没有 91 这个号了。
	f.host.serves = map[string][]RawMessage{"INBOX": {}}
	f.svc.UseMailbox(&scriptedHost{folderHost: f.host, rejectMove: errHostCannotMove})

	out, err := f.svc.MoveInboundBatch(ctx, f.tenantID, f.me, []int64{stale}, fd.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if out.Moved != 1 || len(out.Failed) != 0 {
		t.Errorf("应该算成功、而且只算一封：moved=%d failed=%v reason=%q", out.Moved, out.Failed, out.Reason)
	}
	rows := f.rowsOf(t, "一封信两行@mid")
	if len(rows) != 1 {
		t.Fatalf("一封信应该只剩一行，实际 %d 行：%+v", len(rows), rows)
	}
	if rows[0].id != stale || rows[0].folder != "项目A" || rows[0].uid != 300 || !rows[0].read {
		t.Errorf("留下的该是带着已读状态的原来那一行，坐在 (项目A, 300)；实际 %+v", rows[0])
	}
}

// 反过来：服务器拒绝的原因和「信不在了」无关（收件箱里那封明明还在），就不能
// 因为文件夹里恰好有同一封信的另一份而把两行并掉——那会让收件箱里真实存在的
// 一封信从系统里消失。
func TestARejectedMoveDoesNotMergeWhileTheMailIsStillInTheInbox(t *testing.T) {
	f := newFolderFixture(t, 9210)
	ctx := context.Background()
	fd, err := f.svc.CreateMailFolder(ctx, f.tenantID, f.me, f.account, 0, "项目A")
	if err != nil {
		t.Fatal(err)
	}
	inbox := f.insertMail(t, "INBOX", 92, "两处各有一份")
	filed := f.insertMail(t, "项目A", 301, "两处各有一份")
	f.host.serves = map[string][]RawMessage{"INBOX": {{UID: 92}}}
	f.svc.UseMailbox(&scriptedHost{folderHost: f.host, rejectMove: errors.New("NO [OVERQUOTA] quota exceeded")})

	out, err := f.svc.MoveInboundBatch(ctx, f.tenantID, f.me, []int64{inbox}, fd.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if out.Moved != 0 || len(out.Failed) != 1 {
		t.Errorf("服务器不让挪就是没挪成：moved=%d failed=%v", out.Moved, out.Failed)
	}
	if row, ok := f.rowByID(t, inbox); !ok || row.folder != "INBOX" || row.uid != 92 {
		t.Errorf("收件箱那一行不该动：ok=%v row=%+v", ok, row)
	}
	if _, ok := f.rowByID(t, filed); !ok {
		t.Error("文件夹里那一份不该被清掉")
	}
}

// 新建、改名、删除文件夹是同一个毛病的另外三个入口：服务器上做了，页面走了，
// 系统这边没记上。
//
// 改名最难看：服务器上文件夹已经叫新名字，库里的信还挂在旧名字上——它们从左栏
// 消失，直到同步把同一批信按新名字再存一遍。
func TestFolderChangesAreRecordedEvenThoughTheCallerGaveUp(t *testing.T) {
	f := newFolderFixture(t, 9211)
	host := &scriptedHost{folderHost: f.host}
	f.svc.UseMailbox(host)
	registered := func() []string {
		t.Helper()
		rows, err := f.pool.Query(context.Background(), `SELECT host_name FROM mail_folders
			WHERE tenant_id=$1 AND account_id=$2 AND role='CUSTOM' ORDER BY host_name`, f.tenantID, f.account)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var n string
			if err := rows.Scan(&n); err != nil {
				t.Fatal(err)
			}
			out = append(out, n)
		}
		return out
	}
	// 每一步都是一次新的请求，服务器刚要动手页面就走了。
	abandoned := func() context.Context {
		ctx, giveUp := context.WithCancel(context.Background())
		t.Cleanup(giveUp)
		host.beforeFolderOp = giveUp
		return ctx
	}

	_, _ = f.svc.CreateMailFolder(abandoned(), f.tenantID, f.me, f.account, 0, "项目A")
	if got := registered(); len(got) != 1 || got[0] != "项目A" {
		t.Fatalf("服务器上建好了，登记必须跟上；实际登记 %v", got)
	}
	var folderID int64
	if err := f.pool.QueryRow(context.Background(), `SELECT id FROM mail_folders
		WHERE tenant_id=$1 AND account_id=$2 AND host_name='项目A'`, f.tenantID, f.account).Scan(&folderID); err != nil {
		t.Fatal(err)
	}

	mail := f.insertMail(t, "项目A", 11, "文件夹里的信")
	_, _ = f.svc.RenameMailFolder(abandoned(), f.tenantID, f.me, folderID, "项目B")
	if got := registered(); len(got) != 1 || got[0] != "项目B" {
		t.Errorf("服务器上改了名，登记必须跟上；实际登记 %v", got)
	}
	if row, _ := f.rowByID(t, mail); row.folder != "项目B" {
		t.Errorf("里面的信要跟着改到新名字上，实际还挂在 %q", row.folder)
	}

	f.exec(t, `DELETE FROM email_inbound WHERE id=$1`, mail)
	_ = f.svc.DeleteMailFolder(abandoned(), f.tenantID, f.me, folderID)
	if got := registered(); len(got) != 0 {
		t.Errorf("服务器上删掉了，登记必须跟着删；实际还登记着 %v", got)
	}
}

// 等连接可以等上几分钟（生产上最长一次 394 秒）。留给记账的那段时间必须从
// 服务器答完才开始算——从请求进来就算的话，轮到记账时早就用完了，和被页面
// 取消是同一个结果：信挪了，账没记。
func TestTheBookkeepingBudgetStartsOnlyAfterTheHostHasAnswered(t *testing.T) {
	f := newFolderFixture(t, 9212)
	ctx := context.Background()
	fd, err := f.svc.CreateMailFolder(ctx, f.tenantID, f.me, f.account, 0, "项目A")
	if err != nil {
		t.Fatal(err)
	}
	mail := f.insertMail(t, "INBOX", 33, "排了很久才轮到的")
	was := moveSettleBudget
	moveSettleBudget = 150 * time.Millisecond
	t.Cleanup(func() { moveSettleBudget = was })
	// 服务器这一步比整段记账的时间还长三倍。
	f.svc.UseMailbox(&scriptedHost{folderHost: f.host, beforeMove: func() { time.Sleep(3 * moveSettleBudget) }})

	out, err := f.svc.MoveInboundBatch(ctx, f.tenantID, f.me, []int64{mail}, fd.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if out.Moved != 1 || len(out.Failed) != 0 {
		t.Errorf("服务器答得慢不该吃掉记账的时间：moved=%d failed=%v reason=%q", out.Moved, out.Failed, out.Reason)
	}
	if row, _ := f.rowByID(t, mail); row.folder != "项目A" || row.uid != 1033 {
		t.Errorf("账应该记上，实际 (%s, %d)", row.folder, row.uid)
	}
}

// 不说新号的服务器（没有 COPYUID）走的是另一条路：挪完按 Message-ID 去目的地
// 找一次。三种结局各钉一条。
func TestMovingOnAHostThatDoesNotSayTheNewUID(t *testing.T) {
	t.Run("搜得到：照常记账", func(t *testing.T) {
		f := newFolderFixture(t, 9213)
		ctx := context.Background()
		fd, err := f.svc.CreateMailFolder(ctx, f.tenantID, f.me, f.account, 0, "项目A")
		if err != nil {
			t.Fatal(err)
		}
		mail := f.insertMail(t, "INBOX", 35, "不说新号的")
		f.svc.UseMailbox(&scriptedHost{folderHost: f.host, silentMove: true,
			findUID: func(string, string) (uint32, bool, error) { return 2035, true, nil }})

		out, err := f.svc.MoveInboundBatch(ctx, f.tenantID, f.me, []int64{mail}, fd.ID, true)
		if err != nil || out.Moved != 1 || len(out.Failed) != 0 {
			t.Fatalf("搜到了新号就该算成功：moved=%d failed=%v err=%v", out.Moved, out.Failed, err)
		}
		if row, _ := f.rowByID(t, mail); row.folder != "项目A" || row.uid != 2035 {
			t.Errorf("行应该改到 (项目A, 2035)，实际 (%s, %d)", row.folder, row.uid)
		}
	})

	// 页面等不及，人又拖了一次；第一次已经挪完并记好了账。在这种服务器上，
	// 第二次的 MOVE 落在一个不存在的号上是空操作、不报错，搜索又在目的地找到
	// 了那封信——收尾时「目的位置被同一封信占着」。占着位置的正是这封信自己，
	// 清掉它，这封信在系统里就一行都不剩了。
	t.Run("同一封信的第二次请求：不能把它唯一的一行清掉", func(t *testing.T) {
		f := newFolderFixture(t, 9214)
		ctx := context.Background()
		fd, err := f.svc.CreateMailFolder(ctx, f.tenantID, f.me, f.account, 0, "项目A")
		if err != nil {
			t.Fatal(err)
		}
		mail := f.insertMail(t, "INBOX", 36, "拖了两次的")
		f.svc.UseMailbox(&scriptedHost{folderHost: f.host, silentMove: true,
			findUID: func(string, string) (uint32, bool, error) { return 2036, true, nil },
			beforeMove: func() {
				// 第一次请求在这个空当里挪完了。
				f.exec(t, `UPDATE email_inbound SET folder='项目A', imap_uid=2036 WHERE id=$1`, mail)
			}})

		out, err := f.svc.MoveInboundBatch(ctx, f.tenantID, f.me, []int64{mail}, fd.ID, true)
		if err != nil || out.Moved != 1 || len(out.Failed) != 0 {
			t.Errorf("信已经在目的地了，应该算成功：moved=%d failed=%v reason=%q err=%v", out.Moved, out.Failed, out.Reason, err)
		}
		row, ok := f.rowByID(t, mail)
		if !ok {
			t.Fatal("这封信唯一的一行被清掉了")
		}
		if row.folder != "项目A" || row.uid != 2036 || row.deleted {
			t.Errorf("那一行应该原样留在 (项目A, 2036)，实际 %+v", row)
		}
	})

	t.Run("搜不了：说清「挪了但没确认新位置」", func(t *testing.T) {
		f := newFolderFixture(t, 9215)
		ctx := context.Background()
		logs := f.captureLogs()
		fd, err := f.svc.CreateMailFolder(ctx, f.tenantID, f.me, f.account, 0, "项目A")
		if err != nil {
			t.Fatal(err)
		}
		mail := f.insertMail(t, "INBOX", 37, "跟丢了的")
		// 搜索走假服务器默认的那句「不认这种搜索」。
		f.svc.UseMailbox(&scriptedHost{folderHost: f.host, silentMove: true})

		out, err := f.svc.MoveInboundBatch(ctx, f.tenantID, f.me, []int64{mail}, fd.ID, true)
		if err != nil {
			t.Fatal(err)
		}
		if len(out.Failed) != 1 || !strings.Contains(out.Reason, "没能确认它的新位置") {
			t.Errorf("跟丢了要报出来并说明：failed=%v reason=%q", out.Failed, out.Reason)
		}
		if !strings.Contains(logs.String(), "moved on host but lost track of the new uid") {
			t.Errorf("跟丢了要记日志，实际日志：\n%s", logs.String())
		}
	})
}

// 人的那次移动和对账可以同时给同一封信收尾，中间没有锁：两边都看到「旧行在
// 老位置、目的位置坐着同步抢先收进来的年轻副本」，都去清副本、改旧行。
//
// 不管谁先谁后，结果只能是一个：这封信恰好一行，是带着历史的旧行，坐在新
// 位置上，活的。输了的那一路只能得到「已经不在老位置了」，不能把赢了的那一路
// 刚改过来的旧行当成副本清掉，也不能把它软删进回收站。
func TestTwoPathsSettlingTheSameMailLeaveExactlyOneLiveRow(t *testing.T) {
	f := newFolderFixture(t, 9216)
	ctx := context.Background()
	const rounds, paths = 40, 6
	for i := 0; i < rounds; i++ {
		subject := fmt.Sprintf("同时收尾-%d", i)
		oldUID, newUID := int64(100+i), int64(5000+i)
		old := f.insertMail(t, "INBOX", oldUID, subject)
		f.insertMail(t, "项目A", newUID, subject) // 同步抢先收进来的年轻副本

		errs := make([]error, paths)
		var start, done sync.WaitGroup
		start.Add(1)
		for p := 0; p < paths; p++ {
			done.Add(1)
			go func(p int) {
				defer done.Done()
				start.Wait()
				settle := f.svc.mergeRepoint
				if p%2 == 1 {
					settle = f.svc.mergeRepointAlive // 对账那一路
				}
				errs[p] = settle(ctx, f.tenantID, f.account, "INBOX", oldUID, "项目A", newUID, subject+"@mid")
			}(p)
		}
		start.Done()
		done.Wait()

		for p, err := range errs {
			if err != nil && !errors.Is(err, errRepointSourceGone) {
				t.Errorf("第 %d 轮第 %d 路：只该是成功或「已经不在老位置了」，实际 %v", i, p, err)
			}
		}
		rows := f.rowsOf(t, subject+"@mid")
		if len(rows) != 1 {
			t.Fatalf("第 %d 轮：这封信应该恰好一行，实际 %d 行：%+v", i, len(rows), rows)
		}
		if rows[0].id != old || rows[0].folder != "项目A" || rows[0].uid != newUID || rows[0].deleted {
			t.Fatalf("第 %d 轮：留下的该是旧行、坐在 (项目A, %d)、活的；实际 %+v（旧行 id %d）", i, newUID, rows[0], old)
		}
	}
}

// 收尾时目的位置上坐着谁，决定怎么办。四种情形各钉一条——尤其是第二条：
// 坐着的就是这一行自己（另一路刚把它改过来），Message-ID 自然相同，但它不是
// 「年轻副本」，不能清。上面那条并发测试碰得上这个时序的机会很小，所以判断
// 本身单独钉在这里。
func TestPlanRepointNeverTreatsTheRowItselfAsADuplicate(t *testing.T) {
	src := store.GetInboundByFolderUIDRow{ID: 7, MessageID: "a@mid"}
	for _, tc := range []struct {
		name      string
		occupant  *store.GetInboundByFolderUIDRow
		messageID string
		want      repointPlan
	}{
		{"目的位置空着", nil, "a@mid", repointPlain},
		{"坐着的就是这一行自己", &store.GetInboundByFolderUIDRow{ID: 7, MessageID: "a@mid"}, "a@mid", repointAlreadyThere},
		{"同一封信的另一行：年轻副本", &store.GetInboundByFolderUIDRow{ID: 8, MessageID: "a@mid"}, "a@mid", repointClearDuplicate},
		{"另一封信", &store.GetInboundByFolderUIDRow{ID: 8, MessageID: "b@mid"}, "a@mid", repointBlocked},
		{"没有 Message-ID 认不出是不是同一封：不猜", &store.GetInboundByFolderUIDRow{ID: 8, MessageID: ""}, "", repointBlocked},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := planRepoint(src, tc.occupant, tc.messageID); got != tc.want {
				t.Errorf("planRepoint = %v，应该是 %v", got, tc.want)
			}
		})
	}
}
