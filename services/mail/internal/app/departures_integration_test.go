package app

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// issue #694 的后半段：一封信不在收件箱里了，对账怎么下结论。
//
// 生产上 15 封信是这么进回收站的：信其实被挪进了一个自建文件夹，但那个箱有
// 86 个文件夹、一轮只同步 12 个，目标文件夹这一轮没轮到——对账在库里找不到它，
// 就当成「不见了」放进了回收站。几轮之后那个文件夹同步到了，对账把位置改对，
// 回收站的标记却留着。信在邮箱服务器上好好地待在文件夹里，系统里只有回收站
// 看得到它，三十天后被清掉。

func syncOnce(t *testing.T, f *folderFixture) {
	t.Helper()
	cfg := SyncConfig{TenantID: f.tenantID, BatchSize: 50, HistoryCap: 500}
	if _, err := f.svc.SyncMailbox(context.Background(), cfg, f.account); err != nil {
		t.Fatal(err)
	}
}

// 已经被错放进回收站的信，在文件夹里找到时要回到文件夹里——活着的。
//
// 跟过去的那一行代表的就是文件夹里那封信，而那封信在服务器上没被删。
func TestMailWronglyBinnedIsRestoredWhenItTurnsUpInAFolder(t *testing.T) {
	f := newFolderFixture(t, 9221)
	ctx := context.Background()
	f.host.folders = []string{"重要客户"}
	mail := f.insertMail(t, "INBOX", 5, "被当成不见了的")
	// 上一轮对账把它放进了回收站：只有系统自己的标记，没有「它在服务器回收站
	// 的哪个位置」——因为它根本不在那儿。
	f.exec(t, `UPDATE email_inbound SET deleted_at = now() - interval '1 hour' WHERE id=$1`, mail)
	f.host.serves = map[string][]RawMessage{
		"INBOX": {},
		"重要客户":  {{UID: 105, Raw: rawMail("被当成不见了的@mid", "被当成不见了的")}},
	}
	if _, err := f.svc.ListMailFolders(ctx, f.tenantID, f.me, f.account); err != nil {
		t.Fatal(err)
	}

	syncOnce(t, f)

	rows := f.rowsOf(t, "被当成不见了的@mid")
	if len(rows) != 1 {
		t.Fatalf("一封信应该只有一行，实际 %d 行：%+v", len(rows), rows)
	}
	if rows[0].id != mail || rows[0].folder != "重要客户" || rows[0].uid != 105 {
		t.Errorf("原来那一行应该跟到 (重要客户, 105)，实际 %+v", rows[0])
	}
	if rows[0].deleted {
		t.Error("信在服务器的文件夹里活着，跟过去之后不该还带着回收站标记")
	}
	if v := f.viewsOf(t, mail); len(v) != 1 || v[0] != "F:重要客户" {
		t.Errorf("它应该出现在「重要客户」里而不是回收站，实际视图 %v", v)
	}
}

// 人自己删掉的信不一样：服务器的回收站里有它。这时文件夹里恰好另有一份同一封
// 信（在别的客户端里复制过去的），不能把删掉的那一行「跟」过去——那会清掉
// 文件夹里活着的那一行，让一封没删的信只剩回收站里看得到。
func TestMailDeletedOnPurposeStaysDeletedEvenIfACopyLivesInAFolder(t *testing.T) {
	f := newFolderFixture(t, 9222)
	ctx := context.Background()
	f.host.folders = []string{"重要客户"}
	mail := f.insertMail(t, "INBOX", 5, "删掉的那份")
	f.exec(t, `UPDATE email_inbound SET deleted_at = now(), host_folder = '已删除', host_uid = 77 WHERE id=$1`, mail)
	f.host.serves = map[string][]RawMessage{
		"INBOX": {},
		"已删除":   {{UID: 77}},
		"重要客户":  {{UID: 105, Raw: rawMail("删掉的那份@mid", "删掉的那份")}},
	}
	if _, err := f.svc.ListMailFolders(ctx, f.tenantID, f.me, f.account); err != nil {
		t.Fatal(err)
	}

	syncOnce(t, f)

	rows := f.rowsOf(t, "删掉的那份@mid")
	if len(rows) != 2 {
		t.Fatalf("删掉的那一行和文件夹里那一份各是各的，应该两行，实际 %d 行：%+v", len(rows), rows)
	}
	for _, r := range rows {
		switch r.id {
		case mail:
			if r.folder != "INBOX" || r.uid != 5 || !r.deleted {
				t.Errorf("删掉的那一行应该原样留在回收站，实际 %+v", r)
			}
		default:
			if r.folder != "重要客户" || r.uid != 105 || r.deleted {
				t.Errorf("文件夹里那一份应该活着，实际 %+v", r)
			}
		}
	}
}

