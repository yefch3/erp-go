// Package grpcin exposes correspondence over gRPC.
package grpcin

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	commonv1 "github.com/sgao19/erp-go/gen/go/erp/common/v1"
	mailv1 "github.com/sgao19/erp-go/gen/go/erp/mail/v1"
	"github.com/sgao19/erp-go/pkg/apierr"
	"github.com/sgao19/erp-go/pkg/grpcx"
	"github.com/sgao19/erp-go/services/mail/internal/app"
	"github.com/sgao19/erp-go/services/mail/internal/store"
)

type Handler struct {
	mailv1.UnimplementedEmailServiceServer
	svc *app.Service
}

func New(svc *app.Service) *Handler { return &Handler{svc: svc} }

func operator(ctx context.Context) app.Operator {
	op, _ := grpcx.OperatorFromContext(ctx)
	return app.Operator{ID: op.EmployeeID, Name: op.Name}
}

func ts(t pgtype.Timestamptz) string {
	if !t.Valid {
		return ""
	}
	return t.Time.Format(time.RFC3339)
}

func page(p *commonv1.PageRequest) (int32, int32) {
	if p == nil {
		return 1, 20
	}
	return p.GetPage(), p.GetPageSize()
}

func meta(total int64, p *commonv1.PageRequest) *commonv1.PageMeta {
	pg, size := page(p)
	if pg < 1 {
		pg = 1
	}
	if size < 1 {
		size = 20
	}
	return &commonv1.PageMeta{Total: total, Page: pg, PageSize: size}
}

// ---------------------------------------------------------------- campaigns

