package httpapi

import (
	"encoding/json"
	apv1 "github.com/sgao19/erp-go/gen/go/erp/approval/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"net/http"
	"strconv"

	exv1 "github.com/sgao19/erp-go/gen/go/erp/export/v1"
	shippingv1 "github.com/sgao19/erp-go/gen/go/erp/shipping/v1"
)

func (s *Server) listContracts(w http.ResponseWriter, r *http.Request) {
	ownerID, _ := strconv.ParseInt(r.URL.Query().Get("sales_employee_id"), 10, 64)
	customerID, _ := strconv.ParseInt(r.URL.Query().Get("customer_id"), 10, 64)
	req := &exv1.ListContractsRequest{
		Page:            pageFromQuery(r),
		Keyword:         r.URL.Query().Get("keyword"),
		SalesEmployeeId: ownerID, CustomerId: customerID,
		Status: r.URL.Query().Get("status"),
	}
	order := queryOrder(r)
	customerLabel := s.customerSortLabel(r, order.field == "customer", "masterdata:customer:read", 50)
	requestedPage, requestedSize := req.Page.Page, req.Page.PageSize
	resp, err := sortedList(order, requestedPage, requestedSize, orderFields[*exv1.Contract]{
		"contractNo": func(x *exv1.Contract) sortValue { return labelValue(x.ContractNo) },
		"externalNo": func(x *exv1.Contract) sortValue { return labelValue(x.ExternalContractNo) },
		"customer": func(x *exv1.Contract) sortValue {
			return labelValue(customerLabel(strconv.FormatInt(x.CustomerId, 10), x.CustomerName))
		},
		"amount": func(x *exv1.Contract) sortValue { return amountValue(x.TotalAmount) },
		"owner":  func(x *exv1.Contract) sortValue { return labelValue(x.SalesEmployee) },
		"status": func(x *exv1.Contract) sortValue {
			return workflowValue(x.Status, "DRAFT PENDING_APPROVAL APPROVED SIGNED EXECUTING COMPLETED CLOSED REJECTED CANCELLED")
		},
		"updatedAt": func(x *exv1.Contract) sortValue { return dateValue(x.UpdatedAt) },
	}, func(p, n int32) (*exv1.ListContractsResponse, error) {
		req.Page.Page, req.Page.PageSize = p, n
		return s.Contracts.ListContracts(r.Context(), req)
	}, func(out *exv1.ListContractsResponse) ([]*exv1.Contract, int64) {
		return out.Contracts, out.GetMeta().GetTotal()
	},
		func(out *exv1.ListContractsResponse, items []*exv1.Contract) {
			out.Contracts = items
			if out.Meta != nil {
				out.Meta.Page = max(requestedPage, 1)
				out.Meta.PageSize = requestedSize
				if requestedSize < 1 {
					out.Meta.PageSize = 100
				}
			}
		})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) getContract(w http.ResponseWriter, r *http.Request) {
	versionID, _ := strconv.ParseInt(r.URL.Query().Get("version_id"), 10, 64)
	resp, err := s.Contracts.GetContract(r.Context(), &exv1.GetContractRequest{
		Id: idFromPath(r), VersionId: versionID,
	})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	// Contract visibility has already been checked by Export. Enrich only
	// quantities with actual transport facts, never freight or finance details.
	resp.ShipmentProgressAvailable = false
	if s.Shipping != nil {
		facts, readErr := s.Shipping.GetContractDispatchProgress(r.Context(), &shippingv1.GetContractDispatchProgressRequest{ContractId: resp.GetContract().GetId()})
		if readErr == nil {
			resp.ShipmentProgressAvailable = mergeContractDispatchProgress(resp, facts.GetLines())
		}
	}
	s.writeProto(w, resp)
}

