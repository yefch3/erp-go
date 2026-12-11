package app

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/sgao19/erp-go/pkg/apierr"
	"github.com/sgao19/erp-go/pkg/livefeed"
	"github.com/sgao19/erp-go/pkg/outbox"
	"github.com/sgao19/erp-go/pkg/pgdb"
	"github.com/sgao19/erp-go/services/approval/internal/store"
)

// decisionEvent is the payload business services consume. It is
// self-contained on purpose: a consumer never calls back to ask what happened.
type decisionEvent struct {
	InstanceID int64           `json:"instance_id"`
	BizType    string          `json:"biz_type"`
	BizID      int64           `json:"biz_id"`
	BizNo      string          `json:"biz_no"`
	Result     string          `json:"result"`
	ActedBy    int64           `json:"acted_by"`
	Comment    string          `json:"comment"`
	Summary    json.RawMessage `json:"biz_summary,omitempty"`
	NodeSeq    int32           `json:"node_seq,omitempty"`
}

// Act records one approver's decision and moves the instance forward.
//
// The whole state change is one transaction; the event is appended to the
// outbox inside it, so "instance approved" and "ApprovalApproved published"
// can never disagree.
func (s *Service) Act(ctx context.Context, tenantID, actorID, taskID int64, action Action, comment string) (store.ApprovalInstance, []store.ApprovalTask, error) {
	// Read first, outside the transaction, so the role lookup that a next
	// node may need does not happen with locks held. Everything read here is
	// re-checked under lock below.
	task, err := s.q.GetTaskForUpdate(ctx, store.GetTaskForUpdateParams{TenantID: tenantID, ID: taskID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return store.ApprovalInstance{}, nil, apierr.NotFound("AP_TASK_NOT_FOUND", "审批任务不存在")
		}
		return store.ApprovalInstance{}, nil, err
	}
	inst, err := s.q.GetInstance(ctx, store.GetInstanceParams{TenantID: tenantID, ID: task.InstanceID})
	if err != nil {
		return store.ApprovalInstance{}, nil, err
	}
	if inst.BizType == reimbursementBizType && actorID == inst.SubmitterID {
		admin, err := s.isSuperAdmin(ctx, actorID)
		if err != nil {
			return store.ApprovalInstance{}, nil, err
		}
		if !admin {
			return store.ApprovalInstance{}, nil, apierr.Permission("AP_REIMBURSEMENT_SELF", "只有超级管理员可以审批自己的报销")
		}
	}
	if inst.BizType == "CONTRACT" {
		if actorID == inst.SubmitterID {
			allowed, err := s.canContractSelfConfirm(ctx, actorID)
			if err != nil {
				return store.ApprovalInstance{}, nil, err
			}
			if !allowed {
				return store.ApprovalInstance{}, nil, apierr.Permission("AP_CONTRACT_SELF", "普通销售提交的合同需要上级负责人确认，不能本人审批")
			}
		}
		if action == ActionReject {
			action = ActionReturn
		}
	}
	// Normally only the assignee may decide. A tenant's SUPER_ADMIN is the
	// recovery boundary for every document type: they must be able to unblock
	// a historical task assigned to somebody who left or was misconfigured.
	// The event records actorID rather than attributing the decision to the
	// original assignee. Shared queues check the current role grant.
	sharedFinanceTask := inst.BizType == reimbursementBizType && task.AssigneeID == 0
	shippingTask := inst.BizType == shippingApprovalBizType
	var sharedApprovers []int64
	if shippingTask {
		sharedApprovers, err = s.shippingApprovers(ctx)
		if err != nil {
			return store.ApprovalInstance{}, nil, err
		}
		if !slices.Contains(sharedApprovers, actorID) {
			return store.ApprovalInstance{}, nil, apierr.Permission("AP_SHIPPING_APPROVAL_FORBIDDEN", "你没有审批物流实单的权限")
		}
		if action != ActionApprove && strings.TrimSpace(comment) == "" {
			return store.ApprovalInstance{}, nil, apierr.Invalid("AP_SHIPPING_REASON_REQUIRED", "请填写驳回原因")
		}
	} else if sharedFinanceTask {
		sharedApprovers, err = s.reimbursementApprovers(ctx)
		if err != nil {
			return store.ApprovalInstance{}, nil, err
		}
		if !slices.Contains(sharedApprovers, actorID) {
			return store.ApprovalInstance{}, nil, apierr.Permission("AP_REIMBURSEMENT_APPROVAL_FORBIDDEN", "你没有报销审批权限")
		}
	} else if inst.BizType == reimbursementBizType && inst.Status != statusRunning {
		return store.ApprovalInstance{}, nil, apierr.Conflict("AP_INSTANCE_FINISHED", "该审批已结束")
	} else if task.AssigneeID != actorID {
		override, err := s.canSuperAdminOverride(ctx, inst.BizType, actorID)
		if err != nil {
			return store.ApprovalInstance{}, nil, err
		}
		if !override {
			return store.ApprovalInstance{}, nil, apierr.Permission("AP_NOT_ASSIGNEE", "该审批任务不属于当前用户")
		}
	}

	var nextNode *store.ApprovalNode
	var nextAssignees []int64
	if action == ActionApprove && inst.BizType != "CONTRACT" && !sharedFinanceTask && !shippingTask {
		nodes, err := s.q.ListNodes(ctx, store.ListNodesParams{
			TenantID: tenantID, DefinitionID: inst.DefinitionID,
		})
		if err != nil {
			return store.ApprovalInstance{}, nil, err
		}
		// Skip past any later node with nobody to assign - a reporting line
		// that ran out, typically. A nil result means this decision finishes
		// the flow.
		at := indexOfSeq(nodes, task.NodeSeq)
		if nextNode, nextAssignees, err = s.firstStaffedNode(ctx, nodes, at+1, inst.SubmitterID); err != nil {
			return store.ApprovalInstance{}, nil, err
		}
	}

	var out store.ApprovalInstance
	var created []store.ApprovalTask
	// Whose queue this decision disturbs: colleagues whose parallel task is
	// now moot, and the next approver. The submitter is told separately —
	// their queue did not change, their document did.
	var stale []int64
	err = pgdb.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		locked, err := q.GetInstanceForUpdate(ctx, store.GetInstanceForUpdateParams{TenantID: tenantID, ID: inst.ID})
		if err != nil {
			return err
		}
		if locked.Status != statusRunning {
			return apierr.Conflict("AP_INSTANCE_FINISHED", "该审批已结束")
		}
		if shippingTask && locked.CurrentSeq != task.NodeSeq {
			return apierr.Conflict("AP_TASK_NOT_CURRENT", "该审批任务已不在当前环节")
		}
		out = locked

		var sharedActorID int64
		if sharedFinanceTask || shippingTask {
			sharedActorID = actorID
		}
		acted, err := q.ActOnTask(ctx, store.ActOnTaskParams{
			TenantID: tenantID, ID: taskID, Status: taskStatusFor(action), Comment: comment,
			SharedActorID: sharedActorID,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				// Someone else acted on this task between the read and the lock.
				return apierr.Conflict("AP_TASK_ALREADY_ACTED", "该任务已被处理")
			}
			return err
		}

		if shippingTask || action != ActionApprove {
			cancelled, err := s.finish(ctx, q, tx, tenantID, locked, taskStatusFor(action), actorID, comment, &out)
			stale = append(stale, cancelled...)
			return err
		}

		// ALL mode waits for every assignee at this node; ANY closes the rest.
		node, err := q.GetNode(ctx, store.GetNodeParams{
			TenantID: tenantID, DefinitionID: locked.DefinitionID, Seq: acted.NodeSeq,
		})
		if err != nil {
			return err
		}
		if node.ApproveMode == "ALL" {
			pending, err := q.CountPendingAtNode(ctx, store.CountPendingAtNodeParams{
				TenantID: tenantID, InstanceID: locked.ID, NodeSeq: acted.NodeSeq,
			})
			if err != nil {
				return err
			}
			if pending > 0 {
				return nil // still waiting on colleagues; instance unchanged
			}
		} else {
			// ANY mode: this decision speaks for the node, so the colleagues
			// still holding it need to know it is no longer theirs to make.
			skipped, err := q.CloseSiblingTasks(ctx, store.CloseSiblingTasksParams{
				TenantID: tenantID, InstanceID: locked.ID, NodeSeq: acted.NodeSeq, Status: taskSkipped,
			})
			if err != nil {
				return err
			}
			stale = append(stale, skipped...)
		}

		if nextNode == nil {
			cancelled, err := s.finish(ctx, q, tx, tenantID, locked, statusApproved, actorID, comment, &out)
			stale = append(stale, cancelled...)
			return err
		}
		// Guard against the definition being edited between the two reads.
		fresh, err := q.GetNode(ctx, store.GetNodeParams{
			TenantID: tenantID, DefinitionID: locked.DefinitionID, Seq: nextNode.Seq,
		})
		if err != nil || fresh.ID != nextNode.ID {
			return apierr.Conflict("AP_FLOW_CHANGED", "审批流已变更，请重试")
		}
		if out, err = q.AdvanceInstance(ctx, store.AdvanceInstanceParams{
			TenantID: tenantID, ID: locked.ID, CurrentSeq: nextNode.Seq,
		}); err != nil {
			return err
		}
		created, err = createTasks(ctx, q, tenantID, locked.ID, *nextNode, nextAssignees)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(decisionEvent{
			InstanceID: locked.ID, BizType: locked.BizType, BizID: locked.BizID, BizNo: locked.BizNo,
			Result: "ADVANCED", ActedBy: actorID, Comment: comment, Summary: locked.BizSummary, NodeSeq: nextNode.Seq,
		})
		if err != nil {
			return err
		}
		return outbox.Append(ctx, tx, outbox.Event{TenantID: tenantID, AggregateType: "approval",
			AggregateID: instanceKey(locked.ID), EventType: "ApprovalAdvanced", Payload: payload})
	})
	if err != nil {
		return store.ApprovalInstance{}, nil, err
	}
	// After the commit, never inside it: a hint about a change that rolled
	// back would send browsers to read something that never happened.
	if sharedFinanceTask || shippingTask {
		stale = append(stale, sharedApprovers...)
		stale = append(stale, task.AssigneeID)
	} else {
		stale = append(stale, task.AssigneeID)
	}
	s.nudge(ctx, tenantID, append(stale, assigneesOf(created)...), livefeed.TodoChanged, subjectOf(inst))
	// The submitter is told on EVERY decision, not only the one that ends the
	// flow. They are the person watching hardest, and until now a contract
	// could move from the first approver to the second while their page still
	// showed it sitting at the first — visible only by reloading by hand.
	s.nudge(ctx, tenantID, []int64{inst.SubmitterID}, livefeed.DocChanged, subjectOf(inst))
	return out, created, nil
}

