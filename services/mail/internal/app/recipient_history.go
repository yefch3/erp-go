package app

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/sgao19/erp-go/services/mail/internal/store"
)

const recipientHistoryLimit = 12

var recipientHistoryPattern = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

type RecipientHistorySuggestion struct {
	MailParty
	LastContactAt time.Time
	MatchRank     int32
}

// RecipientHistorySuggestions looks up addresses that already appeared in this
// employee's mailbox. It reads only headers and keeps a bounded ranked set.
func (s *Service) RecipientHistorySuggestions(ctx context.Context, tenantID, ownerID, accountID int64, keyword string) ([]RecipientHistorySuggestion, error) {
	keyword = strings.TrimSpace(keyword)
	if tenantID <= 0 || ownerID <= 0 || accountID <= 0 || keyword == "" {
		return nil, nil
	}
	pattern := "%" + recipientHistoryPattern.Replace(keyword) + "%"
	rows, err := s.pool.Query(ctx, recipientHistorySQL, tenantID, ownerID, accountID, pattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := make([]RecipientHistorySuggestion, 0, recipientHistoryLimit+1)
	keyword = strings.ToLower(keyword)
	for rows.Next() {
		var party MailParty
		var header, mailboxEmail string
		var at time.Time
		if err := rows.Scan(&party.Name, &party.Email, &header, &at, &mailboxEmail); err != nil {
			return nil, err
		}
		if header == "" {
			matches = addHistoryMatch(matches, party, at, mailboxEmail, keyword)
			continue
		}
		for _, party := range parseParties(header) {
			matches = addHistoryMatch(matches, party, at, mailboxEmail, keyword)
		}
	}
	if err := rows.Err(); err != nil || len(matches) == 0 {
		return matches, err
	}
	emails := make([]string, 0, len(matches))
	for _, match := range matches {
		emails = append(emails, match.Email)
	}
	suppressed, err := s.q.SuppressedAmong(ctx, store.SuppressedAmongParams{TenantID: tenantID, Emails: emails})
	if err != nil || len(suppressed) == 0 {
		return matches, err
	}
	return slices.DeleteFunc(matches, func(match RecipientHistorySuggestion) bool {
		return slices.ContainsFunc(suppressed, func(row store.SuppressedAmongRow) bool { return row.Email == match.Email })
	}), nil
}

func addHistoryMatch(matches []RecipientHistorySuggestion, party MailParty, at time.Time, mailboxEmail, keyword string) []RecipientHistorySuggestion {
	party.Email = strings.ToLower(strings.TrimSpace(party.Email))
	party.Name = strings.TrimSpace(party.Name)
	if !looksLikeAddress(party.Email) || party.Email == mailboxEmail {
		return matches
	}
	name := strings.ToLower(party.Name)
	var rank int32
	switch {
	case party.Email == keyword || name == keyword:
		rank = 0
	case strings.HasPrefix(party.Email, keyword) || strings.HasPrefix(name, keyword):
		rank = 1
	case strings.Contains(party.Email, keyword) || strings.Contains(name, keyword):
		rank = 2
	default:
		// A different recipient in the same header may have matched SQL.
		return matches
	}
	match := RecipientHistorySuggestion{MailParty: party, LastContactAt: at, MatchRank: rank}
	if i := slices.IndexFunc(matches, func(row RecipientHistorySuggestion) bool { return row.Email == party.Email }); i >= 0 {
		if compareHistoryMatch(match, matches[i]) >= 0 {
			return matches
		}
		matches[i] = match
	} else {
		matches = append(matches, match)
	}
	slices.SortFunc(matches, compareHistoryMatch)
	return matches[:min(len(matches), recipientHistoryLimit)]
}

func compareHistoryMatch(a, b RecipientHistorySuggestion) int {
	if order := cmp.Compare(a.MatchRank, b.MatchRank); order != 0 {
		return order
	}
	if order := b.LastContactAt.Compare(a.LastContactAt); order != 0 {
		return order
	}
	if order := cmp.Compare(a.Email, b.Email); order != 0 {
		return order
	}
	if a.Name == "" && b.Name != "" {
		return 1
	}
	if b.Name == "" && a.Name != "" {
		return -1
	}
	return cmp.Compare(a.Name, b.Name)
}

const recipientHistorySQL = `
WITH mailbox AS (
    SELECT a.tenant_id, a.employee_id, a.id, lower(btrim(a.email)) AS email
    FROM mail_accounts a
    WHERE a.tenant_id = $1::bigint AND a.employee_id = $2::bigint AND a.id = $3::bigint
      AND a.is_active AND a.unbound_at IS NULL
), synced_mail AS NOT MATERIALIZED (
    SELECT i.folder, i.from_name, i.from_email, i.to_all, i.to_email, i.cc,
        m.email AS mailbox_email, coalesce(i.sent_at, i.received_at) AS at
    FROM mailbox m
    JOIN email_inbound i ON i.tenant_id = m.tenant_id AND i.owner_id = m.employee_id AND i.account_id = m.id
    WHERE i.deleted_at IS NULL AND NOT i.is_bounce
      AND i.folder NOT IN ('TRASH', 'DRAFT', 'DRAFTS')
      AND (i.folder <> 'JUNK' OR i.not_junk)
      AND NOT EXISTS (
          SELECT 1 FROM mail_folders f
          WHERE f.tenant_id = i.tenant_id AND f.account_id = i.account_id AND f.host_name = i.folder
            AND (f.role IN ('DRAFTS', 'TRASH', 'SYSTEM') OR (f.role = 'JUNK' AND NOT i.not_junk))
      )
)
SELECT i.from_name, i.from_email, ''::text AS header, i.at, i.mailbox_email
FROM synced_mail i
WHERE i.folder <> 'SENT'
  AND (i.from_name ILIKE $4::text OR i.from_email ILIKE $4::text)
UNION ALL
SELECT '', '', h.header, i.at, i.mailbox_email
FROM synced_mail i
CROSS JOIN LATERAL (VALUES (coalesce(nullif(i.to_all, ''), i.to_email)), (i.cc)) h(header)
WHERE i.folder = 'SENT' AND h.header ILIKE $4::text
UNION ALL
SELECT r.name, r.email, '', m.sent_at, a.email
FROM mailbox a
JOIN email_messages m ON m.tenant_id = a.tenant_id AND m.sender_id = a.employee_id AND m.account_id = a.id
CROSS JOIN LATERAL (
    SELECT m.to_name AS name, m.to_email AS email
    WHERE m.send_mode <> 'MERGED'
    UNION ALL
    -- These are the authenticated sender's own accepted recipients, including Bcc.
    SELECT r.name, r.email
    FROM email_message_recipients r
    WHERE r.tenant_id = m.tenant_id AND r.message_id = m.id AND r.status = 'ACCEPTED'
) r
WHERE m.sent_at IS NOT NULL AND m.status IN ('ACCEPTED', 'DELIVERED')
  AND (m.from_email = '' OR lower(btrim(m.from_email)) = a.email)
  AND (r.name ILIKE $4::text OR r.email ILIKE $4::text)
  AND NOT EXISTS (
      SELECT 1 FROM email_inbound copy
      WHERE copy.tenant_id = m.tenant_id AND copy.owner_id = m.sender_id AND copy.account_id = m.account_id
        AND copy.sent_message_id = m.id AND (copy.deleted_at IS NOT NULL OR copy.folder = 'TRASH')
  );`
