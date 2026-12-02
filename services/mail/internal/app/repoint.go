package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/sgao19/erp-go/services/mail/internal/store"
)

// 一封信在邮箱服务器上换了位置之后，把库里那一行改过去。
//
// 人挪的（mailmove.go）、写回队列挪的、对账发现在别处被挪走的（flagsync.go），
// 收尾都走这里。

// errRepointSourceGone 说要改指的那一行已经不在老位置上了。
var errRepointSourceGone = errors.New("no row at the old position")

// mergeRepoint 把挪过的信的本地行改指向它在新文件夹里的新 UID——必要时先清场。
//
// 清场针对的是一场几乎必输的赛跑：MoveMessages 一执行，目的文件夹的 IDLE
// 立刻收到推送，同步抢在这里之前把挪过去的信当新邮件下载了一遍。于是目的
// 位置已经被同一封信的年轻副本占住，原来的 RepointInbound 撞上唯一约束、
// 记条 warn 就放弃——旧行留在旧文件夹，一封信从此两行。RepointInbound 的
// 注释早写着「one mail, two rows」是它要防的事，但它防不过 IDLE 的速度。
//
// 合并的方向是**保旧弃新**：旧行带着阅读状态、星标和被引用的 id（智能转换
// 任务等都指着它）；年轻副本是几秒前才落库的，什么都不带。清场走 purgeOne，
// 行、附件、缓存图片、原始邮件对象一起走，不给存储留孤儿。
//
// 只有占位者与被挪的信是同一个 Message-ID 才清（两者都非空）。占位者是别的
// 信意味着 UID 语义出了更大的问题，这里不该猜——保持原来的行为：改不动，
// 记 warn，两行都留着等人看。
//
// **先确认老位置上真有这一行。** 没有的话什么都不做，回 errRepointSourceGone。
// 少了这一步，「同一封信的年轻副本」这条判断会认错人：同一封信被挪了两次
// （页面等不及，人又拖了一次；两次请求都排在连接后面），第一次已经把行改到了
// 目的地，第二次再来收尾时目的位置上坐着的正是这封信自己——照「年轻副本」清掉，
// 这封信在库里就一行都不剩了。
func (s *Service) mergeRepoint(ctx context.Context, tenantID, accountID int64, oldFolder string, oldUID int64, newFolder string, newUID int64, messageID string) error {
	return s.mergeRepointAs(ctx, tenantID, accountID, oldFolder, oldUID, newFolder, newUID, messageID, false)
}

// mergeRepointAlive 是 mergeRepoint 的「跟过去，而且它是活的」版本：改位置的
// 同时摘掉回收站标记。
//
// 只给一个地方用——对账发现一封不在收件箱里的信其实躺在某个文件夹里
// （mirrorDepartures 里那一支）。那一行可能早先被当成「不见了」放进了回收站；
// 跟过去之后它代表的就是文件夹里那封信，而那封信在服务器上没被删。标记不摘，
// 这封信在系统里就只有回收站看得到，三十天后被清掉。
func (s *Service) mergeRepointAlive(ctx context.Context, tenantID, accountID int64, oldFolder string, oldUID int64, newFolder string, newUID int64, messageID string) error {
	return s.mergeRepointAs(ctx, tenantID, accountID, oldFolder, oldUID, newFolder, newUID, messageID, true)
}