func (s *Service) canSuperAdminOverride(ctx context.Context, bizType string, actorID int64) (bool, error) {
	if strings.TrimSpace(bizType) == "" {
		return false, nil
	}
	return s.isSuperAdmin(ctx, actorID)
}

func (s *Service) isSuperAdmin(ctx context.Context, actorID int64) (bool, error) {
	if actorID == 0 || s.dir == nil {
		return false, nil
	}
	members, found, err := s.dir.RoleMembersByCode(ctx, superAdminRoleCode)
	if err != nil || !found {
		return false, err
	}
	for _, memberID := range members {
		if memberID == actorID {
			return true, nil
		}
	}
	return false, nil
}

// indexOfSeq locates a node by its seq; -1 when the definition changed under
// us, which the guard further down turns into a retryable conflict.
func indexOfSeq(nodes []store.ApprovalNode, seq int32) int {
	for i, n := range nodes {
		if n.Seq == seq {
			return i
		}
	}
	return -1
}

// finish closes the instance, cancels what is still pending and appends the
// decision event in the same transaction. It reports whose pending tasks it
// cancelled so they can be told.
func (s *Service) finish(ctx context.Context, q *store.Queries, tx pgx.Tx, tenantID int64, inst store.ApprovalInstance, result string, actorID int64, comment string, out *store.ApprovalInstance) ([]int64, error) {
	cancelled, err := q.CancelInstanceTasks(ctx, store.CancelInstanceTasksParams{
		TenantID: tenantID, InstanceID: inst.ID,
	})
	if err != nil {
		return nil, err
	}
	finished, err := q.FinishInstance(ctx, store.FinishInstanceParams{
		TenantID: tenantID, ID: inst.ID, Status: result,
	})
	if err != nil {
		return cancelled, err
	}
	*out = finished

	payload, err := json.Marshal(decisionEvent{
		InstanceID: inst.ID, BizType: inst.BizType, BizID: inst.BizID, BizNo: inst.BizNo,
		Result: result, ActedBy: actorID, Comment: comment, Summary: inst.BizSummary,
	})
	if err != nil {
		return cancelled, err
	}
	return cancelled, outbox.Append(ctx, tx, outbox.Event{
		TenantID: tenantID, AggregateType: "approval",
		AggregateID: instanceKey(inst.ID), EventType: eventTypeFor(result),
		Payload: payload,
	})
}

func taskStatusFor(a Action) string {
	switch a {
	case ActionReject:
		return statusRejected
	case ActionReturn:
		return statusReturned
	default:
		return statusApproved
	}
}

func eventTypeFor(result string) string {
	switch result {
	case statusRejected:
		return "ApprovalRejected"
	case statusReturned:
		return "ApprovalReturned"
	default:
		return "ApprovalApproved"
	}
}
