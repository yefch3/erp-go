package app

import (
	"context"

	"github.com/sgao19/erp-go/pkg/apierr"
)

const shippingApprovalBizType = "SHIPPING_REQUOTE"

type shippingApprovalDirectory interface {
	ShippingApprovers(context.Context) ([]int64, error)
}

func (s *Service) shippingApprovers(ctx context.Context) ([]int64, error) {
	if dir, ok := s.dir.(shippingApprovalDirectory); ok {
		return dir.ShippingApprovers(ctx)
	}
	return nil, nil
}

func (s *Service) shippingReviewersForSubmission(ctx context.Context) ([]int64, error) {
	members, err := s.shippingApprovers(ctx)
	if err != nil {
		return nil, err
	}
	if len(members) == 0 {
		return nil, apierr.Invalid("AP_SHIPPING_APPROVER_MISSING", "没有可用的物流审批人，请检查角色权限中的「审批物流实单」")
	}
	return members, nil
}
