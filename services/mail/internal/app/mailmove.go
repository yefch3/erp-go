package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/sgao19/erp-go/pkg/apierr"
	"github.com/sgao19/erp-go/services/mail/internal/store"
)

// 把信挪进文件夹（Issue #362 的后半段，#694 重写了收尾那一段）。
//
// 文件夹本身——建、改名、删、登记——在 folders.go。这里只有「挪」：单封
// （弹窗里的「移动到」）和批量（拖拽、工具条）走的是同一个 moveGroup。
//
// 挪信**同步做**，不进写回队列，道理见 folders.go 开头。同步不等于「页面走了
// 就停」：收下了就做完，见 MoveInboundBatch 里那一段。

// MoveInbound 把一封信挪进某个自建文件夹（folderID = 0 表示挪回收件箱）。
//
// 同步做，成了才返回。新 UID 从 COPYUID 拿、行的身份当场改；服务器没给
// COPYUID 就按 Message-ID 在目的地找一次（263 不认，但 263 给 COPYUID）。
//
// 真正动手的那一段和批量是同一个 moveGroup，所以「页面走了也把账记完」
// 「再点一次不算失败」这些，单封和批量是一起有的。
func (s *Service) MoveInbound(ctx context.Context, tenantID, ownerID, mailID, folderID int64) error {
	row, err := s.q.GetInbound(ctx, store.GetInboundParams{TenantID: tenantID, ID: mailID})
	if err != nil || row.OwnerID != ownerID {
		return errNotFound()
	}
	if _, err := s.ownedAccount(ctx, tenantID, ownerID, row.AccountID); err != nil {
		return err
	}
	target := moveTarget{host: "INBOX", erp: roleInbox}
	if folderID > 0 {
		f, err := s.q.GetMailFolder(ctx, store.GetMailFolderParams{TenantID: tenantID, ID: folderID})
		if err != nil || f.AccountID != row.AccountID {
			return apierr.NotFound("MAIL_FOLDER_NOT_FOUND", "文件夹不存在")
		}
		if f.Role != roleCustom {
			return apierr.Invalid("MAIL_FOLDER_SYSTEM", "只能挪进自建文件夹或收件箱")
		}
		target = moveTarget{accountID: f.AccountID, host: f.HostName, erp: f.HostName}
	}
	if row.Folder == target.erp {
		return nil // 已经在那里了
	}
	if row.Folder == roleSent {
		return moveFailure{id: mailID, kind: failSent}.apiError()
	}
	it := batchMoveItem{
		id: mailID, accountID: row.AccountID, uid: row.ImapUid, folder: row.Folder,
		messageID: row.MessageID, archived: row.ArchivedAt.Valid, picked: true,
	}
	// 从这里开始和「页面还在不在等」脱钩，道理见 MoveInboundBatch。
	_, failed := s.moveGroup(context.WithoutCancel(ctx), tenantID, ownerID,
		moveGroup{accountID: row.AccountID, folder: row.Folder}, []batchMoveItem{it}, target, nil)
	if len(failed) > 0 {
		return failed[0].apiError()
	}
	return nil
}

// maxBatchMove 一次最多挪多少封——**展开整条会话之后**的封数，不是勾选的
// 行数。列表一页几十行，勾满一页也远不到这个数；上限挡的是勾了一页长会话
// （客户拉锯几十个来回的那种）一次要挪几千封，以及脚本一次塞几千个 id。
// 是变量不是常量：测试把它调小来钉住「卡的是展开后的数」。
var maxBatchMove = 200

// moveSettleBudget 是信在服务器上挪完之后，留给「把这一封的账记完」的时间。
//
// 记账和请求是脱钩的（见 MoveInboundBatch），所以它得自己有个头：库要是卡住
// 了，不能让一个协程永远挂着。给得很宽——正常是几毫秒，要清掉抢先同步进来的
// 年轻副本时多一次对象存储的删除。
//
// 这个表只在**服务器答完之后**才开始走。不能从请求进来那一刻算起：等连接
// 可以等上几分钟（生产上最长一次 394 秒，连接被一封 100 MB 的信占着），那样
// 轮到记账时时间已经用完了，和被页面取消是同一个结果。
//
// 是变量不是常量：测试把它调小，来钉住「服务器答得再慢也不吃这段时间」。
var moveSettleBudget = 30 * time.Second