func (h *Handler) ListCampaigns(ctx context.Context, req *mailv1.ListCampaignsRequest) (*mailv1.ListCampaignsResponse, error) {
	pg, size := page(req.GetPage())
	rows, total, err := h.svc.ListCampaigns(ctx, grpcx.TenantID(ctx), app.CampaignQuery{
		Keyword: req.GetKeyword(), SenderID: req.GetSenderId(), Page: pg, Size: size,
	}, operator(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.Campaign, 0, len(rows))
	for _, r := range rows {
		out = append(out, &mailv1.Campaign{
			Id: r.ID, CampaignNo: r.CampaignNo, Subject: r.SubjectTpl, Kind: r.Kind,
			SenderId: r.SenderID, SenderName: r.SenderName, Status: r.Status,
			CreatedAt: ts(r.CreatedAt), FinishedAt: ts(r.FinishedAt),
			ToNames:    r.ToNames,
			TotalCount: r.TotalCount, SentCount: r.SentCount,
			DeliveredCount: r.DeliveredCount, FailedCount: r.FailedCount,
			PendingCount: r.PendingCount,
		})
	}
	return &mailv1.ListCampaignsResponse{Campaigns: out, Meta: meta(total, req.GetPage())}, nil
}

func (h *Handler) GetCampaign(ctx context.Context, req *mailv1.GetCampaignRequest) (*mailv1.GetCampaignResponse, error) {
	c, err := h.svc.GetCampaign(ctx, grpcx.TenantID(ctx), req.GetId(), operator(ctx))
	if err != nil {
		return nil, err
	}
	files, err := h.svc.SignedAttachments(ctx, grpcx.TenantID(ctx), c.ID)
	if err != nil {
		return nil, err
	}
	return &mailv1.GetCampaignResponse{Campaign: &mailv1.CampaignDetail{
		Id: c.ID, CampaignNo: c.CampaignNo, SubjectTpl: c.SubjectTpl, BodyTpl: c.BodyTpl,
		BodyTextTpl: c.BodyTextTpl, BodyFormat: c.BodyFormat,
		Attachments: signedAttachmentsToProto(files),
		SignatureId: c.SignatureID, Kind: c.Kind, SenderId: c.SenderID,
		SenderName: c.SenderName, SenderEmail: c.SenderEmail, Status: c.Status,
		CreatedAt: ts(c.CreatedAt), FinishedAt: ts(c.FinishedAt),
	}}, nil
}

func signedAttachmentsToProto(in []app.Attachment) []*mailv1.EmailAttachment {
	out := make([]*mailv1.EmailAttachment, 0, len(in))
	for _, a := range in {
		out = append(out, &mailv1.EmailAttachment{
			Id: a.ID, FileName: a.FileName, FileSize: a.FileSize,
			ContentType: a.ContentType, DownloadUrl: a.DownloadURL,
			PreviewUrl: a.PreviewURL,
		})
	}
	return out
}

func (h *Handler) PreviewCampaign(ctx context.Context, req *mailv1.PreviewCampaignRequest) (*mailv1.PreviewCampaignResponse, error) {
	p, err := h.svc.Preview(ctx, grpcx.TenantID(ctx), app.CampaignInput{
		Subject: req.GetSubject(), Body: req.GetBody(),
		Format: req.GetBodyFormat(), SignatureID: req.GetSignatureId(),
	}, recipientFromProto(req.GetRecipient()), operator(ctx))
	if err != nil {
		return nil, err
	}
	return &mailv1.PreviewCampaignResponse{
		Subject: p.Subject, Body: p.Body, BodyText: p.BodyText,
		BodyFormat: p.Format, MissingVariables: p.Missing,
	}, nil
}

func (h *Handler) CreateCampaign(ctx context.Context, req *mailv1.CreateCampaignRequest) (*mailv1.CreateCampaignResponse, error) {
	recipients := make([]app.Recipient, 0, len(req.GetRecipients()))
	for _, r := range req.GetRecipients() {
		recipients = append(recipients, recipientFromProto(r))
	}
	cc := make([]app.Recipient, 0, len(req.GetCc()))
	for _, r := range req.GetCc() {
		cc = append(cc, recipientFromProto(r))
	}
	at, err := scheduleAt(req.GetScheduledAt())
	if err != nil {
		return nil, err
	}
	res, err := h.svc.CreateCampaign(ctx, grpcx.TenantID(ctx), app.CampaignInput{
		Subject: req.GetSubject(), Body: req.GetBody(),
		SignatureID: req.GetSignatureId(), Kind: req.GetKind(),
		Format: req.GetBodyFormat(), Recipients: recipients,
		SendMode: req.GetSendMode(), CC: cc, BCC: recipientsFromProto(req.GetBcc()),
		AccountID:           req.GetAccountId(),
		ReplyToInboundID:    req.GetReplyToInboundId(),
		ForwardInboundID:    req.GetForwardInboundId(),
		ForwardAsAttachment: req.GetForwardAsAttachment(),
		DisableTracking:     req.GetDisableTracking(),
		Attachments:         pendingFromProto(req.GetAttachments()),
		ScheduledAt:         at,
	}, operator(ctx))
	if err != nil {
		return nil, err
	}
	return &mailv1.CreateCampaignResponse{
		CampaignId: res.CampaignID, CampaignNo: res.CampaignNo,
		Queued:      int32(res.Queued),
		Suppressed:  skippedToProto(res.Suppressed),
		NeedsReview: skippedToProto(res.NeedsReview),
	}, nil
}

func (h *Handler) SendProcurementRfq(ctx context.Context, req *mailv1.SendProcurementRfqRequest) (*mailv1.SendProcurementRfqResponse, error) {
	res, err := h.svc.SendProcurementRFQ(ctx, grpcx.TenantID(ctx), req.GetSenderEmployeeId(), req.GetRecipientName(),
		req.GetRecipientEmail(), req.GetSubject(), req.GetBody(), req.GetFileName(), req.GetFileData())
	if err != nil {
		return nil, err
	}
	return &mailv1.SendProcurementRfqResponse{CampaignId: res.CampaignID, CampaignNo: res.CampaignNo, Queued: int32(res.Queued)}, nil
}

func (h *Handler) SendProcurementOrder(ctx context.Context, req *mailv1.SendProcurementOrderRequest) (*mailv1.SendProcurementOrderResponse, error) {
	files := make([]app.ProcurementOrderAttachment, 0, len(req.GetAttachments()))
	for _, file := range req.GetAttachments() {
		files = append(files, app.ProcurementOrderAttachment{FileName: file.GetFileName(), ContentType: file.GetContentType(), Data: file.GetFileData()})
	}
	res, err := h.svc.SendProcurementOrder(ctx, grpcx.TenantID(ctx), req.GetSenderEmployeeId(), req.GetRecipientName(), req.GetRecipientEmail(), req.GetSubject(), req.GetBody(), files)
	if err != nil {
		return nil, err
	}
	return &mailv1.SendProcurementOrderResponse{CampaignId: res.CampaignID, CampaignNo: res.CampaignNo, Queued: int32(res.Queued)}, nil
}

func pendingFromProto(in []*mailv1.PendingAttachment) []app.PendingAttachment {
	out := make([]app.PendingAttachment, 0, len(in))
	for _, f := range in {
		out = append(out, app.PendingAttachment{
			FileName: f.GetFileName(), FileKey: f.GetFileKey(),
		})
	}
	return out
}

func recipientFromProto(r *mailv1.Recipient) app.Recipient {
	if r == nil {
		return app.Recipient{}
	}
	return app.Recipient{
		ContactID: r.GetContactId(), Name: r.GetName(), Email: r.GetEmail(),
		CustomerID: r.GetCustomerId(), CustomerName: r.GetCustomerName(),
		Extra: r.GetExtra(),
	}
}

func skippedToProto(in []app.SkippedRecipient) []*mailv1.SkippedRecipient {
	out := make([]*mailv1.SkippedRecipient, 0, len(in))
	for _, s := range in {
		out = append(out, &mailv1.SkippedRecipient{Email: s.Email, Name: s.Name, Reason: s.Reason})
	}
	return out
}

// ---------------------------------------------------------------- messages

func (h *Handler) ListMessages(ctx context.Context, req *mailv1.ListMessagesRequest) (*mailv1.ListMessagesResponse, error) {
	_, size := page(req.GetPage())
	rows, total, next, err := h.svc.ListMessages(ctx, grpcx.TenantID(ctx), app.MessageQuery{
		CampaignID: req.GetCampaignId(), SenderID: req.GetSenderId(),
		Status:        req.GetStatus(),
		AttentionOnly: req.GetAttentionOnly(), Keyword: req.GetKeyword(),
		Cursor: req.GetCursor(), Size: size,
		AccountID: req.GetAccountId(),
	}, operator(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.EmailMessage, 0, len(rows))
	for _, r := range rows {
		out = append(out, &mailv1.EmailMessage{
			Id: r.ID, CampaignId: r.CampaignID, Kind: r.Kind,
			SenderId: r.SenderID, SenderName: r.SenderName,
			ToEmail: r.ToEmail, ToName: r.ToName, CustomerName: r.CustomerName,
			Subject: r.Subject, Status: r.Status, AttemptCount: r.AttemptCount,
			LastError: r.LastError, AttentionReason: r.AttentionReason,
			QueuedAt: ts(r.QueuedAt), SentAt: ts(r.SentAt),
			DeliveredAt: ts(r.DeliveredAt), OpenedAt: ts(r.OpenedAt),
		})
	}
	return &mailv1.ListMessagesResponse{
		Messages: out, Meta: meta(total, req.GetPage()), NextCursor: next,
	}, nil
}

func (h *Handler) GetMessage(ctx context.Context, req *mailv1.GetMessageRequest) (*mailv1.GetMessageResponse, error) {
	v, err := h.svc.GetMessage(ctx, grpcx.TenantID(ctx), req.GetId(), operator(ctx))
	if err != nil {
		return nil, err
	}
	m := v.Message
	// The files are the campaign's, so a message that was not part of one
	// simply has none.
	var files []app.Attachment
	if m.CampaignID != 0 {
		if files, err = h.svc.SignedAttachments(ctx, grpcx.TenantID(ctx), m.CampaignID); err != nil {
			return nil, err
		}
	}
	return &mailv1.GetMessageResponse{Message: &mailv1.MessageDetail{
		Id: m.ID, CampaignId: m.CampaignID, MessageKey: m.MessageKey, Kind: m.Kind,
		SenderId: m.SenderID, SenderName: m.SenderName, SenderEmail: m.SenderEmail,
		ToEmail: m.ToEmail, ToName: m.ToName, CustomerName: m.CustomerName,
		ContactId: m.ContactID, Subject: m.Subject, Body: m.Body,
		BodyText: m.BodyText, BodyFormat: m.BodyFormat,
		Attachments: signedAttachmentsToProto(files),
		Status:      m.Status, AttemptCount: m.AttemptCount, ProviderId: m.ProviderID,
		LastError: m.LastError, AttentionReason: m.AttentionReason,
		QueuedAt: ts(m.QueuedAt), SentAt: ts(m.SentAt),
		DeliveredAt: ts(m.DeliveredAt), OpenedAt: ts(m.OpenedAt),
		ClickedAt: ts(m.ClickedAt), Events: eventsToProto(v.Events),
		TrackingEnabled: v.TrackingEnabled,
	}}, nil
}

func eventsToProto(in []store.ListEventsOfMessageRow) []*mailv1.DeliveryEvent {
	out := make([]*mailv1.DeliveryEvent, 0, len(in))
	for _, e := range in {
		out = append(out, &mailv1.DeliveryEvent{
			Id: e.ID, Kind: e.Kind, OccurredAt: ts(e.OccurredAt),
			Ip: e.Ip, UserAgent: e.UserAgent, IsProxy: e.IsProxy,
			TargetUrl: e.TargetUrl, Detail: e.Detail,
		})
	}
	return out
}

func (h *Handler) RequeueMessage(ctx context.Context, req *mailv1.RequeueMessageRequest) (*mailv1.RequeueMessageResponse, error) {
	if err := h.svc.Requeue(ctx, grpcx.TenantID(ctx), req.GetId(),
		req.GetNewEmail(), operator(ctx)); err != nil {
		return nil, err
	}
	return &mailv1.RequeueMessageResponse{Ok: true}, nil
}

func (h *Handler) AbandonMessage(ctx context.Context, req *mailv1.AbandonMessageRequest) (*mailv1.AbandonMessageResponse, error) {
	if err := h.svc.Abandon(ctx, grpcx.TenantID(ctx), req.GetId(),
		req.GetReason(), operator(ctx)); err != nil {
		return nil, err
	}
	return &mailv1.AbandonMessageResponse{Ok: true}, nil
}

// ---------------------------------------------------------------- signatures

func (h *Handler) ListSignatures(ctx context.Context, _ *mailv1.ListSignaturesRequest) (*mailv1.ListSignaturesResponse, error) {
	rows, err := h.svc.ListSignatures(ctx, grpcx.TenantID(ctx), operator(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.Signature, 0, len(rows))
	for _, r := range rows {
		// owner_type is not filled: every signature is its owner's now, and
		// the field only stays on the wire because deleting one is a
		// breaking change the proto check refuses.
		out = append(out, &mailv1.Signature{
			Id: r.ID, OwnerId: r.OwnerID,
			Name: r.Name, Content: r.Content, BodyFormat: r.BodyFormat,
			IsDefault: r.IsDefault,
		})
	}
	return &mailv1.ListSignaturesResponse{Signatures: out}, nil
}

// owner_type on the request is ignored on purpose: the owner is the caller.
func (h *Handler) CreateSignature(ctx context.Context, req *mailv1.CreateSignatureRequest) (*mailv1.CreateSignatureResponse, error) {
	id, err := h.svc.CreateSignature(ctx, grpcx.TenantID(ctx), app.SignatureInput{
		Name: req.GetName(), Content: req.GetContent(), Format: req.GetBodyFormat(),
		IsDefault: req.GetIsDefault(),
	}, operator(ctx))
	if err != nil {
		return nil, err
	}
	return &mailv1.CreateSignatureResponse{Id: id}, nil
}

func (h *Handler) UpdateSignature(ctx context.Context, req *mailv1.UpdateSignatureRequest) (*mailv1.UpdateSignatureResponse, error) {
	if err := h.svc.UpdateSignature(ctx, grpcx.TenantID(ctx), req.GetId(), app.SignatureInput{
		Name: req.GetName(), Content: req.GetContent(), Format: req.GetBodyFormat(),
		IsDefault: req.GetIsDefault(),
	}, operator(ctx)); err != nil {
		return nil, err
	}
	return &mailv1.UpdateSignatureResponse{Ok: true}, nil
}

func (h *Handler) DeleteSignature(ctx context.Context, req *mailv1.DeleteSignatureRequest) (*mailv1.DeleteSignatureResponse, error) {
	if err := h.svc.DeleteSignature(ctx, grpcx.TenantID(ctx), req.GetId(), operator(ctx)); err != nil {
		return nil, err
	}
	return &mailv1.DeleteSignatureResponse{Ok: true}, nil
}

// ---------------------------------------------------------------- templates

func (h *Handler) ListEmailTemplates(ctx context.Context, _ *mailv1.ListEmailTemplatesRequest) (*mailv1.ListEmailTemplatesResponse, error) {
	rows, err := h.svc.ListTemplates(ctx, grpcx.TenantID(ctx), operator(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.EmailTemplate, 0, len(rows))
	for _, r := range rows {
		// owner_type is not filled, same as for signatures: every template is
		// its owner's now, and the field only stays on the wire because
		// deleting one is a breaking change the proto check refuses.
		out = append(out, &mailv1.EmailTemplate{
			Id: r.ID, OwnerId: r.OwnerID,
			Name: r.Name, Lang: r.Lang, Subject: r.Subject,
			Content: r.Content, BodyFormat: r.BodyFormat,
		})
	}
	return &mailv1.ListEmailTemplatesResponse{Templates: out}, nil
}

// owner_type on the request is ignored on purpose: the owner is the caller.
func (h *Handler) CreateEmailTemplate(ctx context.Context, req *mailv1.CreateEmailTemplateRequest) (*mailv1.CreateEmailTemplateResponse, error) {
	id, err := h.svc.CreateTemplate(ctx, grpcx.TenantID(ctx), app.TemplateInput{
		Name: req.GetName(), Lang: req.GetLang(),
		Subject: req.GetSubject(), Content: req.GetContent(),
		Format: req.GetBodyFormat(),
	}, operator(ctx))
	if err != nil {
		return nil, err
	}
	return &mailv1.CreateEmailTemplateResponse{Id: id}, nil
}

func (h *Handler) UpdateEmailTemplate(ctx context.Context, req *mailv1.UpdateEmailTemplateRequest) (*mailv1.UpdateEmailTemplateResponse, error) {
	if err := h.svc.UpdateTemplate(ctx, grpcx.TenantID(ctx), req.GetId(), app.TemplateInput{
		Name: req.GetName(), Lang: req.GetLang(),
		Subject: req.GetSubject(), Content: req.GetContent(),
		Format: req.GetBodyFormat(),
	}, operator(ctx)); err != nil {
		return nil, err
	}
	return &mailv1.UpdateEmailTemplateResponse{Ok: true}, nil
}

func (h *Handler) DeleteEmailTemplate(ctx context.Context, req *mailv1.DeleteEmailTemplateRequest) (*mailv1.DeleteEmailTemplateResponse, error) {
	if err := h.svc.DeleteTemplate(ctx, grpcx.TenantID(ctx), req.GetId(), operator(ctx)); err != nil {
		return nil, err
	}
	return &mailv1.DeleteEmailTemplateResponse{Ok: true}, nil
}

// ---------------------------------------------------------------- suppression

func (h *Handler) ListSuppressions(ctx context.Context, req *mailv1.ListSuppressionsRequest) (*mailv1.ListSuppressionsResponse, error) {
	rows, err := h.svc.ListSuppressions(ctx, grpcx.TenantID(ctx), req.GetKeyword())
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.Suppression, 0, len(rows))
	for _, r := range rows {
		out = append(out, &mailv1.Suppression{
			Id: r.ID, Email: r.Email, Reason: r.Reason,
			Detail: r.Detail, CreatedAt: ts(r.CreatedAt),
		})
	}
	return &mailv1.ListSuppressionsResponse{Suppressions: out}, nil
}

func (h *Handler) AddSuppression(ctx context.Context, req *mailv1.AddSuppressionRequest) (*mailv1.AddSuppressionResponse, error) {
	if err := h.svc.Suppress(ctx, grpcx.TenantID(ctx),
		req.GetEmail(), req.GetReason(), req.GetDetail()); err != nil {
		return nil, err
	}
	return &mailv1.AddSuppressionResponse{Ok: true}, nil
}

func (h *Handler) RemoveSuppression(ctx context.Context, req *mailv1.RemoveSuppressionRequest) (*mailv1.RemoveSuppressionResponse, error) {
	if err := h.svc.Unsuppress(ctx, grpcx.TenantID(ctx), req.GetEmail()); err != nil {
		return nil, err
	}
	return &mailv1.RemoveSuppressionResponse{Ok: true}, nil
}

// ------------------------------------------------------ attachments & images

func (h *Handler) ListAttachments(ctx context.Context, req *mailv1.ListAttachmentsRequest) (*mailv1.ListAttachmentsResponse, error) {
	rows, err := h.svc.SignedAttachments(ctx, grpcx.TenantID(ctx), req.GetCampaignId())
	if err != nil {
		return nil, err
	}
	var total int64
	for _, a := range rows {
		total += a.FileSize
	}
	return &mailv1.ListAttachmentsResponse{
		Attachments: signedAttachmentsToProto(rows), TotalBytes: total,
	}, nil
}

func (h *Handler) ListImages(ctx context.Context, _ *mailv1.ListImagesRequest) (*mailv1.ListImagesResponse, error) {
	rows, err := h.svc.ListImages(ctx, grpcx.TenantID(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.EmailImage, 0, len(rows))
	for _, i := range rows {
		out = append(out, &mailv1.EmailImage{
			Id: i.ID, Token: i.Token, FileName: i.FileName, FileSize: i.FileSize,
			ContentType: i.ContentType, UploadedAt: ts(i.UploadedAt),
		})
	}
	return &mailv1.ListImagesResponse{Images: out}, nil
}

func (h *Handler) WithdrawImage(ctx context.Context, req *mailv1.WithdrawImageRequest) (*mailv1.WithdrawImageResponse, error) {
	if err := h.svc.WithdrawImage(ctx, grpcx.TenantID(ctx), req.GetId()); err != nil {
		return nil, err
	}
	return &mailv1.WithdrawImageResponse{Ok: true}, nil
}

func (h *Handler) PresignAttachment(ctx context.Context, req *mailv1.PresignAttachmentRequest) (*mailv1.PresignAttachmentResponse, error) {
	key, url, expires, err := h.svc.PresignAttachment(ctx, grpcx.TenantID(ctx), req.GetFileName())
	if err != nil {
		return nil, err
	}
	return &mailv1.PresignAttachmentResponse{
		FileKey: key, UploadUrl: url, ExpiresInSeconds: expires,
	}, nil
}

func (h *Handler) PreviewDraftAttachments(
	ctx context.Context, req *mailv1.PreviewDraftAttachmentsRequest,
) (*mailv1.PreviewDraftAttachmentsResponse, error) {
	refs := make([]app.DraftAttachmentRef, 0, len(req.GetFiles()))
	for _, f := range req.GetFiles() {
		refs = append(refs, app.DraftAttachmentRef{FileKey: f.GetFileKey(), FileName: f.GetFileName()})
	}
	files, err := h.svc.PreviewDraftAttachments(ctx, grpcx.TenantID(ctx), refs)
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.DraftAttachmentLinks, 0, len(files))
	for _, a := range files {
		out = append(out, &mailv1.DraftAttachmentLinks{
			FileKey: a.FileKey, FileName: a.FileName, ContentType: a.ContentType,
			FileSize: a.FileSize, DownloadUrl: a.DownloadURL,
			PreviewUrl: a.PreviewURL, PreviewKind: a.PreviewKind,
		})
	}
	return &mailv1.PreviewDraftAttachmentsResponse{Files: out}, nil
}

func (h *Handler) RegisterAttachment(ctx context.Context, req *mailv1.RegisterAttachmentRequest) (*mailv1.RegisterAttachmentResponse, error) {
	a, err := h.svc.RegisterAttachment(ctx, grpcx.TenantID(ctx),
		req.GetCampaignId(), req.GetFileName(), req.GetFileKey(), operator(ctx))
	if err != nil {
		return nil, err
	}
	return &mailv1.RegisterAttachmentResponse{Attachment: &mailv1.EmailAttachment{
		Id: a.ID, FileName: a.FileName, FileSize: a.FileSize, ContentType: a.ContentType,
	}}, nil
}

func (h *Handler) PresignImage(ctx context.Context, req *mailv1.PresignImageRequest) (*mailv1.PresignImageResponse, error) {
	key, url, expires, err := h.svc.PresignImage(ctx, grpcx.TenantID(ctx), req.GetFileName())
	if err != nil {
		return nil, err
	}
	return &mailv1.PresignImageResponse{
		FileKey: key, UploadUrl: url, ExpiresInSeconds: expires,
	}, nil
}

func (h *Handler) RegisterImage(ctx context.Context, req *mailv1.RegisterImageRequest) (*mailv1.RegisterImageResponse, error) {
	i, err := h.svc.RegisterImage(ctx, grpcx.TenantID(ctx),
		req.GetFileName(), req.GetFileKey(), operator(ctx))
	if err != nil {
		return nil, err
	}
	return &mailv1.RegisterImageResponse{Image: &mailv1.EmailImage{
		Id: i.ID, Token: i.Token, FileName: i.FileName,
		FileSize: i.FileSize, ContentType: i.ContentType,
	}}, nil
}

func (h *Handler) ImportImage(ctx context.Context, req *mailv1.ImportImageRequest) (*mailv1.ImportImageResponse, error) {
	i, err := h.svc.ImportImageFromURL(ctx, grpcx.TenantID(ctx), req.GetUrl(), operator(ctx))
	if err != nil {
		return nil, err
	}
	return &mailv1.ImportImageResponse{Image: &mailv1.EmailImage{
		Id: i.ID, Token: i.Token, FileName: i.FileName,
		FileSize: i.FileSize, ContentType: i.ContentType,
	}}, nil
}

// FetchImage is reached from the public route, so it carries no tenant and no
// operator: the token is the whole credential.
func (h *Handler) FetchImage(ctx context.Context, req *mailv1.FetchImageRequest) (*mailv1.FetchImageResponse, error) {
	b, contentType, err := h.svc.OpenImage(ctx, req.GetToken())
	if err != nil {
		return nil, err
	}
	return &mailv1.FetchImageResponse{Content: b, ContentType: contentType}, nil
}

// FetchAttachmentLink 同 FetchImage：从公开路由进来，token 就是全部凭据。
// 回的是地址不是内容——理由见 OpenAttachmentLink。
func (h *Handler) FetchAttachmentLink(ctx context.Context, req *mailv1.FetchAttachmentLinkRequest) (*mailv1.FetchAttachmentLinkResponse, error) {
	url, name, err := h.svc.OpenAttachmentLink(ctx, req.GetToken())
	if err != nil {
		return nil, err
	}
	return &mailv1.FetchAttachmentLinkResponse{Url: url, FileName: name}, nil
}

func (h *Handler) WithdrawAttachmentLink(ctx context.Context, req *mailv1.WithdrawAttachmentLinkRequest) (*mailv1.WithdrawAttachmentLinkResponse, error) {
	if err := h.svc.WithdrawAttachmentLink(ctx, grpcx.TenantID(ctx), req.GetAttachmentId()); err != nil {
		return nil, err
	}
	return &mailv1.WithdrawAttachmentLinkResponse{}, nil
}

func (h *Handler) ListSenders(ctx context.Context, _ *mailv1.ListSendersRequest) (*mailv1.ListSendersResponse, error) {
	rows, err := h.svc.ListSenders(ctx, grpcx.TenantID(ctx), operator(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.Sender, 0, len(rows))
	for _, r := range rows {
		out = append(out, &mailv1.Sender{
			EmployeeId: r.SenderID, Name: r.SenderName,
			MessageCount: r.MessageCount, FailedCount: r.FailedCount,
			LastSentAt: ts(r.LastSentAt),
		})
	}
	return &mailv1.ListSendersResponse{Senders: out}, nil
}

// ---------------------------------------------------------------- drafts

func (h *Handler) SaveDraft(ctx context.Context, req *mailv1.SaveDraftRequest) (*mailv1.SaveDraftResponse, error) {
	id, err := h.svc.SaveDraft(ctx, grpcx.TenantID(ctx), app.DraftInput{
		ID: req.GetId(), Subject: req.GetSubject(), Body: req.GetBody(),
		Format: req.GetBodyFormat(), SignatureID: req.GetSignatureId(),
		Kind:                req.GetKind(),
		Recipients:          recipientsFromProto(req.GetRecipients()),
		Attachments:         pendingFromProto(req.GetAttachments()),
		SendMode:            req.GetSendMode(),
		CC:                  recipientsFromProto(req.GetCc()),
		BCC:                 recipientsFromProto(req.GetBcc()),
		AccountID:           req.GetAccountId(),
		ReplyToInboundID:    req.GetReplyToInboundId(),
		ForwardInboundID:    req.GetForwardInboundId(),
		ForwardAsAttachment: req.GetForwardAsAttachment(),
		DisableTracking:     req.GetDisableTracking(),
	}, operator(ctx))
	if err != nil {
		return nil, err
	}
	return &mailv1.SaveDraftResponse{Id: id}, nil
}

func (h *Handler) ListDrafts(ctx context.Context, req *mailv1.ListDraftsRequest) (*mailv1.ListDraftsResponse, error) {
	rows, err := h.svc.ListDrafts(ctx, grpcx.TenantID(ctx), req.GetAccountId(), operator(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.Draft, 0, len(rows))
	for _, d := range rows {
		out = append(out, &mailv1.Draft{
			Id: d.ID, Subject: d.Subject, BodyFormat: d.BodyFormat, Kind: d.Kind,
			RecipientCount: d.RecipientCount, UpdatedAt: d.UpdatedAt,
			// 草稿箱是三行式的邮件列表了：写给谁（recipients）、关于什么
			// （subject）、写了个什么开头（snippet）。正文本身不在这儿——
			// 点开哪一封再 GetDraft 取全文。
			Recipients:     recipientsToProto(d.Recipients),
			Snippet:        d.Snippet,
			HasAttachments: d.HasAttachments,
		})
	}
	return &mailv1.ListDraftsResponse{Drafts: out}, nil
}

func (h *Handler) GetDraft(ctx context.Context, req *mailv1.GetDraftRequest) (*mailv1.GetDraftResponse, error) {
	d, err := h.svc.GetDraft(ctx, grpcx.TenantID(ctx), req.GetId(), operator(ctx))
	if err != nil {
		return nil, err
	}
	return &mailv1.GetDraftResponse{Draft: &mailv1.Draft{
		Id: d.ID, Subject: d.Subject, Body: d.Body, BodyFormat: d.Format,
		SignatureId: d.SignatureID, Kind: d.Kind, UpdatedAt: d.UpdatedAt,
		Recipients:          recipientsToProto(d.Recipients),
		Attachments:         pendingToProto(d.Attachments),
		SendMode:            d.SendMode,
		Cc:                  recipientsToProto(d.CC),
		Bcc:                 recipientsToProto(d.BCC),
		AccountId:           d.AccountID,
		ReplyToInboundId:    d.ReplyToInboundID,
		ForwardInboundId:    d.ForwardInboundID,
		ForwardAsAttachment: d.ForwardAsAttachment,
		DisableTracking:     d.DisableTracking,
	}}, nil
}

func (h *Handler) DeleteDraft(ctx context.Context, req *mailv1.DeleteDraftRequest) (*mailv1.DeleteDraftResponse, error) {
	if err := h.svc.DeleteDraft(ctx, grpcx.TenantID(ctx), req.GetId(), operator(ctx)); err != nil {
		return nil, err
	}
	return &mailv1.DeleteDraftResponse{Ok: true}, nil
}

func (h *Handler) SendDraft(ctx context.Context, req *mailv1.SendDraftRequest) (*mailv1.SendDraftResponse, error) {
	at, err := scheduleAt(req.GetScheduledAt())
	if err != nil {
		return nil, err
	}
	res, err := h.svc.SendDraft(ctx, grpcx.TenantID(ctx), req.GetId(), at, operator(ctx))
	if err != nil {
		return nil, err
	}
	return &mailv1.SendDraftResponse{Result: &mailv1.CreateCampaignResponse{
		CampaignId: res.CampaignID, CampaignNo: res.CampaignNo,
		Queued:      int32(res.Queued),
		Suppressed:  skippedToProto(res.Suppressed),
		NeedsReview: skippedToProto(res.NeedsReview),
	}}, nil
}

// scheduleAt parses the requested delivery moment. Empty means now.
func scheduleAt(v string) (time.Time, error) {
	if v == "" {
		return time.Time{}, nil
	}
	at, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}, apierr.Invalid("NT_SCHEDULE_BAD", "定时发送时间格式不正确")
	}
	return at, nil
}

func (h *Handler) ListScheduled(ctx context.Context, req *mailv1.ListScheduledRequest) (*mailv1.ListScheduledResponse, error) {
	// Only the size is read; pages are reached by cursor.
	_, size := page(req.GetPage())
	if size < 1 {
		size = 20
	}
	sends, total, next, err := h.svc.ListScheduled(ctx, grpcx.TenantID(ctx), operator(ctx), req.GetAccountId(), size, req.GetCursor())
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.ScheduledSend, 0, len(sends))
	for _, s := range sends {
		out = append(out, &mailv1.ScheduledSend{
			CampaignId: s.CampaignID, CampaignNo: s.CampaignNo,
			Subject: s.Subject, PendingCount: s.PendingCount,
			ToNames:     s.ToNames,
			ScheduledAt: s.ScheduledAt.Format(time.RFC3339),
			SendMode:    s.SendMode, BodyFormat: s.BodyFormat,
		})
	}
	return &mailv1.ListScheduledResponse{
		Sends: out, Meta: meta(total, req.GetPage()), NextCursor: next,
	}, nil
}

func (h *Handler) SendScheduledNow(ctx context.Context, req *mailv1.SendScheduledNowRequest) (*mailv1.SendScheduledNowResponse, error) {
	n, err := h.svc.SendScheduledNow(ctx, grpcx.TenantID(ctx), req.GetCampaignId(), operator(ctx))
	if err != nil {
		return nil, err
	}
	return &mailv1.SendScheduledNowResponse{Released: int32(n)}, nil
}

func (h *Handler) CancelScheduled(ctx context.Context, req *mailv1.CancelScheduledRequest) (*mailv1.CancelScheduledResponse, error) {
	n, draft, err := h.svc.CancelScheduled(ctx, grpcx.TenantID(ctx), req.GetCampaignId(), operator(ctx))
	if err != nil {
		return nil, err
	}
	return &mailv1.CancelScheduledResponse{Cancelled: int32(n), DraftId: draft}, nil
}

func recipientsFromProto(in []*mailv1.Recipient) []app.Recipient {
	out := make([]app.Recipient, 0, len(in))
	for _, r := range in {
		out = append(out, recipientFromProto(r))
	}
	return out
}

func partiesToProto(in []app.MailParty) []*mailv1.MailParty {
	if len(in) == 0 {
		return nil
	}
	out := make([]*mailv1.MailParty, 0, len(in))
	for _, p := range in {
		out = append(out, &mailv1.MailParty{Name: p.Name, Email: p.Email})
	}
	return out
}

func recipientsToProto(in []app.Recipient) []*mailv1.Recipient {
	out := make([]*mailv1.Recipient, 0, len(in))
	for _, r := range in {
		out = append(out, &mailv1.Recipient{
			ContactId: r.ContactID, Name: r.Name, Email: r.Email,
			CustomerId: r.CustomerID, CustomerName: r.CustomerName, Extra: r.Extra,
		})
	}
	return out
}

func pendingToProto(in []app.PendingAttachment) []*mailv1.PendingAttachment {
	out := make([]*mailv1.PendingAttachment, 0, len(in))
	for _, f := range in {
		out = append(out, &mailv1.PendingAttachment{FileName: f.FileName, FileKey: f.FileKey})
	}
	return out
}

func (h *Handler) GetMailHost(ctx context.Context, _ *mailv1.GetMailHostRequest) (*mailv1.GetMailHostResponse, error) {
	s, err := h.svc.GetMailHost(ctx, grpcx.TenantID(ctx))
	if err != nil {
		return nil, err
	}
	return &mailv1.GetMailHostResponse{Host: &mailv1.MailHost{
		Domain: s.Domain, SmtpHost: s.SMTPHost, SmtpPort: s.SMTPPort,
		SmtpSecurity: s.SMTPSecurity, ImapHost: s.IMAPHost, ImapPort: s.IMAPPort,
		ImapSecurity: s.IMAPSecurity, HourlyQuota: s.HourlyQuota, DailyQuota: s.DailyQuota,
	}}, nil
}

func (h *Handler) SaveMailHost(ctx context.Context, req *mailv1.SaveMailHostRequest) (*mailv1.SaveMailHostResponse, error) {
	in := req.GetHost()
	err := h.svc.SaveMailHost(ctx, grpcx.TenantID(ctx), app.MailHostSettings{
		Domain: in.GetDomain(), SMTPHost: in.GetSmtpHost(), SMTPPort: in.GetSmtpPort(),
		SMTPSecurity: in.GetSmtpSecurity(), IMAPHost: in.GetImapHost(), IMAPPort: in.GetImapPort(),
		IMAPSecurity: in.GetImapSecurity(), HourlyQuota: in.GetHourlyQuota(), DailyQuota: in.GetDailyQuota(),
	})
	if err != nil {
		return nil, err
	}
	return &mailv1.SaveMailHostResponse{Ok: true}, nil
}

func (h *Handler) GetMyMailAccount(ctx context.Context, req *mailv1.GetMyMailAccountRequest) (*mailv1.GetMyMailAccountResponse, error) {
	op := operator(ctx)
	v, err := h.svc.GetMyMailAccount(ctx, grpcx.TenantID(ctx), op.ID, req.GetAccountId())
	if err != nil {
		return nil, err
	}
	return &mailv1.GetMyMailAccountResponse{
		Account:        mailAccountToProto(v),
		ExcelAvailable: h.svc.ExcelAvailable(),
	}, nil
}

func mailAccountToProto(v app.MailAccountView) *mailv1.MailAccount {
	return &mailv1.MailAccount{
		Id: v.ID, Email: v.Email, Username: v.Username, HasSecret: v.HasSecret,
		VerifiedAt: v.VerifiedAt, LastError: v.LastError, NeedsReauth: v.AuthFailed, IsActive: v.IsActive,
		AuthKind: v.AuthKind, IsDefault: v.IsDefault, Kind: v.Kind,
		SmtpHost: v.SMTPHost, ImapHost: v.IMAPHost,
		Unread: v.Unread, LastReadAt: v.LastReadAt, UnboundAt: v.UnboundAt,
		KeepSentCopy: v.KeepSentCopy,
	}
}

func (h *Handler) ListMyMailboxes(ctx context.Context, _ *mailv1.ListMyMailboxesRequest) (*mailv1.ListMyMailboxesResponse, error) {
	op := operator(ctx)
	boxes, err := h.svc.ListMyMailboxes(ctx, grpcx.TenantID(ctx), op.ID)
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.MailAccount, 0, len(boxes))
	for _, b := range boxes {
		out = append(out, mailAccountToProto(b))
	}
	return &mailv1.ListMyMailboxesResponse{Accounts: out}, nil
}

func (h *Handler) UnbindMailbox(ctx context.Context, req *mailv1.UnbindMailboxRequest) (*mailv1.UnbindMailboxResponse, error) {
	op := operator(ctx)
	// op.ID 来自登录令牌，不是请求体：只能解自己的。「那个信箱是不是他的」
	// 由 SQL 的 WHERE 判定——不是他的就影响零行，翻成 404。
	if err := h.svc.UnbindMailbox(ctx, grpcx.TenantID(ctx), op.ID, req.GetAccountId()); err != nil {
		return nil, err
	}
	return &mailv1.UnbindMailboxResponse{}, nil
}

// AssignCompanyMailbox：管理员替员工分配主邮箱（00067）。
//
// 和 VerifyMailAccess 正相反：分给谁在请求体里，操作人是登录的这个人。
// 「这个人能不能替别人分配」网关那头已经按管理员工账号的权限判过；这里记
// 下的是谁动的手，落进留痕表的 actor_id。
//
// 每一种失败都以 ok=false 到达，host_rejected 分出哪些花了一次真登录——
// 和 VerifyMailAccess 一个约定，网关那边的限流逻辑照搬。
func (h *Handler) AssignCompanyMailbox(ctx context.Context, req *mailv1.AssignCompanyMailboxRequest) (*mailv1.AssignCompanyMailboxResponse, error) {
	op := operator(ctx)
	res, err := h.svc.AssignCompanyMailbox(ctx, grpcx.TenantID(ctx), op.ID, req.GetEmployeeId(), app.BindRequest{
		Email: req.GetEmail(), Provider: req.GetProvider(), Secret: req.GetSecret(),
		SMTPHost: req.GetSmtpHost(), SMTPPort: req.GetSmtpPort(), SMTPSecurity: req.GetSmtpSecurity(),
		IMAPHost: req.GetImapHost(), IMAPPort: req.GetImapPort(), IMAPSecurity: req.GetImapSecurity(),
	})
	if err != nil {
		return &mailv1.AssignCompanyMailboxResponse{
			Ok: false, Detail: err.Error(), HostRejected: app.FromMailHost(err),
		}, nil
	}
	return &mailv1.AssignCompanyMailboxResponse{
		Ok: true, Detail: res.Detail, AccountId: res.AccountID, Email: res.Email,
	}, nil
}

// GetCompanyMailbox：某人现在拿着的主邮箱。employee_id = 0 问自己。
//
// 问别人的那条路网关按「查看员工」的权限放行；问自己的那条路是登录时自动
// 开锁用的，谁都能问自己。
func (h *Handler) GetCompanyMailbox(ctx context.Context, req *mailv1.GetCompanyMailboxRequest) (*mailv1.GetCompanyMailboxResponse, error) {
	op := operator(ctx)
	employeeID := req.GetEmployeeId()
	if employeeID == 0 {
		employeeID = op.ID
	}
	v, ok, err := h.svc.CompanyMailboxOf(ctx, grpcx.TenantID(ctx), employeeID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return &mailv1.GetCompanyMailboxResponse{}, nil
	}
	// 本人开锁、而这个箱记着登录失败：先试一次，再按试完的结果回答。
	if req.GetRetryLogin() && employeeID == op.ID && v.AuthFailed {
		h.svc.RetryMailboxLogin(ctx, grpcx.TenantID(ctx), v.AccountID)
		if v, ok, err = h.svc.CompanyMailboxOf(ctx, grpcx.TenantID(ctx), employeeID); err != nil {
			return nil, err
		} else if !ok {
			return &mailv1.GetCompanyMailboxResponse{}, nil
		}
	}
	return &mailv1.GetCompanyMailboxResponse{Mailbox: &mailv1.CompanyMailbox{
		AccountId: v.AccountID, Email: v.Email, VerifiedAt: v.VerifiedAt,
		LastError: v.LastError, NeedsReauth: v.AuthFailed, IsActive: v.IsActive,
		AssignedAt: v.AssignedAt,
	}}, nil
}

func (h *Handler) SetDefaultMailbox(ctx context.Context, req *mailv1.SetDefaultMailboxRequest) (*mailv1.SetDefaultMailboxResponse, error) {
	op := operator(ctx)
	// op.ID 来自登录令牌，不是请求体：只能改自己的默认信箱，而「那个信箱
	// 是不是他的」由 SQL 的 WHERE 判定——不是他的就影响零行，翻成 404。
	if err := h.svc.SetDefaultMailbox(ctx, grpcx.TenantID(ctx), op.ID, req.GetAccountId()); err != nil {
		return nil, err
	}
	return &mailv1.SetDefaultMailboxResponse{}, nil
}

func (h *Handler) SetKeepSentCopy(ctx context.Context, req *mailv1.SetKeepSentCopyRequest) (*mailv1.SetKeepSentCopyResponse, error) {
	op := operator(ctx)
	// 同 SetDefaultMailbox：op.ID 来自登录令牌，「那个信箱是不是他的」由
	// SQL 的 WHERE 判定，不是他的就影响零行、翻成 404。
	if err := h.svc.SetKeepSentCopy(ctx, grpcx.TenantID(ctx), op.ID,
		req.GetAccountId(), req.GetKeep()); err != nil {
		return nil, err
	}
	return &mailv1.SetKeepSentCopyResponse{}, nil
}

func (h *Handler) RecordOpen(ctx context.Context, req *mailv1.RecordOpenRequest) (*mailv1.RecordOpenResponse, error) {
	// Never reports whether the key was real. The gateway serves the same
	// image either way, so telling it apart here would only create a way to
	// probe which sends exist.
	h.svc.RecordOpen(ctx, req.GetMessageKey(), req.GetUserAgent(), req.GetIp())
	return &mailv1.RecordOpenResponse{Ok: true}, nil
}

func inboundToProto(v app.InboundView) *mailv1.InboundMail {
	m := &mailv1.InboundMail{
		Id: v.ID, AccountId: v.AccountID,
		FromEmail: v.FromEmail, FromName: v.FromName,
		Subject: v.Subject, Snippet: v.Snippet, ThreadKey: v.ThreadKey,
		IsRead: v.IsRead, IsStarred: v.IsStarred, HasAttachments: v.HasAttachments,
		IsAnswered: v.IsAnswered,
		BodyHtml:   v.BodyHTML, QuotedHtml: v.QuotedHTML,
		BodyText: v.BodyText, ToEmail: v.ToEmail,
		ThreadCount: v.ThreadCount,
		Kind:        v.Kind,
		ToName:      v.ToName,
		Status:      v.Status,
		HasRaw:      v.HasRaw,
		Tracked:     v.Tracked,
		Folder:      v.Folder,
		View:        v.View,

		MessageIdHeader: v.MessageIDHeader,
		RawSize:         v.RawSize,
		ReplyTo:         v.ReplyTo,
		Cc:              v.CC,
		ToAll:           v.ToAll,
		ToParties:       partiesToProto(v.ToParties),
		CcParties:       partiesToProto(v.CcParties),
		AuthSpf:         v.AuthSPF,
		AuthDkim:        v.AuthDKIM,
	}
	if !v.OpenedAt.IsZero() {
		m.OpenedAt = v.OpenedAt.Format(time.RFC3339)
	}
	if !v.ReceivedAt.IsZero() {
		m.ReceivedAt = v.ReceivedAt.Format(time.RFC3339)
	}
	if !v.SentAt.IsZero() {
		m.SentAt = v.SentAt.Format(time.RFC3339)
	}
	for _, a := range v.Attachments {
		m.Attachments = append(m.Attachments, &mailv1.InboundAttachment{
			Id: a.ID, FileName: a.FileName, ContentType: a.ContentType,
			FileSize: a.FileSize, DownloadUrl: a.DownloadURL,
			PreviewUrl: a.PreviewURL, PreviewKind: a.PreviewKind, Revision: a.Revision,
			Stored: a.FileKey != "",
		})
	}
	return m
}

func (h *Handler) ListInbound(ctx context.Context, req *mailv1.ListInboundRequest) (*mailv1.ListInboundResponse, error) {
	op := operator(ctx)
	p, err := h.svc.ListInbound(ctx, grpcx.TenantID(ctx), op.ID, req.GetAccountId(),
		req.GetKeyword(), req.GetView(), req.GetCursor(), req.GetPage().GetPageSize(),
		app.ListSort{
			By: req.GetSortBy(), Dir: req.GetSortDir(),
			StarFirst: req.GetStarFirst(), UnreadFirst: req.GetUnreadFirst(),
		}, req.GetUnreadOnly())
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.InboundMail, 0, len(p.Mails))
	for _, r := range p.Mails {
		out = append(out, inboundToProto(r))
	}
	return &mailv1.ListInboundResponse{
		Mails: out, UnreadCount: p.Unread, NextCursor: p.NextCursor,
		Meta: &commonv1.PageMeta{Total: p.Total}, ListMode: string(p.Mode),
	}, nil
}

