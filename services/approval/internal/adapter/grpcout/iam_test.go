package grpcout

import (
	"context"
	"testing"

	iamv1 "github.com/sgao19/erp-go/gen/go/erp/iam/v1"
	"google.golang.org/grpc"
)

type reimbursementAccess struct {
	iamv1.AccessServiceClient
	permission string
}

func (a *reimbursementAccess) ListPermissionHolders(_ context.Context, req *iamv1.ListPermissionHoldersRequest, _ ...grpc.CallOption) (*iamv1.ListPermissionHoldersResponse, error) {
	a.permission = req.GetPermissionCode()
	return &iamv1.ListPermissionHoldersResponse{Holders: []*iamv1.PermissionHolder{{EmployeeId: 41}}}, nil
}

func TestReimbursementUsesPermissionHolders(t *testing.T) {
	access := &reimbursementAccess{}
	client := &IAM{client: access}
	ids, err := client.ReimbursementApprovers(context.Background())
	if err != nil || access.permission != "finance:reimbursement:approve" || len(ids) != 1 || ids[0] != 41 {
		t.Fatalf("permission=%q ids=%v err=%v", access.permission, ids, err)
	}
}
