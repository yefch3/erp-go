package grpcin

import (
	"context"

	mdv1 "github.com/sgao19/erp-go/gen/go/erp/masterdata/v1"
	"github.com/sgao19/erp-go/pkg/grpcx"
	"github.com/sgao19/erp-go/services/masterdata/internal/app"
)

func (h *Handler) GetCustomerCorrespondence(ctx context.Context, req *mdv1.GetCustomerCorrespondenceRequest) (*mdv1.GetCustomerCorrespondenceResponse, error) {
	op, _ := grpcx.OperatorFromContext(ctx)
	identity, err := h.svc.CorrespondenceIdentity(ctx, op.TenantID, op.EmployeeID, "customer", req.GetCustomerId())
	if err != nil {
		return nil, err
	}
	return &mdv1.GetCustomerCorrespondenceResponse{Identity: correspondenceToProto(identity)}, nil
}

func (h *Handler) GetSupplierCorrespondence(ctx context.Context, req *mdv1.GetSupplierCorrespondenceRequest) (*mdv1.GetSupplierCorrespondenceResponse, error) {
	op, _ := grpcx.OperatorFromContext(ctx)
	identity, err := h.svc.CorrespondenceIdentity(ctx, op.TenantID, op.EmployeeID, "supplier", req.GetSupplierId())
	if err != nil {
		return nil, err
	}
	return &mdv1.GetSupplierCorrespondenceResponse{Identity: correspondenceToProto(identity)}, nil
}

func correspondenceToProto(identity app.CorrespondenceIdentity) *mdv1.CorrespondenceIdentity {
	return &mdv1.CorrespondenceIdentity{
		Emails: identity.Emails, LinkedInboundIds: identity.Linked, ExcludedInboundIds: identity.Excluded,
		AssignedToViewer: identity.Assigned,
	}
}