// GetMailListMode / SetMailListMode：收件箱列表按会话合并还是一行一封。
func (h *Handler) GetMailListMode(ctx context.Context, _ *mailv1.GetMailListModeRequest) (*mailv1.GetMailListModeResponse, error) {
	op := operator(ctx)
	mode := h.svc.ListMode(ctx, grpcx.TenantID(ctx), op.ID)
	return &mailv1.GetMailListModeResponse{ListMode: string(mode)}, nil
}

func (h *Handler) SetMailListMode(ctx context.Context, req *mailv1.SetMailListModeRequest) (*mailv1.SetMailListModeResponse, error) {
	op := operator(ctx)
	mode, err := h.svc.SetListMode(ctx, grpcx.TenantID(ctx), op.ID, req.GetListMode())
	if err != nil {
		return nil, err
	}
	return &mailv1.SetMailListModeResponse{ListMode: string(mode)}, nil
}

func (h *Handler) SearchMail(ctx context.Context, req *mailv1.SearchMailRequest) (*mailv1.SearchMailResponse, error) {
	op := operator(ctx)
	// account_ids 是现在的字段，account_id 是它之前那个单数的。两个都认：
	// 换版本时网关和这个服务不是同一刻起来的，中间那几秒旧网关只会发单数
	// 那一个，丢掉它就是「搜索几秒钟内搜遍全部信箱」——比搜不到更糟。
	accounts := req.GetAccountIds()
	if len(accounts) == 0 && req.GetAccountId() > 0 {
		accounts = []int64{req.GetAccountId()}
	}
	p, err := h.svc.SearchMail(ctx, grpcx.TenantID(ctx), op.ID, accounts,
		req.GetKeyword(), req.GetCursor(), req.GetPage().GetPageSize())
	if err != nil {
		return nil, err
	}
	hits := make([]*mailv1.SearchHit, 0, len(p.Hits))
	for _, h := range p.Hits {
		hits = append(hits, &mailv1.SearchHit{
			Mail:         inboundToProto(h.InboundView),
			Folder:       h.Folder,
			AccountId:    h.AccountID,
			MatchSnippet: h.MatchSnippet,
		})
	}
	return &mailv1.SearchMailResponse{
		Hits: hits, NextCursor: p.NextCursor,
		Meta: &commonv1.PageMeta{Total: p.Total},
	}, nil
}

