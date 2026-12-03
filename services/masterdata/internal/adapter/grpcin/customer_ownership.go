package grpcin

import (
	"context"
	mdv1 "github.com/sgao19/erp-go/gen/go/erp/masterdata/v1"
	"github.com/sgao19/erp-go/pkg/grpcx"
)

func (h *Handler) LookupCustomerName(ctx context.Context, r *mdv1.LookupCustomerNameRequest) (*mdv1.LookupCustomerNameResponse, error) {
	return h.svc.LookupCustomerName(ctx, grpcx.TenantID(ctx), operatorID(ctx), r.Name)
}
func (h *Handler) ApplyCustomerOwnership(ctx context.Context, r *mdv1.ApplyCustomerOwnershipRequest) (*mdv1.ApplyCustomerOwnershipResponse, error) {
	item, err := h.svc.ApplyCustomerOwnership(ctx, grpcx.TenantID(ctx), operatorID(ctx), operatorName(ctx), r.Name, r.Reason)
	if err != nil {
		return nil, err
	}
	return &mdv1.ApplyCustomerOwnershipResponse{Item: item}, nil
}
func (h *Handler) ListCustomerOwnershipRequests(ctx context.Context, r *mdv1.ListCustomerOwnershipRequestsRequest) (*mdv1.ListCustomerOwnershipRequestsResponse, error) {
	return h.svc.ListCustomerOwnership(ctx, grpcx.TenantID(ctx), operatorID(ctx), r.Review)
}
func (h *Handler) DecideCustomerOwnership(ctx context.Context, r *mdv1.DecideCustomerOwnershipRequest) (*mdv1.DecideCustomerOwnershipResponse, error) {
	item, err := h.svc.DecideCustomerOwnership(ctx, grpcx.TenantID(ctx), operatorID(ctx), operatorName(ctx), r)
	if err != nil {
		return nil, err
	}
	return &mdv1.DecideCustomerOwnershipResponse{Item: item}, nil
}
