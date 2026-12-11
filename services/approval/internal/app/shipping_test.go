package app

import (
	"context"
	"testing"
	"time"

	"github.com/sgao19/erp-go/pkg/apierr"
	"github.com/sgao19/erp-go/services/approval/internal/store"
)

type shippingApprovalTestDirectory struct {
	reimbursementDirectory
	members []int64
}

func (d *shippingApprovalTestDirectory) ShippingApprovers(context.Context) ([]int64, error) {
	return d.members, nil
}

func TestShippingRoleApproval(t *testing.T) {
	ctx := context.Background()
	const admin, reviewer, employee int64 = 101, 102, 103
	dir := &shippingApprovalTestDirectory{
		reimbursementDirectory: reimbursementDirectory{
			roles: map[string][]int64{"SUPER_ADMIN": {admin}},
		},
		members: []int64{admin, reviewer},
	}
	svc, cleanup := newSeedTestService(t, dir)
	tenant := time.Now().UnixNano()
	t.Cleanup(func() { cleanup(tenant) })

	instance, tasks, err := svc.Submit(ctx, tenant, SubmitInput{
		BizType: shippingApprovalBizType, BizID: 44, SubmitterID: admin, Amount: "100",
	})
	if err != nil || instance.Status != statusRunning || len(tasks) != 1 || tasks[0].AssigneeID != 0 {
		t.Fatalf("submission should create one shared task: %+v, %+v, %v", instance, tasks, err)
	}
	for _, actor := range []int64{admin, reviewer, employee} {
		allowed := actor != employee
		task, _, override, err := svc.ActionableTask(ctx, tenant, actor, shippingApprovalBizType, 44)
		if err != nil || (task.ID == tasks[0].ID) != allowed || override {
			t.Fatalf("actor %d actionable task: %+v, %v", actor, task, err)
		}
		queue, total, err := svc.MyTasks(ctx, tenant, actor, "", "", "", 1, 20)
		if err != nil || (len(queue) == 1 && total == 1) != allowed {
			t.Fatalf("actor %d queue: %+v, %d, %v", actor, queue, total, err)
		}
	}
	if _, _, err := svc.Act(ctx, tenant, employee, tasks[0].ID, ActionApprove, ""); apierr.CodeFromError(err) != "AP_SHIPPING_APPROVAL_FORBIDDEN" {
		t.Fatalf("unprivileged employee approved: %v", err)
	}
	// A previously assigned task remains actionable by whoever has the current role permission.
	if _, err := svc.pool.Exec(ctx, "UPDATE approval_tasks SET assignee_id=$1 WHERE tenant_id=$2 AND id=$3", employee, tenant, tasks[0].ID); err != nil {
		t.Fatal(err)
	}
	for _, actor := range []int64{reviewer, employee} {
		_, total, err := svc.MyTasks(ctx, tenant, actor, shippingApprovalBizType, "", "", 1, 20)
		if err != nil || (total == 1) != (actor == reviewer) {
			t.Fatalf("legacy task visibility for actor %d: %d, %v", actor, total, err)
		}
	}
	completed, _, err := svc.Act(ctx, tenant, admin, tasks[0].ID, ActionApprove, "已确认")
	if err != nil || completed.Status != statusApproved {
		t.Fatalf("administrator could not approve own submission: %+v, %v", completed, err)
	}
	acted, err := svc.q.ListTasksByInstance(ctx, store.ListTasksByInstanceParams{TenantID: tenant, InstanceID: instance.ID})
	if err != nil || len(acted) != 1 || acted[0].AssigneeID != admin || acted[0].Comment != "已确认" {
		t.Fatalf("decision did not record the actual approver: %+v, %v", acted, err)
	}
	if _, _, err := svc.Act(ctx, tenant, reviewer, tasks[0].ID, ActionReject, "重复处理"); apierr.CodeFromError(err) != "AP_INSTANCE_FINISHED" {
		t.Fatalf("second decision should fail: %v", err)
	}

	_, nextTasks, err := svc.Submit(ctx, tenant, SubmitInput{
		BizType: shippingApprovalBizType, BizID: 46, SubmitterID: employee,
	})
	if err != nil || len(nextTasks) != 1 {
		t.Fatalf("ordinary submission should create a shared task: %+v, %v", nextTasks, err)
	}
	dir.members = []int64{admin}
	if _, _, err := svc.Act(ctx, tenant, reviewer, nextTasks[0].ID, ActionReject, "权限已撤销"); apierr.CodeFromError(err) != "AP_SHIPPING_APPROVAL_FORBIDDEN" {
		t.Fatalf("revoked reviewer was still able to act: %v", err)
	}
	dir.members = []int64{admin, reviewer}
	if _, _, err := svc.Act(ctx, tenant, reviewer, nextTasks[0].ID, ActionReject, " "); apierr.CodeFromError(err) != "AP_SHIPPING_REASON_REQUIRED" {
		t.Fatalf("blank rejection reason was accepted: %v", err)
	}
	rejected, _, err := svc.Act(ctx, tenant, reviewer, nextTasks[0].ID, ActionReject, "需补齐资料")
	if err != nil || rejected.Status != statusRejected {
		t.Fatalf("authorized employee could not reject the order: %+v, %v", rejected, err)
	}

	dir.members = nil
	_, _, err = svc.Submit(ctx, tenant, SubmitInput{BizType: shippingApprovalBizType, BizID: 45, SubmitterID: employee})
	if apierr.CodeFromError(err) != "AP_SHIPPING_APPROVER_MISSING" {
		t.Fatalf("missing reviewers should prevent submission: %v", err)
	}
	if instances, err := svc.ListInstances(ctx, tenant, shippingApprovalBizType, 45); err != nil || len(instances) != 0 {
		t.Fatalf("submission created an instance without a reviewer: %+v, %v", instances, err)
	}
}