func (h *Handler) ListRecipientHistorySuggestions(ctx context.Context, req *mailv1.ListRecipientHistorySuggestionsRequest) (*mailv1.ListRecipientHistorySuggestionsResponse, error) {
	matches, err := h.svc.RecipientHistorySuggestions(ctx, grpcx.TenantID(ctx), operator(ctx).ID, req.GetAccountId(), req.GetKeyword())
	if err != nil {
		return nil, err
	}
	contacts := make([]*mailv1.RecipientHistorySuggestion, 0, len(matches))
	for _, match := range matches {
		contacts = append(contacts, &mailv1.RecipientHistorySuggestion{
			Email: match.Email, Name: match.Name, LastContactAt: match.LastContactAt.Unix(), MatchRank: match.MatchRank,
		})
	}
	return &mailv1.ListRecipientHistorySuggestionsResponse{Contacts: contacts}, nil
}

func (h *Handler) GetInbound(ctx context.Context, req *mailv1.GetInboundRequest) (*mailv1.GetInboundResponse, error) {
	op := operator(ctx)
	v, err := h.svc.GetInbound(ctx, grpcx.TenantID(ctx), op.ID, req.GetId())
	if err != nil {
		return nil, err
	}
	return &mailv1.GetInboundResponse{Mail: inboundToProto(v)}, nil
}

