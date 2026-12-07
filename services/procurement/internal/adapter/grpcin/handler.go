// Package grpcin exposes procurement over gRPC and maps store rows to
// protobuf. Quantities travel as strings: they are decimals, and a float
// would round them.
package grpcin

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	commonv1 "github.com/sgao19/erp-go/gen/go/erp/common/v1"
	prv1 "github.com/sgao19/erp-go/gen/go/erp/procurement/v1"
	"github.com/sgao19/erp-go/pkg/grpcx"
	"github.com/sgao19/erp-go/services/procurement/internal/app"
	"github.com/sgao19/erp-go/services/procurement/internal/store"
)

type Handler struct {
	prv1.UnimplementedRequirementServiceServer
	svc *app.Service
}

func New(svc *app.Service) *Handler { return &Handler{svc: svc} }

// authorizeRequirement fences every handler that addresses one requirement,
// same place and same shape as the order handlers gate.
func (h *Handler) authorizeRequirement(ctx context.Context, requirementID int64) error {
	op, _ := grpcx.OperatorFromContext(ctx)
	return h.svc.AuthorizeRequirement(ctx, grpcx.TenantID(ctx), requirementID, app.Operator{ID: op.EmployeeID, Name: op.Name})
}

func (h *Handler) ListRequirements(ctx context.Context, req *prv1.ListRequirementsRequest) (*prv1.ListRequirementsResponse, error) {
	op, _ := grpcx.OperatorFromContext(ctx)
	operator := app.Operator{ID: op.EmployeeID, Name: op.Name}
	page, size := req.GetPage().GetPage(), req.GetPage().GetPageSize()
	tenantID := grpcx.TenantID(ctx)
	var rows []store.ListRequirementsRow
	var total int64
	var statuses map[string]string
	progress := map[string]app.ExecutionBatchProgress{}
	var err error
	if req.GetExecutionBatchView() {
		rows, total, statuses, err = h.svc.ListExecutionBatchRequirements(ctx, tenantID, operator,
			req.GetKeyword(), req.GetExecutionBatchKey(), req.GetExecutionQuoteStatus(), page, size, progress)
	} else {
		rows, total, err = h.svc.ListRequirements(ctx, tenantID, app.RequirementFilter{
			Status: req.GetStatus(), ContractID: req.GetContractId(), Keyword: req.GetKeyword(),
		}, page, size, operator)
	}
	if err != nil {
		return nil, err
	}
	out := make([]*prv1.Requirement, 0, len(rows))
	allFactoryQuotes, err := h.svc.CanViewAllFactoryQuotes(ctx, operator)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		item := &prv1.Requirement{
			Id: r.ID, ContractId: r.ContractID, ContractNo: r.ContractNo,
			ContractVersionId: r.ContractVersionID, VersionNo: r.VersionNo,
			ContractItemId: r.ContractItemID, CustomerName: r.CustomerName,
			ProductId: r.ProductID, SkuId: r.SkuID,
			ProductCode: r.ProductCode, ProductName: r.ProductName, Spec: r.Spec,
			UomId: r.UomID, UomCode: r.UomCode,
			RequiredQty: r.RequiredQty, OrderedQty: r.OrderedQty,
			ReservedQty: r.ReservedQty, AvailableQty: r.AvailableQty, ReceivedQty: r.ReceivedQty,
			BlockingDraftQty: r.BlockingDraftQty,
			RequiredDate:     r.RequiredDate, Source: r.Source, Status: r.Status,
			ClosedReason: r.ClosedReason, CreatedAt: ts(r.CreatedAt),
			OwnerId: r.OwnerID, OwnerName: r.OwnerName,
			QuotationId: r.QuotationID, QuotationNo: r.QuotationNo,
			CostScenarioId: r.CostScenarioID, CostScenarioNo: r.CostScenarioNo,
			SourcingCaseId: r.SourcingCaseID, SourcingLineId: r.SourcingLineID,
			SupplierQuoteLineId: r.SupplierQuoteLineID,
			SupplierId:          r.SupplierID, SupplierCode: r.SupplierCode, SupplierName: r.SupplierName,
			FactoryId: r.FactoryID, FactoryCode: r.FactoryCode, FactoryName: r.FactoryName,
			SourceCurrency: r.SourceCurrency, SourceUnitPrice: r.SourceUnitPrice,
			Moq: r.Moq, LeadTime: r.LeadTime,
			SourcePaymentTerms: r.SourcePaymentTerms, SourceIncoterm: r.SourceIncoterm,
			SourceValidUntil: r.SourceValidUntil, SourceSalesRemark: r.SourceSalesRemark, ContractItemRemark: r.ContractItemRemark, PresaleReferenceJson: r.PresaleReferenceJson,
		}
		if (r.Status == "WAITING_REQUOTE" || req.GetExecutionBatchView()) && !allFactoryQuotes {
			item.SupplierId, item.FactoryId, item.SupplierQuoteLineId = 0, 0, 0
			item.SupplierCode, item.SupplierName, item.FactoryCode, item.FactoryName = "", "", "", ""
			item.SourceCurrency, item.SourceUnitPrice, item.SourcePaymentTerms, item.SourceIncoterm = "", "", "", ""
			item.Moq, item.LeadTime, item.SourceValidUntil, item.PresaleReferenceJson = "", "", "", ""
		}
		out = append(out, item)
	}
	wireProgress := map[string]*prv1.ExecutionBatchProgress{}
	for key, p := range progress {
		wireProgress[key] = &prv1.ExecutionBatchProgress{TotalSpecs: p.TotalSpecs, WaitingQuote: p.WaitingQuote, WaitingSelection: p.WaitingSelection, Negotiating: p.Negotiating, WaitingDraft: p.WaitingDraft}
	}
	return &prv1.ListRequirementsResponse{ExecutionProgress: wireProgress,
		Requirements: out, Meta: &commonv1.PageMeta{Total: total}, ExecutionQuoteStatuses: statuses,
	}, nil
}