// moveTarget 是「挪到哪」：folderID = 0 是收件箱，任何信箱都有；自建文件夹
// 属于某一个信箱，别的信箱的信挪不进去。
type moveTarget struct {
	accountID int64
	host, erp string
}

func (s *Service) resolveMoveTarget(ctx context.Context, tenantID, folderID int64) (moveTarget, error) {
	if folderID <= 0 {
		return moveTarget{host: "INBOX", erp: "INBOX"}, nil
	}
	f, err := s.q.GetMailFolder(ctx, store.GetMailFolderParams{TenantID: tenantID, ID: folderID})
	if err != nil {
		return moveTarget{}, apierr.NotFound("MAIL_FOLDER_NOT_FOUND", "文件夹不存在")
	}
	switch f.Role {
	case roleCustom:
		return moveTarget{accountID: f.AccountID, host: f.HostName, erp: f.HostName}, nil
	case roleJunk:
		// 「标为垃圾邮件」。这是把信真的挪进服务器的垃圾箱，不是打个标记——
		// 服务商的过滤器靠这个学，只在 ERP 里记一笔它学不到。
		//
		// erp 写 'JUNK' 而不是主机上那个文件夹名：视图是按 folder 的值算的
		// （mail_view_of），写成「垃圾邮件」三个字的话它会被当成一个**自建
		// 文件夹**（F:垃圾邮件），左栏凭空多出一个同名的格子。
		return moveTarget{accountID: f.AccountID, host: f.HostName, erp: roleJunk}, nil
	}
	// 其余系统文件夹一律不收，各有各的理由：
	//
	//   已发送  —— 挪进去之后这封信在界面上就成了「我发出的」，而它是收到的。
	//   草稿箱  —— ERP 的草稿是另一张表，一封收到的信变不成草稿。
	//   回收站  —— 视图看的是 deleted_at 不是 folder，改 folder 会让它从收件箱
	//             消失却不出现在回收站里。走标记那条路（MarkInbound deleted）。
	//   归档    —— 同上，看的是 archived_at。
	//   虚拟    —— Gmail 的「重要」「已加星标」是标签不是文件夹，挪进去会让
	//             同一封信被存两遍。
	return moveTarget{}, apierr.Invalid("MAIL_FOLDER_SYSTEM", "只能挪进自建文件夹、收件箱或垃圾邮件")
}

// MoveOutcome 是一次批量移动的结果。
type MoveOutcome struct {
	// Moved 是实际挪成功的封数（整条会话一起挪时比勾选的行数多）。
	Moved int
	// Failed 是没挪成的那些信的 id。
	Failed []int64
	// Reason 是它们为什么没挪成，给人看的一句话；全成了就是空的。
	Reason string
}

// moveFailKind 是一封信没挪成的原因属于哪一种。
type moveFailKind int

const (
	failNotYours     moveFailKind = iota + 1 // 不存在，或者不是这个人的
	failOtherMailbox                         // 别的信箱的信，挪不进这个信箱的文件夹
	failSent                                 // 已发送的信不挪
	failNoMailbox                            // 信箱解析不了（解绑了、凭据取不到）
	failHostRejected                         // 邮箱服务器拒绝
	failLostTrack                            // 服务器上挪了，但不知道它的新号
	failNotRecorded                          // 服务器上挪了，但库里没记上
)

// moveFailure 是没挪成的一封信，以及为什么。
//
// 原因从前不出这个文件：页面上只有「N 封没成功」，日志里多半也没有。issue
// #694 要的两样——失败时说得清、后台查得到——都从这里来。
type moveFailure struct {
	id   int64
	kind moveFailKind
	// host 是邮箱服务器的原话，只有 failHostRejected 带。
	host string
}