// CleanPastedTable 是纯计算，不碰库也不碰邮箱服务器——它在这个服务里，是
// 因为净化器该和已有的那道发信白名单待在一起（同一份 bluemonday，同一套
// Go 测试），而不是因为它需要这里的任何东西。
func (h *Handler) CleanPastedTable(_ context.Context, req *mailv1.CleanPastedTableRequest) (*mailv1.CleanPastedTableResponse, error) {
	return &mailv1.CleanPastedTableResponse{Table: app.CleanPastedTable(req.GetHtml())}, nil
}

// PreviewInboundAttachment 已退役：办公文档在在线 Office 里直接打开，不再先
// 转成 PDF（2026-09-14）。
//
// **方法留着、只是不再干活**，因为 proto 用的是 FILE 档的兼容检查——从那份
// 文件里删掉一个 rpc 是破坏性变更，按仓库的两版规矩，这一版停服务、下一版
// 再把它从 proto 里拿掉。
//
// 回一句明确的错，不是悄悄回空地址：真有谁还在调它，该当场看见，而不是
// 拿到一个点不开的链接。今天没有调用方——网关那条路由已经撤了。
func (h *Handler) PreviewInboundAttachment(context.Context, *mailv1.PreviewInboundAttachmentRequest) (*mailv1.PreviewInboundAttachmentResponse, error) {
	return nil, apierr.Invalid("MAIL_PREVIEW_RETIRED",
		"这条预览方式已停用：办公文档现在直接在在线 Office 里打开")
}