func executionQuoteProto(q app.ExecutionSupplierQuote) *prv1.ExecutionSupplierQuote {
	return &prv1.ExecutionSupplierQuote{FactoryContractNo: q.FactoryContractNo, SpecificationRemark: q.SpecificationRemark, Id: q.ID, RequirementId: q.RequirementID, SupplierId: q.SupplierID, SupplierCode: q.SupplierCode, SupplierName: q.SupplierName, Currency: q.Currency, UnitPrice: q.UnitPrice, ExpectedDate: q.ExpectedDate, PaymentTerms: q.PaymentTerms, ValidUntil: q.ValidUntil, Remark: q.Remark, CreatedById: q.CreatedByID, CreatedByName: q.CreatedByName, CreatedAt: q.CreatedAt, UpdatedAt: q.UpdatedAt, Selected: q.Selected, SelectedById: q.SelectedByID, SelectedByName: q.SelectedByName, SelectedAt: q.SelectedAt, QuoteCategory: q.QuoteCategory, Incoterm: q.Incoterm, CalculatedUnitPrice: q.CalculatedUnitPrice, CalculationInput: q.CalculationInput, CalculatedAt: q.CalculatedAt, CalculatedById: q.CalculatedByID, CalculatedByName: q.CalculatedByName}
}

func (h *Handler) ListExecutionSupplierQuotes(ctx context.Context, req *prv1.ListExecutionSupplierQuotesRequest) (*prv1.ListExecutionSupplierQuotesResponse, error) {
	if err := h.authorizeRequirement(ctx, req.GetRequirementId()); err != nil {
		return nil, err
	}
	op, _ := grpcx.OperatorFromContext(ctx)
	rows, err := h.svc.ListVisibleExecutionSupplierQuotes(ctx, grpcx.TenantID(ctx), req.GetRequirementId(), app.Operator{ID: op.EmployeeID, Name: op.Name})
	if err != nil {
		return nil, err
	}
	out := make([]*prv1.ExecutionSupplierQuote, 0, len(rows))
	for _, q := range rows {
		out = append(out, executionQuoteProto(q))
	}
	return &prv1.ListExecutionSupplierQuotesResponse{Quotes: out}, nil
}

func (h *Handler) SaveExecutionSupplierQuote(ctx context.Context, req *prv1.SaveExecutionSupplierQuoteRequest) (*prv1.SaveExecutionSupplierQuoteResponse, error) {
	if err := h.authorizeRequirement(ctx, req.GetRequirementId()); err != nil {
		return nil, err
	}
	op, _ := grpcx.OperatorFromContext(ctx)
	if req.GetId() > 0 {
		if err := h.svc.AuthorizeExecutionQuote(ctx, grpcx.TenantID(ctx), req.GetId(), app.Operator{ID: op.EmployeeID, Name: op.Name}); err != nil {
			return nil, err
		}
	}
	q, err := h.svc.SaveExecutionSupplierQuote(ctx, grpcx.TenantID(ctx), app.SaveExecutionSupplierQuoteInput{FactoryContractNo: req.GetFactoryContractNo(), SpecificationRemark: req.GetSpecificationRemark(), ID: req.GetId(), RequirementID: req.GetRequirementId(), SupplierID: req.GetSupplierId(), Currency: req.GetCurrency(), UnitPrice: req.GetUnitPrice(), ExpectedDate: req.GetExpectedDate(), PaymentTerms: req.GetPaymentTerms(), ValidUntil: req.GetValidUntil(), Remark: req.GetRemark(), QuoteCategory: req.GetQuoteCategory(), Incoterm: req.GetIncoterm(), CalculatedUnitPrice: req.GetCalculatedUnitPrice(), CalculationInput: req.GetCalculationInput()}, app.Operator{ID: op.EmployeeID, Name: op.Name})
	if err != nil {
		return nil, err
	}
	return &prv1.SaveExecutionSupplierQuoteResponse{Quote: executionQuoteProto(q)}, nil
}

