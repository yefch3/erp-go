package grpcin

import (
	"context"
	"strings"

	iamv1 "github.com/sgao19/erp-go/gen/go/erp/iam/v1"
	mdv1 "github.com/sgao19/erp-go/gen/go/erp/masterdata/v1"
	"github.com/sgao19/erp-go/pkg/apierr"
	"github.com/sgao19/erp-go/pkg/grpcx"
	"github.com/sgao19/erp-go/services/masterdata/internal/app"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
)

// SupplierAccess applies tenant-scoped supplier ownership to every supplier RPC.
func (h *Handler) SupplierAccess(access iamv1.AccessServiceClient) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		if info.FullMethod == mdv1.SupplierService_CheckSupplierAvailability_FullMethodName {
			// This status-only RPC checks for a signed service identity in its handler.
			return next(ctx, req)
		}
		partyReq, isPartyReq := req.(interface {
			GetPartyType() string
			GetPartyId() int64
		})
		isSupplierRPC := strings.HasPrefix(info.FullMethod, "/erp.masterdata.v1.SupplierService/")
		if isPartyReq && strings.EqualFold(partyReq.GetPartyType(), "SUPPLIER") {
			isSupplierRPC = true
		}
		if !isSupplierRPC {
			return next(ctx, req)
		}
		op, ok := grpcx.OperatorFromContext(ctx)
		if !ok || op.TenantID <= 0 || op.EmployeeID <= 0 || access == nil {
			return nil, apierr.Permission("MD_SUPPLIER_ACCESS_DENIED", "供应商访问需要登录用户")
		}
		var permission string
		switch r := req.(type) {
		case *mdv1.DecideSupplierOwnershipRequest:
			permission = "masterdata:supplier:approve_shared_owner"
		case *mdv1.ListSupplierOwnershipRequestsRequest:
			permission = "masterdata:supplier:read"
			if r.Review {
				permission = "masterdata:supplier:approve_shared_owner"
			}
		case *mdv1.ApplySupplierOwnershipRequest, *mdv1.LookupSupplierNameRequest, *mdv1.GetSupplierCorrespondenceRequest:
			permission = "masterdata:supplier:read"
		}
		if permission != "" {
			check, err := access.CheckPermission(ctx, &iamv1.CheckPermissionRequest{EmployeeId: op.EmployeeID, PermissionCode: permission})
			if err != nil {
				return nil, err
			}
			if !check.GetAllowed() {
				return nil, apierr.Permission("MD_SUPPLIER_SHARED_PERMISSION", "无权执行该操作")
			}
		}
		module := "supplier"
		// The company-wide scope applies only to these reads. Mutations must
		// continue to use the original owner and administrator checks.
		switch info.FullMethod {
		case mdv1.SupplierService_LookupSupplierName_FullMethodName,
			mdv1.SupplierService_ApplySupplierOwnership_FullMethodName,
			mdv1.SupplierService_GetSupplier_FullMethodName,
			mdv1.SupplierService_GetSupplierCorrespondence_FullMethodName,
			mdv1.SupplierService_ListSuppliers_FullMethodName,
			mdv1.SupplierService_ListSupplierCountries_FullMethodName,
			mdv1.SupplierService_ListSupplierContacts_FullMethodName,
			mdv1.SupplierService_ListSupplierOwners_FullMethodName,
			mdv1.SupplierService_ListSupplierChanges_FullMethodName,
			mdv1.SupplierService_CheckSupplierDuplicates_FullMethodName,
			mdv1.SupplierService_GetSupplierDeactivationImpact_FullMethodName,
			mdv1.SupplierService_ListSupplierDocuments_FullMethodName,
			mdv1.SupplierService_GetSupplierDocumentFile_FullMethodName,
			mdv1.CreditRatingService_ListCreditRatings_FullMethodName:
			module = "supplier_read"
		}
		visibility, err := access.VisibleEmployees(ctx, &iamv1.VisibleEmployeesRequest{EmployeeId: op.EmployeeID, Module: module})
		if err != nil {
			return nil, err
		}
		employeeID := op.EmployeeID
		if visibility.GetAll() {
			employeeID = 0
		}
		ctx = app.WithSupplierAccess(ctx, employeeID)
		if _, deleting := req.(*mdv1.DeactivateSupplierRequest); deleting && employeeID != 0 {
			return nil, apierr.Permission("MD_SUPPLIER_DELETE_DENIED", "只有最高权限用户可以删除供应商")
		}
		switch req.(type) {
		case *mdv1.CreateSupplierOwnerRequest, *mdv1.UpdateSupplierOwnerRequest, *mdv1.DeactivateSupplierOwnerRequest, *mdv1.BatchUpdateSupplierOwnersRequest:
			if employeeID != 0 {
				return nil, apierr.Permission("MD_SUPPLIER_OWNER_MANAGE_DENIED", "只有最高权限用户可以管理供应商负责人")
			}
		}

		var supplierID int64
		if isPartyReq {
			supplierID = partyReq.GetPartyId()
		} else if r, ok := req.(interface{ GetSupplierId() int64 }); ok {
			supplierID = r.GetSupplierId()
		} else if r, ok := req.(interface{ GetId() int64 }); ok {
			supplierID = r.GetId()
		}
		if supplierID > 0 {
			if err := h.svc.AuthorizeSupplier(ctx, op.TenantID, supplierID); err != nil {
				return nil, err
			}
		}
		result, err := next(ctx, req)
		detail, isDetail := result.(*mdv1.GetSupplierResponse)
		if err != nil || !isDetail {
			return result, err
		}
		canMaintain := true
		if visibility.GetAll() {
			ownerScope, err := access.VisibleEmployees(ctx, &iamv1.VisibleEmployeesRequest{EmployeeId: op.EmployeeID, Module: "supplier"})
			if err != nil {
				return nil, err
			}
			if !ownerScope.GetAll() {
				canMaintain, err = h.svc.CanAccessSupplier(ctx, op.TenantID, supplierID, op.EmployeeID)
				if err != nil {
					return nil, err
				}
			}
		}
		detail.CanMaintain = proto.Bool(canMaintain)
		return detail, nil
	}
}

func (h *Handler) CheckSupplierAvailability(ctx context.Context, req *mdv1.CheckSupplierAvailabilityRequest) (*mdv1.CheckSupplierAvailabilityResponse, error) {
	op, ok := grpcx.OperatorFromContext(ctx)
	if !ok || op.TenantID <= 0 || op.EmployeeID != 0 {
		return nil, apierr.Permission("MD_SUPPLIER_AVAILABILITY_INTERNAL", "供应商状态检查仅供业务服务调用")
	}
	active, err := h.svc.IsSupplierActive(ctx, op.TenantID, req.GetSupplierId())
	if err != nil {
		return nil, err
	}
	return &mdv1.CheckSupplierAvailabilityResponse{Active: active}, nil
}