// why 是给人看的那句话。
func (f moveFailure) why() string {
	switch f.kind {
	case failNotYours:
		return "邮件不存在或不属于你"
	case failOtherMailbox:
		return "别的信箱的信挪不进这个信箱的文件夹"
	case failSent:
		return "已发送的信不能挪进文件夹"
	case failNoMailbox:
		return "信箱不存在或暂时不可用"
	case failHostRejected:
		return "邮箱服务器拒绝移动：" + f.host
	case failLostTrack:
		return "信已移动，但没能确认它的新位置，请刷新后再看"
	case failNotRecorded:
		return "信已移动，但系统这边没记上，稍后会自动对上，请刷新后再看"
	}
	return "没有移动成功"
}

// apiError 是单封移动（弹窗里的「移动到」）要报的错。
//
// 「挪了但没记上」报的是 Conflict 不是 Internal：它不是这次请求能重试好的
// 那种错，对账会自己把它对上；而 Internal 会在网关记成 ERROR、把告警点着。
func (f moveFailure) apiError() error {
	switch f.kind {
	case failNotYours:
		return errNotFound()
	case failSent:
		return apierr.Invalid("MAIL_MOVE_SENT", f.why())
	case failNoMailbox:
		return apierr.NotFound("MAIL_ACCOUNT_NOT_FOUND", f.why())
	case failLostTrack:
		return apierr.Internal("MAIL_MOVE_LOST_TRACK", f.why())
	case failNotRecorded:
		return apierr.Conflict("MAIL_MOVE_NOT_RECORDED", f.why())
	}
	return apierr.Invalid("MAIL_MOVE_FAILED", f.why())
}

// failureReasons 把一批失败并成一句话：同一种原因只说一遍，按出现的先后。
func failureReasons(failed []moveFailure) string {
	seen := map[string]bool{}
	var parts []string
	for _, f := range failed {
		w := f.why()
		if seen[w] {
			continue
		}
		seen[w] = true
		parts = append(parts, w)
	}
	return strings.Join(parts, "；")
}

// batchMoveItem 是待挪的一封信在库里的身份。
type batchMoveItem struct {
	id, accountID, uid int64
	folder, messageID  string
	archived           bool
	// picked 是「这封是人点名要挪的」；false 是展开整条会话时带出来的。
	picked bool
}

// moveGroup 是同一个信箱、同一个来源文件夹里的一批：服务器上一次 MOVE 挪完。
type moveGroup struct {
	accountID int64
	folder    string
}

// hostSpot 是某个信箱里目的文件夹上的一个位置。
type hostSpot struct {
	accountID, uid int64
}