// 同上，但系统没记下它在服务器回收站里的号（那次删除服务器没回新号，或者是
// 在别的客户端删的）：这时靠的是刚才扫回收站时看见了它。
func TestMailSeenInTheHostTrashIsNotFollowedIntoAFolder(t *testing.T) {
	f := newFolderFixture(t, 9226)
	ctx := context.Background()
	f.host.folders = []string{"重要客户"}
	mail := f.insertMail(t, "INBOX", 5, "在别处删掉的那份")
	f.exec(t, `UPDATE email_inbound SET deleted_at = now() WHERE id=$1`, mail)
	f.host.serves = map[string][]RawMessage{
		"INBOX": {},
		"重要客户":  {{UID: 105, Raw: rawMail("在别处删掉的那份@mid", "在别处删掉的那份")}},
	}
	f.svc.UseMailbox(&scriptedHost{folderHost: f.host, trashHas: map[string]bool{"在别处删掉的那份@mid": true}})
	if _, err := f.svc.ListMailFolders(ctx, f.tenantID, f.me, f.account); err != nil {
		t.Fatal(err)
	}

	syncOnce(t, f)

	rows := f.rowsOf(t, "在别处删掉的那份@mid")
	if len(rows) != 2 {
		t.Fatalf("删掉的那一行和文件夹里那一份各是各的，应该两行，实际 %d 行：%+v", len(rows), rows)
	}
	for _, r := range rows {
		if r.id == mail && (r.folder != "INBOX" || !r.deleted) {
			t.Errorf("删掉的那一行应该原样留在回收站，实际 %+v", r)
		}
		if r.id != mail && (r.folder != "重要客户" || r.deleted) {
			t.Errorf("文件夹里那一份应该活着，实际 %+v", r)
		}
	}
}

// 没有 Message-ID 的信认不出「另一个文件夹里那封就是它」，等也等不出结果：
// 当场下结论，和从前一样。
func TestAMissingMailWithNoMessageIDIsNotHeld(t *testing.T) {
	f := newFolderFixture(t, 9227)
	manyFolders(t, f, maxFoldersPerPass+3)
	mail := f.insertMail(t, "INBOX", 5, "没有编号的")
	f.exec(t, `UPDATE email_inbound SET message_id = '' WHERE id=$1`, mail)

	syncOnce(t, f)

	if row, _ := f.rowByID(t, mail); !row.deleted {
		t.Error("认不出来的信等了也白等，应该当场进回收站")
	}
}

// 「发现不见了、还没下结论」的账本：一轮整份换掉上一轮，没再提到的就忘掉。
func TestTheDepartureLedgerForgetsWhatIsNoLongerMissing(t *testing.T) {
	var w departureWatch
	inbox := departureScope{tenantID: 1, accountID: 42, folder: "INBOX"}
	other := departureScope{tenantID: 1, accountID: 43, folder: "INBOX"}
	seen := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	a, b := departureKey{id: 1, uid: 10}, departureKey{id: 2, uid: 20}

	if got := w.load(inbox); len(got) != 0 {
		t.Fatalf("一开始什么都不该记着：%v", got)
	}
	w.store(inbox, map[departureKey]time.Time{a: seen, b: seen})
	w.store(other, map[departureKey]time.Time{a: seen})
	if got := w.load(inbox); len(got) != 2 || !got[a].Equal(seen) {
		t.Errorf("记下的两封应该都在：%v", got)
	}
	// 下一轮只剩 b 还在等：a 有了着落，不用另外清。
	w.store(inbox, map[departureKey]time.Time{b: seen})
	if got := w.load(inbox); len(got) != 1 {
		t.Errorf("整份换掉之后只该剩一封：%v", got)
	}
	// 同一行换了号再不见一次，是一次新的离开：老时刻不能沿用。
	if _, ok := w.load(inbox)[departureKey{id: 2, uid: 21}]; ok {
		t.Error("换了号的同一行不该沿用上一次的时刻")
	}
	w.forget(inbox)
	if got := w.load(inbox); len(got) != 0 {
		t.Errorf("忘掉之后不该还记着：%v", got)
	}
	if got := w.load(other); len(got) != 1 {
		t.Errorf("别的信箱的账不该被连带清掉：%v", got)
	}
}

// manyFolders 给这个箱登记 n 个自建文件夹（比一轮同步得完的多），回它们的名字。
func manyFolders(t *testing.T, f *folderFixture, n int) []string {
	t.Helper()
	f.host.serves = map[string][]RawMessage{"INBOX": {}}
	var names []string
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("客户%02d", i)
		names = append(names, name)
		f.host.folders = append(f.host.folders, name)
		f.host.serves[name] = nil
	}
	if _, err := f.svc.ListMailFolders(context.Background(), f.tenantID, f.me, f.account); err != nil {
		t.Fatal(err)
	}
	return names
}

