package app

import (
	"context"
	"fmt"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/sgao19/erp-go/pkg/apierr"
	"github.com/sgao19/erp-go/services/mail/internal/store"
)

const CorrespondencePageSize = 100

type CorrespondenceFilter struct {
	Emails                      []string
	Linked, Excluded, Employees []int64
	All                         bool
	CustomerID, SupplierID, ID  int64
	Source                      string
	Page                        int32
}

type CorrespondenceMessage struct {
	ID, EmployeeID                                          int64
	Source, Subject, Email, ContactName, EmployeeName, Body string
	Outgoing                                                bool
	At                                                      time.Time
	Attachments                                             []Attachment
}

// The SQL prefilters sent headers. Only an actual parsed recipient is allowed
// to establish an address match, never a substring in a display name.
const correspondenceCandidates = `
WITH inbound AS (
	SELECT i.id, 'mailbox' AS source, i.owner_id, ''::text AS employee_name,
		i.folder='SENT' AS outgoing, i.subject, i.from_email AS email, i.from_name AS contact_name,
		coalesce(i.sent_at,i.received_at) AS occurred_at, i.to_email, i.to_all, i.cc,
		i.message_id, i.sent_message_id, i.id=ANY($4::bigint[]) AS explicit
	FROM email_inbound i
	WHERE i.tenant_id=$1 AND ($2 OR i.owner_id=ANY($3::bigint[]))
		AND ($8::bigint=0 OR ($9='mailbox' AND i.id=$8))
		AND i.deleted_at IS NULL AND (i.folder <> 'JUNK' OR i.not_junk) AND NOT i.is_bounce
		AND NOT i.id=ANY($5::bigint[])
		AND (i.id=ANY($4::bigint[]) OR CASE WHEN i.folder='SENT' THEN
			EXISTS (SELECT 1 FROM unnest($6::text[]) AS a(email)
				WHERE strpos(lower(concat_ws(' ',i.to_email,i.to_all,i.cc)), a.email)>0)
		ELSE lower(btrim(i.from_email))=ANY($6::text[]) END)
), outbound AS (
	SELECT m.id, 'delivery' AS source, m.sender_id, m.sender_name, TRUE, m.subject,
		coalesce(r.email,m.to_email), coalesce(r.name,m.to_name), m.sent_at,
		'', '', '', '', m.id, true
	FROM email_messages m
	LEFT JOIN LATERAL (
		SELECT p.email,p.name FROM email_message_recipients p
		WHERE p.tenant_id=m.tenant_id AND p.message_id=m.id AND p.status='ACCEPTED'
			AND (($7::bigint>0 AND p.customer_id=$7)
				OR (p.customer_id=0 AND lower(btrim(p.email))=ANY($6::text[])))
		ORDER BY p.id LIMIT 1
	) r ON TRUE
	WHERE m.tenant_id=$1 AND m.sender_id>0 AND ($2 OR m.sender_id=ANY($3::bigint[]))
		AND ($8::bigint=0 OR ($9='delivery' AND m.id=$8)) AND m.sent_at IS NOT NULL
		AND (r.email IS NOT NULL OR (m.send_mode='SEPARATE' AND (($7>0 AND m.customer_id=$7)
			OR (m.customer_id=0 AND lower(btrim(m.to_email))=ANY($6::text[])))))
)
SELECT * FROM (SELECT * FROM inbound UNION ALL SELECT * FROM outbound) AS candidates
ORDER BY occurred_at DESC, source DESC, id DESC`