// MoveInboundBatch 把一批信挪进同一个文件夹（folderID = 0 是收件箱）。
//
// 从列表来的批量操作。列表一行是一条会话，wholeThread 时整条会话一起挪——
// 只挪最新那封会把行留在原地、少一封（MarkInbound 的归档同一个道理）。
//
// **按来源文件夹分组，每组一次 MOVE。** 一次登录挪一批，而不是每封信各登录
// 一次：网易对频繁登录会限流，二十封信挪二十次登录就是二十次被掐的机会，
// 而且慢二十倍。一组里服务器拒了就整组失败；服务器挪成了但个别信拿不到
// 新号的，那几封单独算失败（行还指着旧位置，下次同步会当成"信没了"，所以
// 宁可报出来）。
//
// 返回挪成功的封数、失败的 id 和失败的原因。一封失败不影响其他封。
func (s *Service) MoveInboundBatch(ctx context.Context, tenantID, ownerID int64, ids []int64, folderID int64, wholeThread bool) (MoveOutcome, error) {
	if len(ids) == 0 {
		return MoveOutcome{}, apierr.Invalid("MAIL_MOVE_EMPTY", "没有选中任何邮件")
	}
	if len(ids) > maxBatchMove {
		return MoveOutcome{}, apierr.Invalid("MAIL_MOVE_TOO_MANY", fmt.Sprintf("一次最多移动 %d 封", maxBatchMove))
	}
	target, err := s.resolveMoveTarget(ctx, tenantID, folderID)
	if err != nil {
		return MoveOutcome{}, err
	}
	items, failed := s.collectMoveItems(ctx, tenantID, ownerID, ids, wholeThread)
	if len(items) > maxBatchMove {
		// 卡在碰服务器之前：挪了一半再说「太多」，另一半还留在原地，比不挪更糟。
		return MoveOutcome{}, apierr.Invalid("MAIL_MOVE_TOO_MANY", fmt.Sprintf("这些会话展开后共 %d 封，一次最多移动 %d 封，请少勾几行", len(items), maxBatchMove))
	}
	moved := 0
	groups := map[moveGroup][]batchMoveItem{}
	var order []moveGroup
	// 这一批里本来就在目的地的那些位置。settleRejectedMove 拿它防重复计数。
	atTarget := map[hostSpot]bool{}
	for _, it := range items {
		switch {
		case target.accountID != 0 && it.accountID != target.accountID:
			failed = append(failed, moveFailure{id: it.id, kind: failOtherMailbox})
		case it.folder == roleSent:
			// 自己的回信。点名要挪它才算失败；跟着会话带出来的不算——列表
			// 一行是一条会话，会话里几乎总有自己回的信，它本来就不该动。
			// 从前不分，于是每拖一条带回信的会话都弹「1 封没成功」。
			if it.picked {
				failed = append(failed, moveFailure{id: it.id, kind: failSent})
			}
		case it.folder == target.erp:
			moved++ // 已经在那里了
			atTarget[hostSpot{accountID: it.accountID, uid: it.uid}] = true
		default:
			g := moveGroup{it.accountID, it.folder}
			if _, ok := groups[g]; !ok {
				order = append(order, g)
			}
			groups[g] = append(groups[g], it)
		}
	}

	// **从这里开始，这次移动和「页面还在不在等」脱钩。**
	//
	// 挪信要等这个信箱唯一的那条连接，而它常常正被后台下载占着；页面等不及
	// 走了（浏览器超时、nginx 掐线、人关了页面），请求的 ctx 就取消了。可
	// 连接池不认 ctx——排到了照样挪。从前接下来改库用的还是那个已经取消的
	// ctx，于是：信在服务器上进了文件夹，库里那一行还指着收件箱里一个不存在
	// 的号。对账随后把它当成「不见了」放进回收站（issue #694，生产上 15 封）。
	//
	// 所以规矩是：收下了就做完。和 SyncMailboxInteractive 给收信尾巴用的是
	// 同一招。前面那些校验仍然用请求自己的 ctx——人要是在碰服务器之前就走了，
	// 那就什么都不做，这同样是一个自洽的结果。
	work := context.WithoutCancel(ctx)
	for _, g := range order {
		n, bad := s.moveGroup(work, tenantID, ownerID, g, groups[g], target, atTarget)
		moved += n
		failed = append(failed, bad...)
	}

	out := MoveOutcome{Moved: moved, Reason: failureReasons(failed)}
	for _, f := range failed {
		out.Failed = append(out.Failed, f.id)
	}
	if ctx.Err() != nil && len(order) > 0 {
		// 没人在听这次的结果了，那就留在日志里：「页面报了错，信到底挪没挪」
		// 从前只能拿 nginx 的时间去对、去猜。
		s.log.Info("mail move finished after the caller had gone",
			"employee", ownerID, "moved", out.Moved, "failed", len(out.Failed), "why", out.Reason)
	}
	return out, nil
}