// 一时找不到的信，先别放进回收站：还有文件夹没看过。
//
// 文件夹多于一轮同步得完的数时，信可能就在还没轮到的那一个里。等所有文件夹都
// 在「发现它不见了」之后看过一遍，再下结论。
func TestAMissingMailIsNotBinnedWhileSomeFolderHasNotBeenLookedAt(t *testing.T) {
	f := newFolderFixture(t, 9223)
	names := manyFolders(t, f, maxFoldersPerPass+3)
	last := names[len(names)-1] // 按名字排在最后，第一轮轮不到
	mail := f.insertMail(t, "INBOX", 5, "在别处归了类的")
	// 服务器上：收件箱里没有它了，它在最后那个文件夹里（员工在 Foxmail 里拖的，
	// 或者系统自己挪了但没记上账）。
	f.host.serves[last] = []RawMessage{{UID: 900, Raw: rawMail("在别处归了类的@mid", "在别处归了类的")}}

	syncOnce(t, f) // 第一轮：那个文件夹没轮到
	row, ok := f.rowByID(t, mail)
	if !ok {
		t.Fatal("那一行没了")
	}
	if row.deleted {
		t.Fatal("还有文件夹没看过就把信放进了回收站——生产上那 15 封就是这么进去的")
	}
	if v := f.viewsOf(t, mail); len(v) != 1 || v[0] != "INBOX" {
		t.Errorf("下结论之前它应该原样留在收件箱，实际视图 %v", v)
	}

	syncOnce(t, f) // 第二轮：轮到了，信在那儿
	rows := f.rowsOf(t, "在别处归了类的@mid")
	if len(rows) != 1 {
		t.Fatalf("一封信应该只有一行，实际 %d 行：%+v", len(rows), rows)
	}
	if rows[0].id != mail || rows[0].folder != last || rows[0].uid != 900 || rows[0].deleted {
		t.Errorf("原来那一行应该跟进 (%s, 900) 且没被删，实际 %+v", last, rows[0])
	}
}

// 真不见了的信（在别的客户端里删掉并清空了回收站）还是要进回收站——只是要等
// 每个文件夹都在它不见之后看过一遍。不能因为怕放错就永远不放。
func TestAMailThatIsReallyGoneIsBinnedOnceEveryFolderHasBeenLookedAt(t *testing.T) {
	f := newFolderFixture(t, 9224)
	manyFolders(t, f, maxFoldersPerPass+3)
	mail := f.insertMail(t, "INBOX", 5, "彻底删掉的")
	binned := func() bool {
		t.Helper()
		row, ok := f.rowByID(t, mail)
		if !ok {
			t.Fatal("那一行没了")
		}
		return row.deleted
	}

	// 15 个文件夹、一轮 12 个：第一轮看了 12 个（都在发现之前），第二轮看了
	// 没轮到的 3 个和最久没看的 9 个，第三轮才把剩下 3 个也补上。
	syncOnce(t, f)
	if binned() {
		t.Fatal("第一轮：刚发现不见，还一个文件夹都没在那之后看过")
	}
	syncOnce(t, f)
	if binned() {
		t.Fatal("第二轮：还有 3 个文件夹是在发现之前看的")
	}
	syncOnce(t, f)
	if !binned() {
		t.Error("第三轮：每个文件夹都看过了，哪儿都没有——这时该进回收站")
	}
}

// 没有任何自建文件夹的箱，信不可能「在还没看过的文件夹里」：当场下结论，和
// 从前一样。绝大多数信箱是这一种，不该为了少数箱让所有人多等一轮。
func TestWithNoFoldersAMissingMailIsBinnedStraightAway(t *testing.T) {
	f := newFolderFixture(t, 9225)
	f.host.serves = map[string][]RawMessage{"INBOX": {}}
	mail := f.insertMail(t, "INBOX", 5, "彻底删掉的")

	syncOnce(t, f)

	if row, _ := f.rowByID(t, mail); !row.deleted {
		t.Error("没有别的文件夹可找，应该当场进回收站")
	}
}

// 等也有个头：某个文件夹一直同步不了的话，不能让「不见了的信」永远赖在收件箱。
func TestFolderCoverageDecidesWhenToStopWaiting(t *testing.T) {
	seen := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name string
		c    folderCoverage
		want bool
	}{
		{"没有别的文件夹", folderCoverage{askedAt: seen}, true},
		{"有文件夹从没同步过", folderCoverage{folders: 3, never: 1, oldest: seen.Add(time.Minute), askedAt: seen.Add(2 * time.Minute)}, false},
		{"最久没看的那个是在发现之前看的", folderCoverage{folders: 3, oldest: seen.Add(-time.Second), askedAt: seen.Add(time.Minute)}, false},
		{"正好同一刻不算之后", folderCoverage{folders: 3, oldest: seen, askedAt: seen.Add(time.Minute)}, false},
		{"每个都在发现之后看过", folderCoverage{folders: 3, oldest: seen.Add(time.Second), askedAt: seen.Add(time.Minute)}, true},
		{"等够久了就不等了", folderCoverage{folders: 3, never: 1, askedAt: seen.Add(departureGrace)}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.c.settledSince(seen); got != tc.want {
				t.Errorf("settledSince = %v，应该是 %v", got, tc.want)
			}
		})
	}
}