func (h *Handler) DownloadInboundAttachments(ctx context.Context, req *mailv1.DownloadInboundAttachmentsRequest) (*mailv1.DownloadInboundAttachmentsResponse, error) {
	op := operator(ctx)
	bundle, err := h.svc.ZipInboundAttachments(ctx, grpcx.TenantID(ctx), op.ID, req.GetInboundId())
	if err != nil {
		return nil, err
	}
	return &mailv1.DownloadInboundAttachmentsResponse{
		Content: bundle.Content, FileName: bundle.FileName,
	}, nil
}

func (h *Handler) StartInboundExcelConversion(ctx context.Context, req *mailv1.StartInboundExcelConversionRequest) (*mailv1.StartInboundExcelConversionResponse, error) {
	op := operator(ctx)
	columns := make([]app.InquiryColumn, 0, len(req.GetTemplateColumns()))
	for _, column := range req.GetTemplateColumns() {
		columns = append(columns, app.InquiryColumn{
			FieldKey: column.GetFieldKey(), DisplayName: column.GetDisplayName(),
			DataType: column.GetDataType(), IsRequired: column.GetIsRequired(),
			DefaultValue: column.GetDefaultValue(),
		})
	}
	job, err := h.svc.StartExcelJob(
		ctx, grpcx.TenantID(ctx), op.ID, req.GetId(),
		req.AttachmentId, req.SelectedText, req.GetLocale(), columns,
		req.GetInquiryTemplateId(), req.GetInquiryTemplateCode(), req.GetInquiryTemplateVersion(),
	)
	if err != nil {
		return nil, err
	}
	return &mailv1.StartInboundExcelConversionResponse{Job: excelJobToProto(job)}, nil
}

func (h *Handler) OfficePreviewConfig(ctx context.Context, req *mailv1.OfficePreviewConfigRequest) (*mailv1.OfficePreviewConfigResponse, error) {
	op := operator(ctx)
	open, err := h.svc.OfficePreviewConfig(ctx, grpcx.TenantID(ctx), op,
		req.GetInboundId(), req.GetAttachmentId(), req.GetLang(), req.GetEdit())
	if err != nil {
		return nil, err
	}
	return &mailv1.OfficePreviewConfigResponse{
		DocsUrl: open.DocsURL, ConfigJson: open.ConfigJSON, Token: open.Token,
		Editable: open.Editable, Version: open.Version,
	}, nil
}

func (h *Handler) GetInboundExcelConversionJob(ctx context.Context, req *mailv1.GetInboundExcelConversionJobRequest) (*mailv1.GetInboundExcelConversionJobResponse, error) {
	op := operator(ctx)
	job, err := h.svc.GetExcelJob(ctx, grpcx.TenantID(ctx), op.ID, req.GetId())
	if err != nil {
		return nil, err
	}
	return &mailv1.GetInboundExcelConversionJobResponse{Job: excelJobToProto(job)}, nil
}

func excelJobToProto(job app.ExcelJob) *mailv1.ExcelConversionJob {
	out := &mailv1.ExcelConversionJob{
		Id: job.ID, Status: job.Status, ErrorCode: job.ErrorCode,
		ErrorMessage: job.ErrorMessage, InquiryTemplateId: job.InquiryTemplateID,
		InquiryTemplateCode: job.InquiryTemplateCode, InquiryTemplateVersion: job.InquiryTemplateVersion,
	}
	if !job.CreatedAt.IsZero() {
		out.CreatedAt = job.CreatedAt.Format(time.RFC3339)
	}
	if !job.CompletedAt.IsZero() {
		out.CompletedAt = job.CompletedAt.Format(time.RFC3339)
	}
	if job.Status == "COMPLETED" {
		out.Result = excelResultToProto(job.Result)
	}
	return out
}

func excelResultToProto(result app.ExcelResult) *mailv1.ConvertInboundToExcelResponse {
	resp := &mailv1.ConvertInboundToExcelResponse{
		FileName: result.FileName, FileData: result.Data, Model: result.Model,
	}
	for _, sheet := range result.Workbook.Sheets {
		preview := &mailv1.ExcelSheetPreview{
			Name: sheet.Name, Summary: sheet.Summary, Columns: sheet.Columns,
			TotalRows: int64(len(sheet.Rows)), ColumnKeys: sheet.ColumnKeys,
		}
		// 行数据通常不在这里。2026-09-14 起 workbook_json 只存 metadata
		// （见 app.Workbook.withoutRows），行由浏览器从 file_data 里解出来
		// ——文件的公式格旁边存着算好的值，读出来就是人要看的那个数。
		// 那种任务走到这儿 rows 是空的、total_rows 是 0。
		//
		// 下面这段只对改动之前完成、还没过留存期的旧任务有事做。给人看的
		// 那一版：总价列是算出来的数，不是「=S2*T2」。更早的任务连这一份也
		// 没有，回落到原始行——但原始行里恰恰躺着那串算式。所以回落之后
		// 还要再擦一道：算式是给 Excel 的，任何时候都不该出现在人眼前。
		rows := sheet.PreviewRows
		if len(rows) != len(sheet.Rows) {
			rows = stripFormulaCells(sheet.Rows)
		}
		if len(rows) > 200 {
			rows = rows[:200]
		}
		for _, row := range rows {
			preview.Rows = append(preview.Rows, &mailv1.ExcelSheetPreview_Row{Cells: row})
		}
		resp.Sheets = append(resp.Sheets, preview)
	}
	return resp
}

func (h *Handler) GetMailThread(ctx context.Context, req *mailv1.GetMailThreadRequest) (*mailv1.GetMailThreadResponse, error) {
	op := operator(ctx)
	items, err := h.svc.GetMailThread(ctx, grpcx.TenantID(ctx), op.ID, req.GetMessageId(), req.GetThreadKey())
	if err != nil {
		return nil, err
	}
	return &mailv1.GetMailThreadResponse{Items: threadItemsToProto(items)}, nil
}

// threadItemsToProto 把一条会话摊成 proto。读信和监管两条路共用。
func threadItemsToProto(items []app.ThreadItem) []*mailv1.ThreadItem {
	out := make([]*mailv1.ThreadItem, 0, len(items))
	for _, v := range items {
		it := &mailv1.ThreadItem{
			Direction: v.Direction, Id: v.ID, Subject: v.Subject,
			Body: v.Body, Quoted: v.Quoted, BodyFormat: v.BodyFormat,
			Counterparty: v.Counterparty, Who: v.Who,
			FromEmail: v.FromEmail, FromName: v.FromName,
			ToAll: v.ToAll, Cc: v.Cc, LocalMailId: v.LocalMailID,
		}
		if !v.At.IsZero() {
			it.At = v.At.Format(time.RFC3339)
		}
		for _, a := range v.Attachments {
			it.Attachments = append(it.Attachments, &mailv1.InboundAttachment{
				Id: a.ID, FileName: a.FileName, ContentType: a.ContentType,
				FileSize: a.FileSize, DownloadUrl: a.DownloadURL,
				PreviewUrl: a.PreviewURL, PreviewKind: a.PreviewKind, Revision: a.Revision,
				Stored: a.FileKey != "",
			})
		}
		out = append(out, it)
	}
	return out
}