// collectMoveItems 把 id 换成库里的行；wholeThread 时展开成整条会话。
// 不是自己的、不存在的，直接算失败。
func (s *Service) collectMoveItems(ctx context.Context, tenantID, ownerID int64, ids []int64, wholeThread bool) ([]batchMoveItem, []moveFailure) {
	asked := make(map[int64]bool, len(ids))
	for _, id := range ids {
		asked[id] = true
	}
	seen := map[int64]bool{}
	var items []batchMoveItem
	var failed []moveFailure
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		row, err := s.q.GetInbound(ctx, store.GetInboundParams{TenantID: tenantID, ID: id})
		if err != nil || row.OwnerID != ownerID {
			failed = append(failed, moveFailure{id: id, kind: failNotYours})
			continue
		}
		if wholeThread && row.ThreadKey != "" {
			members, err := s.q.ListInboundThreadMembers(ctx, store.ListInboundThreadMembersParams{
				TenantID: tenantID, OwnerID: ownerID, AccountID: row.AccountID, ThreadKey: row.ThreadKey,
			})
			if err == nil && len(members) > 0 {
				for _, m := range members {
					if m.ID != id && seen[m.ID] {
						continue
					}
					seen[m.ID] = true
					items = append(items, batchMoveItem{
						id: m.ID, accountID: row.AccountID, uid: m.ImapUid, folder: m.Folder,
						messageID: m.MessageID, archived: m.ArchivedAt.Valid, picked: asked[m.ID],
					})
				}
				continue
			}
		}
		items = append(items, batchMoveItem{
			id: id, accountID: row.AccountID, uid: row.ImapUid, folder: row.Folder,
			messageID: row.MessageID, archived: row.ArchivedAt.Valid, picked: true,
		})
	}
	return items, failed
}

// moveGroup 在服务器上一次 MOVE 挪一组，然后逐封改行的身份。
//
// ctx 必须是和请求脱了钩的（调用方的事）：这里面每一步要么做完，要么留下
// 一句说得清的话，不能因为没人等了就停在半路。
func (s *Service) moveGroup(ctx context.Context, tenantID, ownerID int64, g moveGroup, items []batchMoveItem, target moveTarget, atTarget map[hostSpot]bool) (int, []moveFailure) {
	failAll := func(kind moveFailKind, host string) []moveFailure {
		out := make([]moveFailure, 0, len(items))
		for _, it := range items {
			out = append(out, moveFailure{id: it.id, kind: kind, host: host})
		}
		return out
	}
	acct, err := s.ownedAccount(ctx, tenantID, ownerID, g.accountID)
	if err != nil {
		s.log.Warn("could not move mail: the mailbox did not resolve",
			"account", g.accountID, "n", len(items), "err", err)
		return 0, failAll(failNoMailbox, "")
	}
	source, err := s.hostFolder(ctx, acct, g.folder)
	if err != nil {
		s.log.Warn("could not move mail: the source folder did not resolve",
			"account", g.accountID, "folder", g.folder, "n", len(items), "err", err)
		return 0, failAll(failHostRejected, err.Error())
	}
	uids := make([]uint32, 0, len(items))
	for _, it := range items {
		uids = append(uids, uint32(it.uid))
	}
	movedUIDs, err := s.mailbox.MoveMessages(ctx, acct, source, uids, target.host)
	if err != nil {
		s.log.Warn("batch move rejected by host", "account", g.accountID, "from", source, "to", target.host, "n", len(uids), "err", err)
		return s.settleRejectedMove(ctx, tenantID, acct, source, items, target, atTarget, err)
	}
	moved := 0
	var failed []moveFailure
	for _, it := range items {
		if f, ok := s.settleMovedItem(ctx, tenantID, acct, it, target, movedUIDs); !ok {
			failed = append(failed, f)
			continue
		}
		moved++
	}
	return moved, failed
}

