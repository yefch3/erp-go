package grpcin

import (
	"context"
	"time"

	mailv1 "github.com/sgao19/erp-go/gen/go/erp/mail/v1"
	"github.com/sgao19/erp-go/pkg/grpcx"
	"github.com/sgao19/erp-go/services/mail/internal/app"
)

func (h *Handler) ReadCorrespondence(ctx context.Context, req *mailv1.ReadCorrespondenceRequest) (*mailv1.ReadCorrespondenceResponse, error) {
	op, _ := grpcx.OperatorFromContext(ctx)
	viewer := app.SupervisionViewer{EmployeeID: op.EmployeeID, Name: op.Name, ClientIP: op.IP}
	rows, total, err := h.svc.ReadCorrespondence(ctx, op.TenantID, viewer, app.CorrespondenceFilter{
		Emails: req.GetEmails(), Linked: req.GetLinkedInboundIds(), Excluded: req.GetExcludedInboundIds(),
		Employees: req.GetEmployeeIds(), All: req.GetAllEmployees(), CustomerID: req.GetCustomerId(), SupplierID: req.GetSupplierId(),
		ID: req.GetId(), Source: req.GetSource(), Page: req.GetPage(),
	})
	if err != nil {
		return nil, err
	}
	res := &mailv1.ReadCorrespondenceResponse{Total: int64(total)}
	for _, row := range rows {
		msg := &mailv1.CorrespondenceMessage{
			Id: row.ID, Source: row.Source, Outgoing: row.Outgoing, Subject: row.Subject, ContactEmail: row.Email,
			ContactName: row.ContactName, EmployeeId: row.EmployeeID, EmployeeName: row.EmployeeName,
			OccurredAt: row.At.Format(time.RFC3339), BodyText: row.Body,
		}
		for _, file := range row.Attachments {
			msg.Attachments = append(msg.Attachments, &mailv1.CorrespondenceAttachment{Id: file.ID, Name: file.FileName, Url: file.DownloadURL})
		}
		res.Messages = append(res.Messages, msg)
	}
	return res, nil
}