// ---------------------------------------------------------------- 邮箱监管
//
// viewer_* 一律用**请求里带的**那三样，不是 operator(ctx)。这条路只经网关
// 一个入口，而网关是从登录令牌填的；这里再从 ctx 取一次的话，两处各有一份
// 真相，日后谁也说不清日志里记的是谁。规矩见 app/supervision.go 文件头。

func supervisionViewer(req interface {
	GetViewerId() int64
	GetViewerName() string
	GetClientIp() string
}) app.SupervisionViewer {
	return app.SupervisionViewer{
		EmployeeID: req.GetViewerId(),
		Name:       req.GetViewerName(),
		ClientIP:   req.GetClientIp(),
	}
}

func (h *Handler) ListSupervisableEmployees(ctx context.Context, _ *mailv1.ListSupervisableEmployeesRequest) (*mailv1.ListSupervisableEmployeesResponse, error) {
	rows, err := h.svc.SupervisableEmployees(ctx, grpcx.TenantID(ctx), operator(ctx).ID)
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.SupervisableEmployee, 0, len(rows))
	for _, r := range rows {
		e := &mailv1.SupervisableEmployee{
			EmployeeId: r.EmployeeID, Mailboxes: r.Mailboxes, Unread: r.Unread,
		}
		if !r.LastReadAt.IsZero() {
			e.LastReadAt = r.LastReadAt.Format(time.RFC3339)
		}
		out = append(out, e)
	}
	return &mailv1.ListSupervisableEmployeesResponse{Employees: out}, nil
}

func (h *Handler) SuperviseFolder(ctx context.Context, req *mailv1.SuperviseFolderRequest) (*mailv1.SuperviseFolderResponse, error) {
	p, err := h.svc.SuperviseFolder(ctx, grpcx.TenantID(ctx), supervisionViewer(req),
		req.GetEmployeeId(), req.GetEmployeeName(), req.GetFolder(),
		req.GetKeyword(), req.GetCursor(), req.GetPageSize())
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.InboundMail, 0, len(p.Mails))
	for _, r := range p.Mails {
		out = append(out, inboundToProto(r))
	}
	return &mailv1.SuperviseFolderResponse{
		Mails: out, NextCursor: p.NextCursor,
		Meta: &commonv1.PageMeta{Total: p.Total},
	}, nil
}

func (h *Handler) SuperviseMail(ctx context.Context, req *mailv1.SuperviseMailRequest) (*mailv1.SuperviseMailResponse, error) {
	v, thread, err := h.svc.SuperviseMail(ctx, grpcx.TenantID(ctx), supervisionViewer(req),
		req.GetEmployeeId(), req.GetEmployeeName(), req.GetId())
	if err != nil {
		return nil, err
	}
	return &mailv1.SuperviseMailResponse{
		Mail:   inboundToProto(v),
		Thread: threadItemsToProto(thread),
	}, nil
}

func (h *Handler) ListSupervisionLog(ctx context.Context, req *mailv1.ListSupervisionLogRequest) (*mailv1.ListSupervisionLogResponse, error) {
	rows, err := h.svc.SupervisionLog(ctx, grpcx.TenantID(ctx), req.GetEmployeeId(), req.GetLimit())
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.SupervisionLogEntry, 0, len(rows))
	for _, r := range rows {
		e := &mailv1.SupervisionLogEntry{
			Id: r.ID, ViewerId: r.ViewerID, ViewerName: r.ViewerName,
			TargetId: r.TargetID, TargetName: r.TargetName,
			Action: r.Action, Detail: r.Detail, ClientIp: r.ClientIP,
		}
		if !r.ViewedAt.IsZero() {
			e.ViewedAt = r.ViewedAt.Format(time.RFC3339)
		}
		out = append(out, e)
	}
	return &mailv1.ListSupervisionLogResponse{Entries: out}, nil
}

func (h *Handler) ExportMailThread(ctx context.Context, req *mailv1.ExportMailThreadRequest) (*mailv1.ExportMailThreadResponse, error) {
	doc, err := h.svc.ExportMailThread(ctx, grpcx.TenantID(ctx), operator(ctx), app.ExportRequest{
		ThreadKey: req.GetThreadKey(),
		Zone:      req.GetZone(),
		Lang:      req.GetLang(),
		ClientIP:  req.GetClientIp(),
	})
	if err != nil {
		return nil, err
	}
	return &mailv1.ExportMailThreadResponse{
		Content:     doc.Content,
		ContentType: doc.ContentType,
		FileName:    doc.FileName,
		TurnCount:   int32(doc.TurnCount),
	}, nil
}

func (h *Handler) ListMailExports(ctx context.Context, req *mailv1.ListMailExportsRequest) (*mailv1.ListMailExportsResponse, error) {
	rows, total, err := h.svc.ListExports(ctx, grpcx.TenantID(ctx), operator(ctx), req.GetPage(), req.GetSize())
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.ExportRecord, 0, len(rows))
	for _, r := range rows {
		out = append(out, &mailv1.ExportRecord{
			Id: r.ID, EmployeeId: r.EmployeeID, EmployeeName: r.EmployeeName,
			ThreadKey: r.ThreadKey, Subject: r.Subject, Counterparty: r.Counterparty,
			TurnCount: r.TurnCount, ByteSize: r.ByteSize, Format: r.Format,
			ClientIp: r.ClientIp, ExportedAt: ts(r.ExportedAt),
		})
	}
	return &mailv1.ListMailExportsResponse{Items: out, Total: total}, nil
}

func (h *Handler) MarkInbound(ctx context.Context, req *mailv1.MarkInboundRequest) (*mailv1.MarkInboundResponse, error) {
	op := operator(ctx)
	err := h.svc.MarkInbound(ctx, grpcx.TenantID(ctx), op.ID, req.GetId(),
		req.Read, req.Starred, req.Archived, req.Deleted, req.NotJunk,
		req.GetWholeThread())
	if err != nil {
		return nil, err
	}
	return &mailv1.MarkInboundResponse{Ok: true}, nil
}

func (h *Handler) PurgeInbound(ctx context.Context, req *mailv1.PurgeInboundRequest) (*mailv1.PurgeInboundResponse, error) {
	op := operator(ctx)
	if err := h.svc.PurgeInbound(ctx, grpcx.TenantID(ctx), op.ID, req.GetId(), req.GetWholeThread()); err != nil {
		return nil, err
	}
	return &mailv1.PurgeInboundResponse{Ok: true}, nil
}

func (h *Handler) MarkViewRead(ctx context.Context, req *mailv1.MarkViewReadRequest) (*mailv1.MarkViewReadResponse, error) {
	op := operator(ctx)
	n, err := h.svc.MarkViewRead(ctx, grpcx.TenantID(ctx), op.ID, req.GetView())
	if err != nil {
		return nil, err
	}
	return &mailv1.MarkViewReadResponse{Marked: int32(n)}, nil
}

func (h *Handler) EmptyTrash(ctx context.Context, _ *mailv1.EmptyTrashRequest) (*mailv1.EmptyTrashResponse, error) {
	op := operator(ctx)
	n, err := h.svc.EmptyTrash(ctx, grpcx.TenantID(ctx), op.ID)
	if err != nil {
		return nil, err
	}
	return &mailv1.EmptyTrashResponse{Deleted: int32(n)}, nil
}

func (h *Handler) EmptyJunk(ctx context.Context, _ *mailv1.EmptyJunkRequest) (*mailv1.EmptyJunkResponse, error) {
	op := operator(ctx)
	n, err := h.svc.EmptyJunk(ctx, grpcx.TenantID(ctx), op.ID)
	if err != nil {
		return nil, err
	}
	return &mailv1.EmptyJunkResponse{Deleted: int32(n)}, nil
}

func (h *Handler) SyncMailbox(ctx context.Context, req *mailv1.SyncMailboxRequest) (*mailv1.SyncMailboxResponse, error) {
	op := operator(ctx)
	n, pending, err := h.svc.SyncNow(ctx, grpcx.TenantID(ctx), op.ID, req.GetAccountId())
	if err != nil {
		return &mailv1.SyncMailboxResponse{
			Fetched: 0, Detail: err.Error(),
			// 只有授权码被拒才劝人重登。服务器掐线、超时之类自己会重试，
			// 劝人重输授权码只会让他反复做一件修不好任何东西的事。
			NeedsReauth: app.IsCredentialRejected(err),
		}, nil
	}
	// pending 不填 Detail：Detail 是给错误用的，前端见到它就弹红字。还在收
	// 不是错误。
	return &mailv1.SyncMailboxResponse{Fetched: int32(n), Pending: pending}, nil
}

func (h *Handler) ListMailboxSent(ctx context.Context, req *mailv1.ListMailboxSentRequest) (*mailv1.ListMailboxSentResponse, error) {
	op := operator(ctx)
	page, err := h.svc.ListMailboxSent(ctx, grpcx.TenantID(ctx), op.ID, req.GetAccountId(),
		req.GetKeyword(), req.GetCursor(), req.GetPage().GetPageSize(),
		app.ListSort{By: req.GetSortBy(), Dir: req.GetSortDir()})
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.InboundMail, 0, len(page.Mails))
	for _, r := range page.Mails {
		out = append(out, inboundToProto(r))
	}
	return &mailv1.ListMailboxSentResponse{
		Mails: out, Meta: &commonv1.PageMeta{Total: page.Total},
		NextCursor: page.NextCursor,
	}, nil
}