func (s *Service) mergeRepointAs(ctx context.Context, tenantID, accountID int64, oldFolder string, oldUID int64, newFolder string, newUID int64, messageID string, revive bool) error {
	if oldFolder == newFolder && oldUID == newUID {
		return nil // 挪了个寂寞：已经在该在的位置上
	}
	src, err := s.q.GetInboundByFolderUID(ctx, store.GetInboundByFolderUIDParams{
		TenantID: tenantID, AccountID: accountID, Folder: oldFolder, ImapUid: oldUID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errRepointSourceGone
		}
		return err
	}
	var occupant *store.GetInboundByFolderUIDRow
	occ, err := s.q.GetInboundByFolderUID(ctx, store.GetInboundByFolderUIDParams{
		TenantID: tenantID, AccountID: accountID, Folder: newFolder, ImapUid: newUID,
	})
	switch {
	case err == nil:
		occupant = &occ
	case !errors.Is(err, pgx.ErrNoRows):
		return err
	}
	switch planRepoint(src, occupant, messageID) {
	case repointAlreadyThere:
		return nil
	case repointBlocked:
		// 位置被一封不同的信占着——不猜，留给人看。
		return fmt.Errorf("destination %s/%d is held by a different message", newFolder, newUID)
	case repointClearDuplicate:
		// 同一封信的年轻副本。清掉它，位置让给带着历史的旧行。
		//
		// 两步走的是现成的销毁路径：purgeOne 只肯销毁回收站里的行（deleted_at
		// 非空是它的守卫，防误删），所以先把副本软删进回收站，再销毁。不为
		// 这一处发明绕开守卫的新删法。软删认的是副本的 id，不是这个位置——
		// 见 BinInboundByID。
		if err := s.q.BinInboundByID(ctx, store.BinInboundByIDParams{TenantID: tenantID, ID: occ.ID}); err != nil {
			return fmt.Errorf("bin the freshly synced duplicate: %w", err)
		}
		if err := s.purgeOne(ctx, tenantID, occ.OwnerID, occ.ID, occ.RawKey); err != nil && !s.rowIsGone(ctx, tenantID, occ.ID) {
			return fmt.Errorf("clear the freshly synced duplicate: %w", err)
		}
		s.log.Info("cleared a duplicate the sync raced in ahead of a move",
			"account", accountID, "folder", newFolder, "uid", newUID)
	}
	n, err := s.q.RepointInbound(ctx, store.RepointInboundParams{
		TenantID: tenantID, AccountID: accountID,
		OldFolder: oldFolder, OldUid: oldUID,
		NewFolder: newFolder, NewUid: newUID,
		Revive: revive,
	})
	if err != nil {
		return err
	}
	if n == 0 {
		// 开头确认过它在，现在却一行没改到：中间被另一路改走了。
		return errRepointSourceGone
	}
	return nil
}

// repointPlan 是 mergeRepoint 看过两个位置之后决定怎么收尾。
type repointPlan int

const (
	// repointPlain：目的位置空着，直接改。
	repointPlain repointPlan = iota
	// repointAlreadyThere：目的位置上坐的就是这一行自己，什么都不用做。
	repointAlreadyThere
	// repointClearDuplicate：目的位置是同一封信的年轻副本，清掉再改。
	repointClearDuplicate
	// repointBlocked：目的位置是另一封信，不猜。
	repointBlocked
)

// planRepoint 拿老位置上的行和目的位置上的行（没有就是 nil）定怎么收尾。
//
// **先比是不是同一行，再比是不是同一封信。** 顺序反过来就会出事：人的那次
// 移动和对账可以同时给同一封信收尾，中间没有锁；这一路读完老位置、还没读
// 目的位置的那一瞬间，另一路已经把这一行改了过去——于是目的位置上坐着的是
// 它自己，Message-ID 当然也相同。只比 Message-ID 的话，它会被当成「年轻副本」
// 清掉，这封信在库里就一行都不剩了。
func planRepoint(src store.GetInboundByFolderUIDRow, occupant *store.GetInboundByFolderUIDRow, messageID string) repointPlan {
	switch {
	case occupant == nil:
		return repointPlain
	case occupant.ID == src.ID:
		return repointAlreadyThere
	case messageID != "" && occupant.MessageID == messageID:
		return repointClearDuplicate
	default:
		return repointBlocked
	}
}

// rowIsGone 说这个 id 的行是不是已经不在库里了。
//
// 给 mergeRepoint 清副本那一步用：purgeOne 说「没删到」时，要分得清是没删成
// （对象存储那边失败，副本还在）还是已经被另一路删掉了（那就不算失败）。
func (s *Service) rowIsGone(ctx context.Context, tenantID, id int64) bool {
	_, err := s.q.GetInboundPlace(ctx, store.GetInboundPlaceParams{TenantID: tenantID, ID: id})
	return errors.Is(err, pgx.ErrNoRows)
}
