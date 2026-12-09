package httpapi

import (
	"context"
	"net/http"
	"strconv"

	iamv1 "github.com/sgao19/erp-go/gen/go/erp/iam/v1"
	mailv1 "github.com/sgao19/erp-go/gen/go/erp/mail/v1"
	mdv1 "github.com/sgao19/erp-go/gen/go/erp/masterdata/v1"
	"github.com/sgao19/erp-go/pkg/grpcx"
	"golang.org/x/sync/errgroup"
)

const counterpartyMailScope = "counterparty_mail"

func (s *Server) customerCorrespondence(w http.ResponseWriter, r *http.Request) {
	s.counterpartyCorrespondence(w, r, true)
}

func (s *Server) supplierCorrespondence(w http.ResponseWriter, r *http.Request) {
	s.counterpartyCorrespondence(w, r, false)
}

func (s *Server) counterpartyCorrespondence(w http.ResponseWriter, r *http.Request, customer bool) {
	ctx := r.Context()
	op, _ := grpcx.OperatorFromContext(ctx)
	partyID := idFromPath(r)
	query := r.URL.Query()
	source := query.Get("source")
	messageID, validMessage := correspondenceQueryID(query.Get("mail_id"))
	fileID, validFile := correspondenceQueryID(query.Get("attachment_id"))
	validSource := (source == "" && messageID == 0) || (messageID > 0 && (source == "mailbox" || source == "delivery"))
	if partyID <= 0 || !validMessage || !validFile || !validSource || (fileID > 0 && messageID == 0) {
		s.writeError(w, http.StatusBadRequest, "MAIL_CORRESPONDENCE_QUERY", "档案或邮件参数无效")
		return
	}
	req := &mailv1.ReadCorrespondenceRequest{Source: source, Id: messageID, Page: pageFromQuery(r).GetPage()}
	var identity *mdv1.CorrespondenceIdentity
	if customer {
		res, err := s.Customers.GetCustomerCorrespondence(ctx, &mdv1.GetCustomerCorrespondenceRequest{CustomerId: partyID})
		if err != nil {
			s.writeGRPCError(w, err)
			return
		}
		req.CustomerId, identity = partyID, res.GetIdentity()
	} else {
		res, err := s.Suppliers.GetSupplierCorrespondence(ctx, &mdv1.GetSupplierCorrespondenceRequest{SupplierId: partyID})
		if err != nil {
			s.writeGRPCError(w, err)
			return
		}
		req.SupplierId, identity = partyID, res.GetIdentity()
	}
	req.Emails = identity.GetEmails()
	req.LinkedInboundIds = identity.GetLinkedInboundIds()
	req.ExcludedInboundIds = identity.GetExcludedInboundIds()
	scope, err := s.Access.VisibleEmployees(ctx, &iamv1.VisibleEmployeesRequest{EmployeeId: op.EmployeeID, Module: counterpartyMailScope})
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	var scopeType string
	req.AllEmployees, req.EmployeeIds, scopeType = correspondenceVisibility(op.EmployeeID, identity.GetAssignedToViewer(), scope)
	res, err := s.Emails.ReadCorrespondence(ctx, req)
	if err != nil {
		s.writeGRPCError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	if fileID > 0 {
		for _, msg := range res.GetMessages() {
			for _, attachment := range msg.GetAttachments() {
				if attachment.GetId() == fileID && attachment.GetUrl() != "" {
					s.writeProto(w, attachment)
					return
				}
			}
		}
		s.writeError(w, http.StatusNotFound, "MAIL_CORRESPONDENCE_ATTACHMENT", "附件不存在或暂时无法下载")
		return
	}
	res.ScopeType = scopeType
	for _, msg := range res.Messages {
		for _, attachment := range msg.Attachments {
			attachment.Url = ""
		}
	}
	if messageID == 0 {
		s.setCorrespondenceEmployeeNames(ctx, op, res.Messages)
	}
	s.writeProto(w, res)
}

func correspondenceVisibility(employee int64, assigned bool, scope *iamv1.VisibleEmployeesResponse) (bool, []int64, string) {
	if scope.GetAll() {
		return true, nil, "ALL"
	}
	if !assigned || len(scope.GetEmployeeIds()) <= 1 {
		return false, []int64{employee}, "SELF"
	}
	return false, scope.GetEmployeeIds(), scope.GetScopeType()
}

func correspondenceQueryID(value string) (int64, bool) {
	if value == "" {
		return 0, true
	}
	id, err := strconv.ParseInt(value, 10, 64)
	return id, err == nil && id > 0
}

func (s *Server) setCorrespondenceEmployeeNames(ctx context.Context, op grpcx.Operator, messages []*mailv1.CorrespondenceMessage) {
	prior := map[int64][]*mailv1.CorrespondenceMessage{}
	for _, m := range messages {
		if m.EmployeeId == op.EmployeeID {
			m.EmployeeName = op.Name
		} else if m.EmployeeName == "" && m.EmployeeId > 0 {
			prior[m.EmployeeId] = append(prior[m.EmployeeId], m)
		}
	}
	if s.Directory == nil {
		return
	}
	var group errgroup.Group
	group.SetLimit(8)
	for id, rows := range prior {
		group.Go(func() error {
			res, err := s.Directory.GetEmployee(ctx, &iamv1.GetEmployeeRequest{Id: id})
			if err == nil {
				for _, m := range rows {
					m.EmployeeName = res.GetEmployee().GetName()
				}
			}
			return nil
		})
	}
	_ = group.Wait()
}