func (h *Handler) SelectExecutionSupplierQuote(ctx context.Context, req *prv1.SelectExecutionSupplierQuoteRequest) (*prv1.SelectExecutionSupplierQuoteResponse, error) {
	if err := h.authorizeRequirement(ctx, req.GetRequirementId()); err != nil {
		return nil, err
	}
	op, _ := grpcx.OperatorFromContext(ctx)
	operator := app.Operator{ID: op.EmployeeID, Name: op.Name}
	if err := h.svc.AuthorizeExecutionQuoteSelection(ctx, grpcx.TenantID(ctx), req.GetId(), operator); err != nil {
		return nil, err
	}
	q, err := h.svc.SelectExecutionSupplierQuote(ctx, grpcx.TenantID(ctx), req.GetRequirementId(), req.GetId(), operator)
	if err != nil {
		return nil, err
	}
	return &prv1.SelectExecutionSupplierQuoteResponse{Quote: executionQuoteProto(q)}, nil
}

func (h *Handler) DeleteExecutionSupplierQuote(ctx context.Context, req *prv1.DeleteExecutionSupplierQuoteRequest) (*prv1.DeleteExecutionSupplierQuoteResponse, error) {
	if err := h.authorizeRequirement(ctx, req.GetRequirementId()); err != nil {
		return nil, err
	}
	op, _ := grpcx.OperatorFromContext(ctx)
	if err := h.svc.AuthorizeExecutionQuote(ctx, grpcx.TenantID(ctx), req.GetId(), app.Operator{ID: op.EmployeeID, Name: op.Name}); err != nil {
		return nil, err
	}
	if err := h.svc.DeleteExecutionSupplierQuote(ctx, grpcx.TenantID(ctx), req.GetRequirementId(), req.GetId()); err != nil {
		return nil, err
	}
	return &prv1.DeleteExecutionSupplierQuoteResponse{}, nil
}

func executionInquiryFileProto(f app.ExecutionInquiryFile) *prv1.ExecutionInquiryFile {
	return &prv1.ExecutionInquiryFile{Id: f.ID, RequirementId: f.RequirementID, FileName: f.FileName, ContentType: f.ContentType, SizeBytes: f.SizeBytes, UploadedById: f.UploadedByID, UploadedByName: f.UploadedByName, UploadedAt: f.UploadedAt}
}
func (h *Handler) ListExecutionInquiryFiles(ctx context.Context, req *prv1.ListExecutionInquiryFilesRequest) (*prv1.ListExecutionInquiryFilesResponse, error) {
	if err := h.authorizeRequirement(ctx, req.GetRequirementId()); err != nil {
		return nil, err
	}
	rows, err := h.svc.ListExecutionInquiryFiles(ctx, grpcx.TenantID(ctx), req.GetRequirementId())
	if err != nil {
		return nil, err
	}
	out := make([]*prv1.ExecutionInquiryFile, 0, len(rows))
	for _, row := range rows {
		out = append(out, executionInquiryFileProto(row))
	}
	return &prv1.ListExecutionInquiryFilesResponse{Files: out}, nil
}
func (h *Handler) UploadExecutionInquiryFile(ctx context.Context, req *prv1.UploadExecutionInquiryFileRequest) (*prv1.UploadExecutionInquiryFileResponse, error) {
	if err := h.authorizeRequirement(ctx, req.GetRequirementId()); err != nil {
		return nil, err
	}
	op, _ := grpcx.OperatorFromContext(ctx)
	f, err := h.svc.UploadExecutionInquiryFile(ctx, grpcx.TenantID(ctx), req.GetRequirementId(), req.GetFileName(), req.GetContentType(), req.GetFileData(), app.Operator{ID: op.EmployeeID, Name: op.Name})
	if err != nil {
		return nil, err
	}
	return &prv1.UploadExecutionInquiryFileResponse{File: executionInquiryFileProto(f)}, nil
}
func (h *Handler) DownloadExecutionInquiryFile(ctx context.Context, req *prv1.DownloadExecutionInquiryFileRequest) (*prv1.DownloadExecutionInquiryFileResponse, error) {
	if err := h.authorizeRequirement(ctx, req.GetRequirementId()); err != nil {
		return nil, err
	}
	name, content, data, err := h.svc.DownloadExecutionInquiryFile(ctx, grpcx.TenantID(ctx), req.GetRequirementId(), req.GetId())
	if err != nil {
		return nil, err
	}
	return &prv1.DownloadExecutionInquiryFileResponse{FileName: name, ContentType: content, FileData: data}, nil
}
func (h *Handler) DeleteExecutionInquiryFile(ctx context.Context, req *prv1.DeleteExecutionInquiryFileRequest) (*prv1.DeleteExecutionInquiryFileResponse, error) {
	if err := h.authorizeRequirement(ctx, req.GetRequirementId()); err != nil {
		return nil, err
	}
	if err := h.svc.DeleteExecutionInquiryFile(ctx, grpcx.TenantID(ctx), req.GetRequirementId(), req.GetId()); err != nil {
		return nil, err
	}
	return &prv1.DeleteExecutionInquiryFileResponse{}, nil
}