func (h *Handler) VerifyMailAccess(ctx context.Context, req *mailv1.VerifyMailAccessRequest) (*mailv1.VerifyMailAccessResponse, error) {
	op := operator(ctx)
	res, err := h.svc.VerifyMailSecret(ctx, grpcx.TenantID(ctx), op.ID, app.BindRequest{
		Email: req.GetEmail(), Provider: req.GetProvider(), Secret: req.GetSecret(),
		SMTPHost: req.GetSmtpHost(), SMTPPort: req.GetSmtpPort(), SMTPSecurity: req.GetSmtpSecurity(),
		IMAPHost: req.GetImapHost(), IMAPPort: req.GetImapPort(), IMAPSecurity: req.GetImapSecurity(),
	})
	if err != nil {
		// HostRejected separates "your code is wrong" from "we could not even
		// try". Only the first cost a real login against the mail host, and
		// only the first should cost the caller an attempt.
		return &mailv1.VerifyMailAccessResponse{
			Ok: false, Detail: err.Error(), HostRejected: app.FromMailHost(err),
		}, nil
	}
	return &mailv1.VerifyMailAccessResponse{
		Ok: true, Detail: res.Detail, AccountId: res.AccountID, Email: res.Email,
	}, nil
}

func (h *Handler) CompleteGoogleOAuth(ctx context.Context, req *mailv1.CompleteGoogleOAuthRequest) (*mailv1.CompleteGoogleOAuthResponse, error) {
	op := operator(ctx)
	email, err := h.svc.CompleteGoogleOAuth(ctx, grpcx.TenantID(ctx), op.ID,
		req.GetCode(), req.GetRedirectUri(), req.GetExpectEmail())
	if err != nil {
		return nil, err
	}
	return &mailv1.CompleteGoogleOAuthResponse{Email: email}, nil
}

// stripFormulaCells 把算式格清空，只用于预览。
//
// 修复前生成的任务缓存里，总价列存的是「=S2*T2」这样的算式：文件里它是
// 给 Excel 的，页面上原样打出来就成了给人看的乱码。重新生成会得到带
// PreviewRows 的新版本，但已经存下的那些不该继续显示成坏的。
//
// 复制而不是就地改：入参来自缓存对象，擦花了会连带影响同一次请求里别的
// 用途（下载的文件仍然要那串算式）。
func stripFormulaCells(rows [][]string) [][]string {
	out := make([][]string, len(rows))
	for i, row := range rows {
		copied := make([]string, len(row))
		for j, cell := range row {
			if strings.HasPrefix(cell, "=") {
				continue
			}
			copied[j] = cell
		}
		out[i] = copied
	}
	return out
}

// ExcelUsage 出智能转换的用量账（计量），给客户公司自己看。
//
// 名字用得上：owner_id 是数字，账要给人看，所以在这里补上姓名——目录在
// IAM，邮件服务不自己存人名。
//
// **这条路上不带金额。** estimated_cost / currency 两个字段还在 proto 里
// （删字段是破坏性改动），但这里一律不填：那是我们付给模型厂的钱，是平台
// 那一侧的口径，客户要知道的是「本月还能转几次」。留着不填而不是留着填，
// 差别是实打实的——页面不显示只挡住了眼睛，接口不返回才是真的没给出去。
func (h *Handler) ExcelUsage(ctx context.Context, req *mailv1.ExcelUsageRequest) (*mailv1.ExcelUsageResponse, error) {
	rows, err := h.svc.ExcelUsageByMonth(ctx, grpcx.TenantID(ctx), req.GetMonth())
	if err != nil {
		return nil, err
	}
	names := h.svc.EmployeeNames(ctx, grpcx.TenantID(ctx), ownerIDsOf(rows))
	out := make([]*mailv1.ExcelUsageRow, 0, len(rows))
	for _, r := range rows {
		out = append(out, &mailv1.ExcelUsageRow{
			Month: r.Month, OwnerId: r.OwnerID, OwnerName: names[r.OwnerID],
			Runs: r.Runs, Succeeded: r.Succeeded, Failed: r.Failed,
			InputTokens: r.InputTokens, OutputTokens: r.OutputTokens,
		})
	}
	// 额度是**这个人**的（2026-09-01 起），所以要带上他是谁。用 operator
	// 而不是请求里的字段：那是「我的用量页」，问的只能是自己。
	quota, err := h.svc.ExcelQuotaFor(ctx, grpcx.TenantID(ctx), operator(ctx).ID)
	if err != nil {
		return nil, err
	}
	return &mailv1.ExcelUsageResponse{Rows: out, Quota: &mailv1.ExcelQuota{
		Limited: quota.Limited, MonthlyRuns: quota.MonthlyRuns,
		UsedThisMonth: quota.UsedThisMonth, CurrentMonth: quota.CurrentMonth,
	}}, nil
}

// ListExcelQuotas / SetExcelQuota 是两条**跨租户**的接口：它们不看
// grpcx.TenantID(ctx)，看请求里点名的那家公司。
//
// 这在这个仓库里是例外，所以说清楚为什么：额度是我们和客户公司之间的商务
// 约定，定额度的是我们，不是任何一家客户——按 ctx 里的租户来做，平台运营
// 就只能给自己所在的那家公司定额度，等于这个功能不存在。守门放在网关的
// requirePlatformOperator，和死信台账用的是同一道门；除了那两条路由，没有
// 任何路径能走到这里。
func (h *Handler) ListExcelQuotas(ctx context.Context, _ *mailv1.ListExcelQuotasRequest) (*mailv1.ListExcelQuotasResponse, error) {
	quotas, month, err := h.svc.ListExcelQuotas(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.TenantExcelQuota, 0, len(quotas))
	for _, q := range quotas {
		out = append(out, &mailv1.TenantExcelQuota{
			TenantId: q.TenantID, Limited: q.Limited,
			MonthlyRuns: q.MonthlyRuns, UsedThisMonth: q.UsedThisMonth,
			InputTokens: q.InputTokens, OutputTokens: q.OutputTokens,
			EstimatedCost: q.EstimatedCost, Currency: q.Currency,
		})
	}
	return &mailv1.ListExcelQuotasResponse{Quotas: out, CurrentMonth: month}, nil
}

func (h *Handler) SetExcelQuota(ctx context.Context, req *mailv1.SetExcelQuotaRequest) (*mailv1.SetExcelQuotaResponse, error) {
	err := h.svc.SetExcelQuota(ctx, req.GetTenantId(), req.GetLimited(), req.GetMonthlyRuns(), operator(ctx).ID)
	if err != nil {
		return nil, err
	}
	return &mailv1.SetExcelQuotaResponse{}, nil
}

func ownerIDsOf(rows []app.ExcelUsageRow) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0, len(rows))
	for _, r := range rows {
		if r.OwnerID != 0 && !seen[r.OwnerID] {
			seen[r.OwnerID] = true
			out = append(out, r.OwnerID)
		}
	}
	return out
}

// ---------------------------------------------------------- 自建文件夹

func folderToProto(f app.MailFolder) *mailv1.MailFolder {
	return &mailv1.MailFolder{Id: f.ID, AccountId: f.AccountID, Name: f.Name, ViewKey: f.ViewKey(), Role: f.Role}
}

func (h *Handler) ListMailFolders(ctx context.Context, req *mailv1.ListMailFoldersRequest) (*mailv1.ListMailFoldersResponse, error) {
	op := operator(ctx)
	fs, err := h.svc.ListMailFolders(ctx, grpcx.TenantID(ctx), op.ID, req.GetAccountId())
	if err != nil {
		return nil, err
	}
	out := make([]*mailv1.MailFolder, 0, len(fs))
	for _, f := range fs {
		out = append(out, folderToProto(f))
	}
	return &mailv1.ListMailFoldersResponse{Folders: out}, nil
}

func (h *Handler) CreateMailFolder(ctx context.Context, req *mailv1.CreateMailFolderRequest) (*mailv1.CreateMailFolderResponse, error) {
	op := operator(ctx)
	f, err := h.svc.CreateMailFolder(ctx, grpcx.TenantID(ctx), op.ID, req.GetAccountId(), req.GetParentId(), req.GetName())
	if err != nil {
		return nil, err
	}
	return &mailv1.CreateMailFolderResponse{Folder: folderToProto(f)}, nil
}

func (h *Handler) RenameMailFolder(ctx context.Context, req *mailv1.RenameMailFolderRequest) (*mailv1.RenameMailFolderResponse, error) {
	op := operator(ctx)
	f, err := h.svc.RenameMailFolder(ctx, grpcx.TenantID(ctx), op.ID, req.GetId(), req.GetName())
	if err != nil {
		return nil, err
	}
	return &mailv1.RenameMailFolderResponse{Folder: folderToProto(f)}, nil
}

func (h *Handler) DeleteMailFolder(ctx context.Context, req *mailv1.DeleteMailFolderRequest) (*mailv1.DeleteMailFolderResponse, error) {
	op := operator(ctx)
	if err := h.svc.DeleteMailFolder(ctx, grpcx.TenantID(ctx), op.ID, req.GetId()); err != nil {
		return nil, err
	}
	return &mailv1.DeleteMailFolderResponse{}, nil
}

func (h *Handler) MoveInbound(ctx context.Context, req *mailv1.MoveInboundRequest) (*mailv1.MoveInboundResponse, error) {
	op := operator(ctx)
	if err := h.svc.MoveInbound(ctx, grpcx.TenantID(ctx), op.ID, req.GetId(), req.GetFolderId()); err != nil {
		return nil, err
	}
	return &mailv1.MoveInboundResponse{}, nil
}

func (h *Handler) MoveInboundBatch(ctx context.Context, req *mailv1.MoveInboundBatchRequest) (*mailv1.MoveInboundBatchResponse, error) {
	op := operator(ctx)
	out, err := h.svc.MoveInboundBatch(ctx, grpcx.TenantID(ctx), op.ID, req.GetIds(), req.GetFolderId(), req.GetWholeThread())
	if err != nil {
		return nil, err
	}
	return &mailv1.MoveInboundBatchResponse{Moved: int32(out.Moved), FailedIds: out.Failed, FailureReason: out.Reason}, nil
}
