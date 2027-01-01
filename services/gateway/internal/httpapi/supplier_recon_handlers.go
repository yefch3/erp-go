package httpapi

import (
	shippingv1 "github.com/sgao19/erp-go/gen/go/erp/shipping/v1"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	prv1 "github.com/sgao19/erp-go/gen/go/erp/procurement/v1"
)

// 供应商对账：列出采购订单，员工手填核销数字、手动确认完成。
//
// 页签用 ?view=done 而不是 ?closed_only=1：前端地址栏和 API 用同一个词，
// 中间少一层翻译就少一个对不上的地方（客户对账那边同款）。

func (s *Server) listSupplierRecon(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("page_size"))
	req := &prv1.ListSupplierReconRequest{
		Keyword:      q.Get("keyword"),
		ClosedOnly:   q.Get("view") == "done",
		OverdueOnly:  q.Get("overdue") == "1",
		UnsetOnly:    q.Get("unset") == "1",
		DueSoonOnly:  q.Get("due_soon") == "1",
		Page:         int32(page),
		PageSize:     int32(size),
		BusinessType: q.Get("business_type"),
	}
	order := queryOrder(r)
	requestedPage, requestedSize := req.Page, req.PageSize
	resp, err := sortedList(order, requestedPage, requestedSize, orderFields[*prv1.SupplierReconRow]{
		"businessType": func(x *prv1.SupplierReconRow) sortValue { return labelValue(x.BusinessType) },
		"order": func(x *prv1.SupplierReconRow) sortValue {
			if x.BusinessType == "LOGISTICS" {
				return labelValue(firstLabel(x.BusinessDocumentNo, x.PoNo))
			}
			return labelValue(x.PoNo)
		},
		"openAmount": func(x *prv1.SupplierReconRow) sortValue { return amountValue(x.OpenAmount) },
		"paid":       func(x *prv1.SupplierReconRow) sortValue { return amountValue(x.PaidAmount) },
		"orderStatus": func(x *prv1.SupplierReconRow) sortValue {
			return workflowValue(x.OrderStatus, "DRAFT PENDING_APPROVAL APPROVED SIGNED PAYMENT_REQUESTED PAID COMPLETED CLOSED CANCELLED")
		},
		"dueDate":   func(x *prv1.SupplierReconRow) sortValue { return dateValue(x.DueDate) },
		"buyer":     func(x *prv1.SupplierReconRow) sortValue { return labelValue(x.BuyerName) },
		"closedWhy": func(x *prv1.SupplierReconRow) sortValue { return labelValue(x.ClosedCategory) },
	}, func(p, n int32) (*prv1.ListSupplierReconResponse, error) {
		req.Page, req.PageSize = p, n
		return s.Orders.ListSupplierRecon(r.Context(), req)
	}, func(out *prv1.ListSupplierReconResponse) ([]*prv1.SupplierReconRow, int64) {
		return out.Items, out.Total
	},
		func(out *prv1.ListSupplierReconResponse, items []*prv1.SupplierReconRow) {
			out.Items = items

		})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) listPurchaseOrderPayments(w http.ResponseWriter, r *http.Request) {
	resp, err := s.Orders.ListPurchaseOrderPayments(r.Context(),
		&prv1.ListPurchaseOrderPaymentsRequest{PoId: idFromPath(r)})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) recordPurchaseOrderPayment(w http.ResponseWriter, r *http.Request) {
	req := &prv1.RecordPurchaseOrderPaymentRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	req.PoId = idFromPath(r)
	resp, err := s.Orders.RecordPurchaseOrderPayment(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) createManualPayable(w http.ResponseWriter, r *http.Request) {
	req := &prv1.CreateManualPayableRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	req.BusinessType = strings.ToUpper(strings.TrimSpace(req.BusinessType))
	// Snapshot metadata is always resolved server-side, never trusted from
	// the finance form. A matching number alone must not establish a link.
	req.SourceSupplierId = 0
	req.ExportContractNo = ""
	req.BusinessDocumentNo = ""
	req.PaymentTerms = ""
	if req.BusinessType == "LOGISTICS" {
		result, err := s.Shipping.GetContractShippingHandoff(r.Context(), &shippingv1.GetContractShippingHandoffRequest{Id: req.SourceBusinessId})
		if err != nil {
			s.writeGRPCError(w, err)
			return
		}
		source := result.GetHandoff()
		if !historicalLogisticsPayableSource(source) {
			s.writeError(w, http.StatusBadRequest, "HISTORICAL_LOGISTICS_REQUIRED", "请选择已进入船期管理的历史物流订单")
			return
		}
		req.OrderNo = source.ManualOrderNo
		req.SourceSupplierId = source.FinalForwarderId
		if source.FinalForwarderName != "" {
			req.SupplierName = source.FinalForwarderName
		}
		req.Currency = source.FinalCurrency
		if !source.AmountMissing {
			req.TotalAmount = source.FinalFreightAmount
		}
		req.ExportContractNo = source.ContractNo
		req.BusinessDocumentNo = source.ForwarderContractNo
		req.PaymentTerms = source.PaymentTerms
	} else if req.SourceBusinessId != 0 {
		s.writeError(w, http.StatusBadRequest, "HISTORICAL_LOGISTICS_REQUIRED", "关联物流订单时请选择物流付款")
		return
	}
	resp, err := s.Orders.CreateManualPayable(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) updateManualPayable(w http.ResponseWriter, r *http.Request) {
	req := &prv1.UpdateManualPayableRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	req.PoId = idFromPath(r)
	resp, err := s.Orders.UpdateManualPayable(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) reversePurchaseOrderPayment(w http.ResponseWriter, r *http.Request) {
	req := &prv1.ReversePurchaseOrderPaymentRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	req.AllocationId, _ = strconv.ParseInt(chi.URLParam(r, "allocationId"), 10, 64)
	// 冲完之后回哪一行。挂发票的核销行本身不指向任何采购单，地址里这一段
	// 是唯一的来源。
	req.PoId = idFromPath(r)
	resp, err := s.Orders.ReversePurchaseOrderPayment(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) closePurchaseOrderPayment(w http.ResponseWriter, r *http.Request) {
	req := &prv1.ClosePurchaseOrderPaymentRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	req.PoId = idFromPath(r)
	resp, err := s.Orders.ClosePurchaseOrderPayment(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) reopenPurchaseOrderPayment(w http.ResponseWriter, r *http.Request) {
	req := &prv1.ReopenPurchaseOrderPaymentRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	req.PoId = idFromPath(r)
	resp, err := s.Orders.ReopenPurchaseOrderPayment(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

// ── 挂在采购单上的凭证 ────────────────────────────────────
//
// 发票扫描件、水单、退款回执。供应商发票页下线之后，「留凭证」这件事搬到
// 对账页上——一张采购单可以有好几份。

func (s *Server) listReconFiles(w http.ResponseWriter, r *http.Request) {
	resp, err := s.Orders.ListReconFiles(r.Context(),
		&prv1.ListReconFilesRequest{PoId: idFromPath(r)})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) presignReconFile(w http.ResponseWriter, r *http.Request) {
	req := &prv1.PresignReconFileRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	req.PoId = idFromPath(r)
	resp, err := s.Orders.PresignReconFile(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) setPayableDueDate(w http.ResponseWriter, r *http.Request) {
	req := &prv1.SetPayableDueDateRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	req.PoId = idFromPath(r)
	resp, err := s.Orders.SetPayableDueDate(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) attachReconFile(w http.ResponseWriter, r *http.Request) {
	req := &prv1.AttachReconFileRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	req.PoId = idFromPath(r)
	resp, err := s.Orders.AttachReconFile(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) removeReconFile(w http.ResponseWriter, r *http.Request) {
	fileID, _ := strconv.ParseInt(chi.URLParam(r, "fileId"), 10, 64)
	resp, err := s.Orders.RemoveReconFile(r.Context(),
		&prv1.RemoveReconFileRequest{FileId: fileID})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func historicalLogisticsPayableSource(v *shippingv1.ContractShippingHandoff) bool {
	return v != nil && v.Id > 0 && v.ManualOrderNo != "" && v.ScheduleId > 0 && v.Status == "SCHEDULED"
}

// Finance receives only the historical order fields needed to create a payable.
// No sales contract payload, cargo, attachments or existing payments are exposed.
func (s *Server) listHistoricalLogisticsPayableOptions(w http.ResponseWriter, r *http.Request) {
	// Reuse the finance service's full-ledger scope check before projecting
	// shipping references to a finance role.
	if _, err := s.Orders.ListSupplierRecon(r.Context(), &prv1.ListSupplierReconRequest{Page: 1, PageSize: 1}); err != nil {
		s.writeGRPCError(w, err)
		return
	}
	result, err := s.Shipping.ListContractShippingHandoffs(r.Context(), &shippingv1.ListContractShippingHandoffsRequest{})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	type option struct {
		ID            int64  `json:"id,string"`
		OrderNo       string `json:"orderNo"`
		SupplierName  string `json:"supplierName"`
		Currency      string `json:"currency"`
		Amount        string `json:"amount"`
		AmountMissing bool   `json:"amountMissing"`
		ContractNo    string `json:"contractNo"`
	}
	items := []option{}
	for _, v := range result.GetHandoffs() {
		if historicalLogisticsPayableSource(v) {
			items = append(items, option{v.Id, v.ManualOrderNo, v.FinalForwarderName, v.FinalCurrency, v.FinalFreightAmount, v.AmountMissing, v.ContractNo})
		}
	}
	s.writeJSON(w, map[string]any{"items": items})
}
