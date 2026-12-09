package app

import (
	"context"

	"github.com/sgao19/erp-go/pkg/apierr"
)

type CorrespondenceIdentity struct {
	Emails           []string
	Linked, Excluded []int64
	Assigned         bool
}

func (s *Service) CorrespondenceIdentity(ctx context.Context, tenant, viewer int64, kind string, id int64) (CorrespondenceIdentity, error) {
	var result CorrespondenceIdentity
	var exists bool
	err := s.pool.QueryRow(ctx, `
		WITH addresses(kind, party_id, email) AS (
			SELECT 'customer', id, lower(btrim(company_email)) FROM customers WHERE tenant_id=$1
			UNION ALL SELECT 'customer', customer_id, lower(btrim(address))
			FROM customer_contacts CROSS JOIN LATERAL unnest(array_prepend(email::text, additional_emails)) AS address WHERE tenant_id=$1
			UNION ALL SELECT 'supplier', id, lower(btrim(contact_email)) FROM suppliers WHERE tenant_id=$1
			UNION ALL SELECT 'supplier', supplier_id, lower(btrim(email)) FROM supplier_contacts WHERE tenant_id=$1
		), unique_addresses AS (
			SELECT DISTINCT a.email FROM addresses a WHERE a.kind=$2 AND a.party_id=$3 AND a.email <> ''
			AND NOT EXISTS (SELECT 1 FROM addresses b WHERE b.email=a.email AND (b.kind,b.party_id)<>(a.kind,a.party_id))
		), owners AS (
			SELECT employee_id,status,start_date,end_date FROM customer_owners WHERE $2='customer' AND tenant_id=$1 AND customer_id=$3
			UNION ALL SELECT employee_id,status,start_date,end_date FROM supplier_owners WHERE $2='supplier' AND tenant_id=$1 AND supplier_id=$3
		)
		SELECT CASE WHEN $2='customer' THEN EXISTS (SELECT 1 FROM customers WHERE tenant_id=$1 AND id=$3)
			ELSE EXISTS (SELECT 1 FROM suppliers WHERE tenant_id=$1 AND id=$3) END,
			ARRAY(SELECT email FROM unique_addresses ORDER BY email),
			ARRAY(SELECT inbound_id FROM customer_mail_links WHERE tenant_id=$1 AND $2='customer' AND customer_id=$3),
			ARRAY(SELECT inbound_id FROM customer_mail_links WHERE tenant_id=$1 AND ($2 <> 'customer' OR customer_id <> $3)
				AND lower(btrim(email)) IN (SELECT email FROM unique_addresses)),
			EXISTS (SELECT 1 FROM owners WHERE employee_id=$4 AND status='ACTIVE'
				AND (start_date IS NULL OR start_date <= CURRENT_DATE)
				AND (end_date IS NULL OR end_date >= CURRENT_DATE))`, tenant, kind, id, viewer).
		Scan(&exists, &result.Emails, &result.Linked, &result.Excluded, &result.Assigned)
	if err == nil && !exists {
		err = apierr.NotFound("MD_CORRESPONDENCE_PARTY_NOT_FOUND", "档案不存在或无权访问")
	}
	return result, err
}