func (h *Handler) ExportPurchaseTemplate(ctx context.Context, req *prv1.ExportPurchaseTemplateRequest) (*prv1.ExportPurchaseTemplateResponse, error) {
	// Bulk read by id is still a read by id: every requirement in the
	// selection must be inside the caller's range.
	for _, id := range req.GetRequirementIds() {
		if err := h.authorizeRequirement(ctx, id); err != nil {
			return nil, err
		}
	}
	book, err := h.svc.ExportPurchaseTemplate(ctx, grpcx.TenantID(ctx), req.GetRequirementIds())
	if err != nil {
		return nil, err
	}
	return &prv1.ExportPurchaseTemplateResponse{FileName: book.FileName, FileData: book.Data, TemplateVersion: book.Version}, nil
}

func (h *Handler) CreateRequirement(ctx context.Context, req *prv1.CreateRequirementRequest) (*prv1.CreateRequirementResponse, error) {
	op, _ := grpcx.OperatorFromContext(ctx)
	row, err := h.svc.CreateRequirement(ctx, grpcx.TenantID(ctx), app.ManualRequirement{
		ProductID: req.GetProductId(), SkuID: req.GetSkuId(),
		ProductCode: req.GetProductCode(), ProductName: req.GetProductName(),
		Spec: req.GetSpec(), UomID: req.GetUomId(), UomCode: req.GetUomCode(),
		RequiredQty: req.GetRequiredQty(), RequiredDate: req.GetRequiredDate(),
		Remark: req.GetRemark(),
	}, app.Operator{ID: op.EmployeeID, Name: op.Name})
	if err != nil {
		return nil, err
	}
	return &prv1.CreateRequirementResponse{Requirement: requirementToProto(row)}, nil
}

func (h *Handler) GetRequirement(ctx context.Context, req *prv1.GetRequirementRequest) (*prv1.GetRequirementResponse, error) {
	if err := h.authorizeRequirement(ctx, req.GetId()); err != nil {
		return nil, err
	}
	r, err := h.svc.GetRequirement(ctx, grpcx.TenantID(ctx), req.GetId())
	if err != nil {
		return nil, err
	}
	return &prv1.GetRequirementResponse{Requirement: requirementToProto(r)}, nil
}

func (h *Handler) CancelRequirement(ctx context.Context, req *prv1.CancelRequirementRequest) (*prv1.CancelRequirementResponse, error) {
	if err := h.authorizeRequirement(ctx, req.GetId()); err != nil {
		return nil, err
	}
	op, _ := grpcx.OperatorFromContext(ctx)
	status, err := h.svc.CancelRequirement(ctx, grpcx.TenantID(ctx), req.GetId(), req.GetReason(),
		app.Operator{ID: op.EmployeeID, Name: op.Name})
	if err != nil {
		return nil, err
	}
	return &prv1.CancelRequirementResponse{Status: status}, nil
}