// settleMovedItem 给一封已经在服务器上挪完的信记账：行的身份改到新位置。
func (s *Service) settleMovedItem(ctx context.Context, tenantID int64, acct MailAccount, it batchMoveItem, target moveTarget, movedUIDs map[uint32]uint32) (moveFailure, bool) {
	newUID, known := movedUIDs[uint32(it.uid)]
	var searchErr error
	if !known {
		// 服务器没说新号：按 Message-ID 在目的地找一次。
		u, found, err := s.mailbox.FindUIDByMessageID(ctx, acct, target.host, it.messageID)
		if err == nil && found {
			newUID, known = u, true
		}
		searchErr = err
	}

	// 服务器那边到此为止，下面只碰库。表从这里才开始走，见 moveSettleBudget。
	db, cancel := context.WithTimeout(ctx, moveSettleBudget)
	defer cancel()

	if !known {
		// 没说新号、又搜不到，也可能是这封信根本不是这一次挪的：页面等不及，
		// 人又点了一次，上一次请求已经挪完并记好了账，这一次的 MOVE 落在一个
		// 不存在的号上（会给新号的服务器对这种情况是空操作，不报错）。
		if s.alreadyAt(db, tenantID, it.id, target.erp) {
			return moveFailure{}, true
		}
		s.log.Warn("moved on host but lost track of the new uid",
			"id", it.id, "account", it.accountID, "from", it.folder, "uid", it.uid, "to", target.host, "err", searchErr)
		return moveFailure{id: it.id, kind: failLostTrack}, false
	}

	err := s.mergeRepoint(db, tenantID, it.accountID, it.folder, it.uid, target.erp, int64(newUID), it.messageID)
	if errors.Is(err, errRepointSourceGone) && s.alreadyAt(db, tenantID, it.id, target.erp) {
		return moveFailure{}, true // 同上：已经有人把它记到目的地了
	}
	if err != nil {
		// 从前这一支一个字都不记。生产上被掐断的 20 次，没有一次在日志里
		// 留下「账没记上」这句话。
		s.log.Warn("moved on host but could not record it",
			"id", it.id, "account", it.accountID, "from", it.folder, "uid", it.uid,
			"to", target.erp, "new_uid", newUID, "err", err)
		return moveFailure{id: it.id, kind: failNotRecorded}, false
	}
	if target.erp == roleInbox && it.archived {
		// 挪回收件箱就是要它回到收件箱，不是回到归档。
		if err := s.q.ClearInboundArchived(db, store.ClearInboundArchivedParams{TenantID: tenantID, ID: it.id}); err != nil {
			s.log.Warn("moved to inbox but could not clear archived_at", "id", it.id, "err", err)
		}
	}
	// 挪进垃圾邮件：平反标记要一起去掉，否则 folder 是 JUNK 而视图仍然
	// 说它在收件箱。见 ClearInboundNotJunk 上的说明。
	//
	// 无条件清，不先读一遍它是不是真的置着：一次写比一次读加一次写便宜，
	// 而「本来就是 FALSE」再写一次 FALSE 什么也不会发生。
	if target.erp == roleJunk {
		if err := s.q.ClearInboundNotJunk(db, store.ClearInboundNotJunkParams{TenantID: tenantID, ID: it.id}); err != nil {
			s.log.Warn("moved to junk but could not clear not_junk", "id", it.id, "err", err)
		}
	}
	return moveFailure{}, true
}

// alreadyAt 说这封信在库里是不是已经记在目的地了。
func (s *Service) alreadyAt(ctx context.Context, tenantID, id int64, erpFolder string) bool {
	place, err := s.q.GetInboundPlace(ctx, store.GetInboundPlaceParams{TenantID: tenantID, ID: id})
	return err == nil && place.Folder == erpFolder
}

// settleRejectedMove 处理「服务器说挪不了」。
//
// 被拒不等于信没到该去的地方。263 对一个已经不在原处的号就是直接拒绝，而号
// 不在原处最常见的原因恰恰是它已经被挪过去了：
//
//   - 页面等不及，人又拖了一次。两次请求都在排队等连接，第一次挪完并记了账，
//     第二次手里还是旧号。→ 库里已经记在目的地，算成功。
//   - 更早的一次移动挪了但没记上账（修这个问题之前被页面掐断的那些），后来
//     同步把同一封信从文件夹里另收了一行。收件箱里那一行成了空壳，人看它
//     「还在」，再拖一次。→ 见 mergeOntoFiledCopies。
//
// 其余的才是真的没挪成，带着服务器的原话报出去。
func (s *Service) settleRejectedMove(ctx context.Context, tenantID int64, acct MailAccount, source string, items []batchMoveItem, target moveTarget, atTarget map[hostSpot]bool, cause error) (int, []moveFailure) {
	db, cancel := context.WithTimeout(ctx, moveSettleBudget)
	defer cancel()

	moved := 0
	var stuck []batchMoveItem
	for _, it := range items {
		if s.alreadyAt(db, tenantID, it.id, target.erp) {
			moved++
			continue
		}
		stuck = append(stuck, it)
	}
	if moved > 0 {
		s.log.Info("the host refused a move for mail that was already at its destination; counted as moved",
			"account", acct.AccountID, "to", target.erp, "n", moved)
	}
	merged, counted := s.mergeOntoFiledCopies(ctx, tenantID, acct, source, stuck, target, atTarget)
	moved += counted

	var failed []moveFailure
	for _, it := range stuck {
		if merged[it.id] {
			continue
		}
		failed = append(failed, moveFailure{id: it.id, kind: failHostRejected, host: cause.Error()})
	}
	return moved, failed
}

