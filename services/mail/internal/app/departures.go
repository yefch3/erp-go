package app

import (
	"context"
	"sync"
	"time"

	"github.com/sgao19/erp-go/services/mail/internal/store"
)

// 一封信不在原来的文件夹里了，而回收站、归档、垃圾箱、库里别的文件夹都没有它。
// 这时有两种可能，对账当场分不出来：
//
//	它真不见了——在别的客户端里删掉，回收站也清了。
//	它在一个这一轮还没同步到的文件夹里——一轮只同步 maxFoldersPerPass 个，
//	建了八十多个文件夹的信箱要七八轮才轮完一遍。
//
// 从前一律当成前一种，当场放进回收站。issue #694 生产上那 15 封都是后一种：
// 人把信拖进了文件夹，系统却说它「不见了」。
//
// 现在等一等：记下「第一次发现它不见」的时刻，直到这个信箱的每个文件夹都在
// 那之后同步过一遍。那时它要是在哪个文件夹里，同步已经把它收了进来，对账会
// 跟过去（mirrorDepartures 里 movedTo 那一支）；还是哪儿都没有，才算真不见了。
//
// 「第一次发现」只记在内存里，不落库：
//
//   - 它只决定「再等几轮」，不决定对错。进程重启丢了就是重新开始等，最坏多等
//     一遍轮转。
//   - 落库要给 email_inbound 加一列、每封不见的信多写一次，而这是个一天碰不上
//     几次的状态。
//
// 时刻用的是数据库的钟（FolderSyncCoverage 顺带回的 now()），因为要拿它和
// mail_sync_state.last_synced_at 比，而那一列是数据库写的。拿应用这台机器的
// 钟去比，两边差个一两秒就会把「发现之前同步的文件夹」算成「之后同步的」。

// departureGrace 是最多等多久。
//
// 等得有个头：某个文件夹要是一直同步不了（服务器上删了而登记还在、名字编码
// 出了问题），「每个文件夹都看过」就永远不成立，不见的信会永远赖在收件箱里。
// 一天之后不等了，照从前的办法放进回收站——那仍然只是软删，放错了的话，下次
// 在文件夹里找到它时会被拿回来（mergeRepointAlive）。
const departureGrace = 24 * time.Hour

// folderCoverage 是 FolderSyncCoverage 的回答：这个信箱里同步会去看的文件夹
// 看到什么程度了。
type folderCoverage struct {
	// folders 是一共几个，never 是其中几个从没同步过。
	folders, never int64
	// oldest 是最久没同步的那个上次同步的时刻；一个都没同步过时是零值。
	oldest time.Time
	// askedAt 是数据库此刻的钟。
	askedAt time.Time
}

// settledSince 说：一封信从 seen 那一刻起就找不到了，现在能不能下结论。
func (c folderCoverage) settledSince(seen time.Time) bool {
	if c.folders == 0 {
		return true // 没有别的文件夹可找
	}
	if !c.askedAt.Before(seen.Add(departureGrace)) {
		return true // 等够久了
	}
	// 「之后」是严格的：同一刻同步的文件夹，可能是在信被挪走之前读的。
	return c.never == 0 && c.oldest.After(seen)
}

// departureScope 是一次对账的范围：哪个信箱的哪个文件夹。
type departureScope struct {
	tenantID, accountID int64
	folder              string
}

// departureKey 认的是「这一行在这个 UID 上」。带上 UID 是因为同一行可以被挪
// 回来再走一次：那是一次新的离开，要重新计时，不能沿用上一次的时刻。
type departureKey struct {
	id, uid int64
}

// departureWatch 记着哪些信「发现不见了、还没下结论」，以及各自第一次被发现
// 的时刻。零值可用。
type departureWatch struct {
	mu      sync.Mutex
	pending map[departureScope]map[departureKey]time.Time
}

func (w *departureWatch) load(scope departureScope) map[departureKey]time.Time {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.pending[scope]
}

// store 用这一轮的结果整份替换上一轮的：没再被提到的行（跟过去了、放进回收站
// 了、又出现了）就此忘掉，不用另外清理。
func (w *departureWatch) store(scope departureScope, still map[departureKey]time.Time) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(still) == 0 {
		delete(w.pending, scope)
		return
	}
	if w.pending == nil {
		w.pending = map[departureScope]map[departureKey]time.Time{}
	}
	w.pending[scope] = still
}

func (w *departureWatch) forget(scope departureScope) {
	w.store(scope, nil)
}

// departureHold 是一轮对账里「先别下结论」这件事的账本。
type departureHold struct {
	s     *Service
	ctx   context.Context
	scope departureScope
	// before 是上一轮留下的，still 是这一轮之后还在等的。
	before, still map[departureKey]time.Time
	// cover 问过一次就留着；一轮里不见的信可能有好几封，问一次够了。
	cover *folderCoverage
	// asked 之后 cover 仍是 nil 就是没问到。
	asked bool
}

func (s *Service) holdDepartures(ctx context.Context, scope departureScope) *departureHold {
	return &departureHold{
		s: s, ctx: ctx, scope: scope,
		before: s.departures.load(scope),
		still:  map[departureKey]time.Time{},
	}
}

// keep 说这封「哪儿都找不到」的信这一轮是不是先留着不动。
func (h *departureHold) keep(r store.ListRecentForReconcileRow) bool {
	if r.MessageID == "" {
		// 没有 Message-ID 就认不出「另一个文件夹里那封是它」，等不出结果。
		return false
	}
	key := departureKey{id: r.ID, uid: r.ImapUid}
	first, known := h.before[key]
	c, ok := h.coverage()
	if !ok {
		// 问不到文件夹看到哪儿了：不知道就不下结论，已经记着的时刻带到下一轮。
		if known {
			h.still[key] = first
		}
		return true
	}
	if !known {
		first = c.askedAt
	}
	if c.settledSince(first) {
		return false
	}
	h.still[key] = first
	if !known {
		// 只在第一次说一遍：之后每一轮都还在等，逐轮记就是同一句话刷屏。
		h.s.log.Info("mail left its folder and is in no folder looked at so far; not binning it until every folder has been looked at",
			"account", h.scope.accountID, "folder", h.scope.folder,
			"uid", r.ImapUid, "message_id", r.MessageID,
			"folders", c.folders, "never_synced", c.never)
	}
	return true
}

func (h *departureHold) coverage() (folderCoverage, bool) {
	if h.asked {
		if h.cover == nil {
			return folderCoverage{}, false
		}
		return *h.cover, true
	}
	h.asked = true
	row, err := h.s.q.FolderSyncCoverage(h.ctx, store.FolderSyncCoverageParams{
		TenantID: h.scope.tenantID, AccountID: h.scope.accountID,
		Roles: []string{roleCustom, roleSystem},
	})
	if err != nil {
		h.s.log.Warn("could not tell how far the folders have been looked at; leaving missing mail alone this pass",
			"account", h.scope.accountID, "err", err)
		return folderCoverage{}, false
	}
	c := folderCoverage{folders: row.Folders, never: row.NeverSynced, askedAt: row.AskedAt.Time}
	if row.OldestSync.Valid {
		c.oldest = row.OldestSync.Time
	}
	h.cover = &c
	return c, true
}

// waiting 是这一轮之后还在等的封数。
func (h *departureHold) waiting() int { return len(h.still) }

// done 把这一轮的结果记下来，给下一轮用。
func (h *departureHold) done() { h.s.departures.store(h.scope, h.still) }