func requirementToProto(r store.GetRequirementRow) *prv1.Requirement {
	return &prv1.Requirement{
		Id: r.ID, ContractId: r.ContractID, ContractNo: r.ContractNo,
		ContractVersionId: r.ContractVersionID, VersionNo: r.VersionNo,
		ContractItemId: r.ContractItemID, CustomerName: r.CustomerName,
		ProductId: r.ProductID, SkuId: r.SkuID,
		ProductCode: r.ProductCode, ProductName: r.ProductName, Spec: r.Spec,
		UomId: r.UomID, UomCode: r.UomCode,
		RequiredQty: r.RequiredQty, OrderedQty: r.OrderedQty, ReceivedQty: r.ReceivedQty,
		RequiredDate: r.RequiredDate, Source: r.Source, Status: r.Status,
		ClosedReason: r.ClosedReason, CreatedAt: ts(r.CreatedAt),
		OwnerId: r.OwnerID, OwnerName: r.OwnerName,
		QuotationId: r.QuotationID, QuotationNo: r.QuotationNo,
		CostScenarioId: r.CostScenarioID, CostScenarioNo: r.CostScenarioNo,
		SourcingCaseId: r.SourcingCaseID, SourcingLineId: r.SourcingLineID,
		SupplierQuoteLineId: r.SupplierQuoteLineID,
		SupplierId:          r.SupplierID, SupplierCode: r.SupplierCode, SupplierName: r.SupplierName,
		FactoryId: r.FactoryID, FactoryCode: r.FactoryCode, FactoryName: r.FactoryName,
		SourceCurrency: r.SourceCurrency, SourceUnitPrice: r.SourceUnitPrice,
		Moq: r.Moq, LeadTime: r.LeadTime,
		SourcePaymentTerms: r.SourcePaymentTerms, SourceIncoterm: r.SourceIncoterm,
		SourceValidUntil: r.SourceValidUntil, SourceSalesRemark: r.SourceSalesRemark, ContractItemRemark: r.ContractItemRemark, PresaleReferenceJson: r.PresaleReferenceJson,
	}
}

func ts(t pgtype.Timestamptz) string {
	if !t.Valid {
		return ""
	}
	return t.Time.Format(time.RFC3339)
}

func (h *Handler) ReopenRequirement(ctx context.Context, req *prv1.ReopenRequirementRequest) (*prv1.ReopenRequirementResponse, error) {
	if err := h.authorizeRequirement(ctx, req.GetId()); err != nil {
		return nil, err
	}
	op, _ := grpcx.OperatorFromContext(ctx)
	status, err := h.svc.ReopenRequirement(ctx, grpcx.TenantID(ctx), req.GetId(),
		app.Operator{ID: op.EmployeeID, Name: op.Name})
	if err != nil {
		return nil, err
	}
	return &prv1.ReopenRequirementResponse{Status: status}, nil
}

func (h *Handler) ListRequirementOrders(ctx context.Context, req *prv1.ListRequirementOrdersRequest) (*prv1.ListRequirementOrdersResponse, error) {
	if err := h.authorizeRequirement(ctx, req.GetId()); err != nil {
		return nil, err
	}
	rows, err := h.svc.RequirementOrders(ctx, grpcx.TenantID(ctx), req.GetId())
	if err != nil {
		return nil, err
	}
	out := make([]*prv1.CoveringOrder, 0, len(rows))
	for _, r := range rows {
		out = append(out, &prv1.CoveringOrder{
			PoId: r.ID, PoNo: r.PoNo, SupplierName: r.SupplierName, Status: r.Status,
			Currency: r.Currency, ExpectedDate: r.ExpectedDate, Qty: r.Qty,
			UnitPrice: r.UnitPrice, ReceivedQty: r.ReceivedQty, CreatedAt: ts(r.CreatedAt),
		})
	}
	return &prv1.ListRequirementOrdersResponse{Orders: out}, nil
}

// ContractProcurementProgress 一次答完一页合同的采购进度（D2）。
func (h *Handler) ContractProcurementProgress(ctx context.Context, req *prv1.ContractProcurementProgressRequest) (*prv1.ContractProcurementProgressResponse, error) {
	byContract, err := h.svc.ContractProcurementProgress(ctx, grpcx.TenantID(ctx), req.GetContractIds())
	if err != nil {
		return nil, err
	}
	items := make([]*prv1.ContractProcurementProgressItem, 0, len(byContract))
	for _, p := range byContract {
		items = append(items, &prv1.ContractProcurementProgressItem{
			ContractId: p.ContractID, TotalLines: p.TotalLines,
			OrderedLines: p.OrderedLines, ReceivedLines: p.ReceivedLines,
		})
	}
	return &prv1.ContractProcurementProgressResponse{Items: items}, nil
}