func (s *Service) ReadCorrespondence(ctx context.Context, tenant int64, viewer SupervisionViewer, f CorrespondenceFilter) ([]CorrespondenceMessage, int, error) {
	if tenant <= 0 || viewer.EmployeeID <= 0 || (f.CustomerID > 0) == (f.SupplierID > 0) {
		return nil, 0, apierr.Invalid("MAIL_CORRESPONDENCE_PARTY", "档案或查看人无效")
	}
	if len(f.Employees) == 0 && !f.All {
		return nil, 0, nil
	}
	rows, err := s.pool.Query(ctx, correspondenceCandidates, tenant, f.All, f.Employees,
		correspondenceIDs(f.Linked), correspondenceIDs(f.Excluded), f.Emails, f.CustomerID, f.ID, f.Source)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	addresses := make(map[string]bool, len(f.Emails))
	for _, email := range f.Emails {
		addresses[email] = true
	}
	var matched []CorrespondenceMessage
	seen := map[string]bool{}
	for rows.Next() {
		var m CorrespondenceMessage
		var to, toAll, cc, messageID string
		var sentID int64
		var explicit bool
		if err := rows.Scan(&m.ID, &m.Source, &m.EmployeeID, &m.EmployeeName, &m.Outgoing, &m.Subject,
			&m.Email, &m.ContactName, &m.At, &to, &toAll, &cc, &messageID, &sentID, &explicit); err != nil {
			return nil, 0, err
		}
		if m.Source == "mailbox" && m.Outgoing && !explicit {
			contact, ok := correspondenceRecipient(addresses, firstNonEmpty(toAll, to), cc)
			if !ok {
				continue
			}
			m.Email, m.ContactName = contact.Address, contact.Name
		}
		key := correspondenceCopyKey(m, sentID, messageID)
		if key == "" || !seen[key] {
			seen[key] = true
			matched = append(matched, m)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if f.ID > 0 {
		if len(matched) != 1 {
			return nil, 0, errNotFound()
		}
		m := &matched[0]
		if m.EmployeeID != viewer.EmployeeID {
			detail := fmt.Sprintf("correspondence customer=%d supplier=%d %s=%d", f.CustomerID, f.SupplierID, m.Source, m.ID)
			if err := s.logSupervision(ctx, tenant, viewer, m.EmployeeID, m.EmployeeName, supervisionOpen, detail); err != nil {
				return nil, 0, err
			}
		}
		if err := s.loadCorrespondenceBody(ctx, tenant, m); err != nil {
			return nil, 0, err
		}
		return matched, 1, nil
	}
	start := min(max(int(f.Page)-1, 0)*CorrespondencePageSize, len(matched))
	return matched[start:min(start+CorrespondencePageSize, len(matched))], len(matched), nil
}

func correspondenceIDs(ids []int64) []int64 {
	if ids == nil {
		return []int64{}
	}
	return ids
}

func correspondenceRecipient(addresses map[string]bool, headers ...string) (*mail.Address, bool) {
	for _, header := range headers {
		parties, err := mail.ParseAddressList(header)
		if err != nil {
			continue
		}
		for _, party := range parties {
			if addresses[strings.ToLower(party.Address)] {
				return party, true
			}
		}
	}
	return nil, false
}

func correspondenceCopyKey(m CorrespondenceMessage, sentID int64, messageID string) string {
	if sentID > 0 {
		return "delivery:" + strconv.FormatInt(sentID, 10)
	}
	if messageID == "" {
		return ""
	}
	return fmt.Sprintf("%t\x00%s\x00%s\x00%s", m.Outgoing, messageID, strings.ToLower(m.Email), m.Subject)
}

func (s *Service) loadCorrespondenceBody(ctx context.Context, tenant int64, m *CorrespondenceMessage) error {
	if m.Source == "mailbox" {
		view, err := s.inboundFor(ctx, tenant, m.EmployeeID, m.ID, false)
		if err != nil {
			return err
		}
		m.Body = firstNonEmpty(view.BodyText, HTMLToText(view.BodyHTML))
		m.Attachments = view.Attachments
		return nil
	}
	row, err := s.q.GetMessage(ctx, store.GetMessageParams{TenantID: tenant, ID: m.ID})
	if err != nil {
		return err
	}
	m.Body = row.Body
	if row.BodyFormat == "HTML" {
		m.Body = firstNonEmpty(row.BodyText, HTMLToText(row.Body))
	}
	if row.CampaignID > 0 {
		m.Attachments, err = s.SignedAttachments(ctx, tenant, row.CampaignID)
	}
	return err
}