// mergeOntoFiledCopies 认出「这一行是个空壳，信其实已经在目的文件夹里另有
// 一行」的情况，把两行并成一行。回并掉了哪些，以及其中几封该算进「挪成功」。
//
// 三样都对上才并：
//
//	一、目的文件夹里有同一个 Message-ID 的一行活的；
//	二、去问服务器，原来那个号在原来的文件夹里确实不存在了；
//	三、mergeRepoint 自己的那些守卫。
//
// 第二条不能省。服务器拒绝的原因可以和「信不在了」毫无关系（配额满了、目的
// 文件夹出了问题），而同一封信在收件箱和文件夹里各有一份是正当的状态（Gmail
// 的标签就是这样）。不问就并，收件箱里一封真实存在的信会从系统里消失。
func (s *Service) mergeOntoFiledCopies(ctx context.Context, tenantID int64, acct MailAccount, source string, stuck []batchMoveItem, target moveTarget, atTarget map[hostSpot]bool) (map[int64]bool, int) {
	merged := map[int64]bool{}
	ids := make([]string, 0, len(stuck))
	for _, it := range stuck {
		if it.messageID != "" {
			ids = append(ids, it.messageID)
		}
	}
	if len(ids) == 0 {
		return merged, 0
	}
	lookup, cancel := context.WithTimeout(ctx, moveSettleBudget)
	found, err := s.q.FindInboundMovedElsewhere(lookup, store.FindInboundMovedElsewhereParams{
		TenantID: tenantID, AccountID: acct.AccountID, MessageIds: ids,
	})
	cancel()
	if err != nil {
		s.log.Warn("could not check whether the refused mail is already filed", "account", acct.AccountID, "err", err)
		return merged, 0
	}
	filed := map[string]store.FindInboundMovedElsewhereRow{}
	for _, f := range found {
		if _, seen := filed[f.MessageID]; !seen && f.Folder == target.erp {
			filed[f.MessageID] = f
		}
	}
	var ask []uint32
	for _, it := range stuck {
		if _, ok := filed[it.messageID]; ok {
			ask = append(ask, uint32(it.uid))
		}
	}
	if len(ask) == 0 {
		return merged, 0
	}
	live, err := s.mailbox.FetchFlags(ctx, acct, source, ask)
	if err != nil {
		s.log.Warn("could not ask the host whether the refused mail is still in its folder",
			"account", acct.AccountID, "folder", source, "err", err)
		return merged, 0
	}

	db, cancel := context.WithTimeout(ctx, moveSettleBudget)
	defer cancel()
	counted := 0
	for _, it := range stuck {
		copyAt, ok := filed[it.messageID]
		if !ok {
			continue
		}
		if _, there := live[uint32(it.uid)]; there {
			continue // 信还在原处：服务器是真的不让挪
		}
		if err := s.mergeRepoint(db, tenantID, it.accountID, it.folder, it.uid, copyAt.Folder, copyAt.ImapUid, it.messageID); err != nil {
			s.log.Warn("could not merge a stale row onto the copy already filed",
				"id", it.id, "account", it.accountID, "to", copyAt.Folder, "err", err)
			continue
		}
		merged[it.id] = true
		// 文件夹里那一份如果本来就在这一批里（整条会话一起拖时它会被带出来），
		// 它已经按「本来就在那儿」数过一次了：一封信不数两遍。
		if !atTarget[hostSpot{accountID: it.accountID, uid: copyAt.ImapUid}] {
			counted++
		}
		s.log.Info("merged a stale row onto the copy of the same mail already filed in the destination",
			"id", it.id, "account", it.accountID, "from", it.folder, "uid", it.uid, "to", copyAt.Folder)
	}
	return merged, counted
}