func (s *Server) createContract(w http.ResponseWriter, r *http.Request) {
	req := &exv1.CreateContractFromQuotationRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	quotation, err := s.Quotations.GetQuotation(r.Context(), &exv1.GetQuotationRequest{Id: req.GetQuotationId()})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	if _, err := s.resolveActiveCustomer(r.Context(), quotation.GetQuotation().GetCustomerId()); err != nil {
		s.writeGRPCError(w, err)
		return
	}
	resp, err := s.Contracts.CreateContractFromQuotation(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

// createDirectContract writes up a contract with no quotation behind it. A
// separate route rather than a branch inside createContract: the two carry
// different bodies, and one endpoint that silently means two things is the
// kind of thing that gets called wrongly at three in the morning.
func (s *Server) createDirectContract(w http.ResponseWriter, r *http.Request) {
	req := &exv1.CreateContractRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	if _, err := s.resolveActiveCustomer(r.Context(), req.GetCustomerId()); err != nil {
		s.writeGRPCError(w, err)
		return
	}
	resp, err := s.Contracts.CreateContract(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) importExistingContract(w http.ResponseWriter, r *http.Request) {
	req := &exv1.ImportExistingContractRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	if _, err := s.resolveActiveCustomer(r.Context(), req.GetCustomerId()); err != nil {
		s.writeGRPCError(w, err)
		return
	}
	resp, err := s.Contracts.ImportExistingContract(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) updateContract(w http.ResponseWriter, r *http.Request) {
	req := &exv1.UpdateContractRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	req.Id = idFromPath(r)
	resp, err := s.Contracts.UpdateContract(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) submitContract(w http.ResponseWriter, r *http.Request) {
	resp, err := s.Contracts.SubmitContract(r.Context(), &exv1.SubmitContractRequest{Id: idFromPath(r)})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) changeContract(w http.ResponseWriter, r *http.Request) {
	req := &exv1.ChangeContractRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	req.Id = idFromPath(r)
	resp, err := s.Contracts.ChangeContract(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) signContract(w http.ResponseWriter, r *http.Request) {
	req := &exv1.SignContractRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	req.Id = idFromPath(r)
	resp, err := s.Contracts.SignContract(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) cancelContract(w http.ResponseWriter, r *http.Request) {
	resp, err := s.Contracts.CancelContract(r.Context(), &exv1.CancelContractRequest{Id: idFromPath(r)})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) listContractFiles(w http.ResponseWriter, r *http.Request) {
	resp, err := s.Contracts.ListContractFiles(r.Context(),
		&exv1.ListContractFilesRequest{ContractId: idFromPath(r)})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) presignContractFile(w http.ResponseWriter, r *http.Request) {
	req := &exv1.PresignContractFileRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	req.ContractId = idFromPath(r)
	resp, err := s.Contracts.PresignContractFile(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) registerContractFile(w http.ResponseWriter, r *http.Request) {
	req := &exv1.RegisterContractFileRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	req.ContractId = idFromPath(r)
	resp, err := s.Contracts.RegisterContractFile(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) removeContractFile(w http.ResponseWriter, r *http.Request) {
	resp, err := s.Contracts.RemoveContractFile(r.Context(),
		&exv1.RemoveContractFileRequest{Id: idFromPath(r)})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

// ---------------------------------------------------------------- ownership

func (s *Server) transferOwnership(w http.ResponseWriter, r *http.Request) {
	req := &exv1.TransferOwnershipRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	resp, err := s.Contracts.TransferOwnership(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) listOwnershipTransfers(w http.ResponseWriter, r *http.Request) {
	bizID, _ := strconv.ParseInt(r.URL.Query().Get("biz_id"), 10, 64)
	resp, err := s.Contracts.ListOwnershipTransfers(r.Context(), &exv1.ListOwnershipTransfersRequest{
		BizType: r.URL.Query().Get("biz_type"), BizId: bizID,
	})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, resp)
}

func (s *Server) completeContract(w http.ResponseWriter, r *http.Request) {
	response, err := s.Contracts.CompleteContract(r.Context(), &exv1.CompleteContractRequest{Id: idFromPath(r)})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, response)
}

func (s *Server) presignExistingContractFile(w http.ResponseWriter, r *http.Request) {
	req := &exv1.PresignExistingContractFileRequest{}
	if !s.decodeBody(w, r, req) {
		return
	}
	response, err := s.Contracts.PresignExistingContractFile(r.Context(), req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	s.writeProto(w, response)
}

// Contract confirmation history is authorized through the contract's own scope,
// so a sales user can see a return reason without global approval-history access.
func (s *Server) contractApprovals(w http.ResponseWriter, r *http.Request) {
	id := idFromPath(r)
	if _, err := s.Contracts.GetContract(r.Context(), &exv1.GetContractRequest{Id: id}); err != nil {
		s.writeGRPCError(w, err)
		return
	}
	listed, err := s.Approval.ListInstances(r.Context(), &apv1.ListInstancesRequest{BizType: "CONTRACT", BizId: id})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	rounds := make([]json.RawMessage, 0, len(listed.GetInstances()))
	for _, instance := range listed.GetInstances() {
		round, err := s.Approval.GetInstance(r.Context(), &apv1.GetInstanceRequest{Id: instance.GetId()})
		if err != nil {
			s.writeGRPCError(w, err)
			return
		}
		data, err := protojson.Marshal(round)
		if err != nil {
			s.writeError(w, 500, "CONTRACT_HISTORY", "合同确认记录读取失败")
			return
		}
		rounds = append(rounds, json.RawMessage(data))
	}
	w.Header().Set("Content-Type", "application/json")
	data, _ := json.Marshal(map[string]any{"rounds": rounds})
	_ = json.NewEncoder(w).Encode(envelope{Success: true, Data: data})
}
