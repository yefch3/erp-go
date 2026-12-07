package app

import (
	"context"
	"math"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/sgao19/erp-go/pkg/apierr"
	"github.com/sgao19/erp-go/services/procurement/internal/store"
)

const executionRFQBatchKeySQL = `CASE
    WHEN r.contract_id <> 0 THEN 'CONTRACT-ID:' || r.contract_id
    WHEN btrim(r.contract_no) <> '' THEN 'CONTRACT-NO:' || btrim(r.contract_no)
    WHEN r.quotation_id <> 0 THEN 'QUOTATION-ID:' || r.quotation_id
    WHEN btrim(r.quotation_no) <> '' THEN 'QUOTATION-NO:' || btrim(r.quotation_no)
    ELSE 'MANUAL:' || r.id END`

// A replay of the same version can supply another line. It remains part of
// the deleted batch, while a newly effective contract version can be quoted.
var executionRFQNotDeletedSQL = `(r.execution_rfq_deleted_at IS NULL AND NOT EXISTS (
    SELECT 1 FROM purchase_requirements marker
    WHERE marker.tenant_id=r.tenant_id AND marker.execution_rfq_deleted_at IS NOT NULL
      AND (r.contract_id=0 OR marker.version_no=r.version_no)
      AND (` + strings.ReplaceAll(executionRFQBatchKeySQL, "r.", "marker.") + `)=(` + executionRFQBatchKeySQL + `)))`

// A released contract can still need factory selection after an order has
// claimed or released part of its demand. Older releases may be PENDING.
var executionRFQStateSQL = `(` + executionRFQNotDeletedSQL + ` AND (r.status = 'WAITING_REQUOTE' OR
    (r.contract_id > 0 AND r.contract_version_id > 0 AND r.status IN ('PENDING', 'PARTIALLY_ORDERED'))))`
var executionRFQOpenSQL = `(` + executionRFQStateSQL + ` AND contract_requirement_open(r.tenant_id, r.id) > 0)`

const executionRFQVisibleStateSQL = `(r.status = 'WAITING_REQUOTE' OR
    (r.contract_id > 0 AND r.contract_version_id > 0 AND r.status IN ('PENDING', 'PARTIALLY_ORDERED')) OR
    (r.contract_id > 0 AND r.contract_version_id > 0 AND r.status IN ('ORDERED', 'RECEIVED')) OR
    (r.status IN ('PENDING', 'PARTIALLY_ORDERED', 'ORDERED', 'RECEIVED') AND EXISTS (
      SELECT 1 FROM purchase_execution_assignments a WHERE a.tenant_id=r.tenant_id AND a.requirement_id=r.id AND NOT a.cancelled)))`
const executionRFQCurrentVersionSQL = `(r.contract_id = 0 OR NOT EXISTS (
    SELECT 1 FROM purchase_requirements newer
    WHERE newer.tenant_id=r.tenant_id AND newer.contract_id=r.contract_id AND newer.version_no>r.version_no))`

// Eligibility, search and pagination work at batch level. Quotes from an
// inaccessible line never contribute to a batch's status for this operator.
// The batch key matches the existing detail URLs in the procurement UI.
var executionBatchPageSQL = `
WITH scoped AS (
  SELECT r.id, r.tenant_id, r.required_date, r.contract_no, r.product_name, r.product_code,
    ` + executionRFQOpenSQL + ` AS open_for_rfq, ` + executionRFQBatchKeySQL + ` AS batch_key
  FROM purchase_requirements r
  WHERE r.tenant_id = $1 AND ($2::bool OR r.owner_id = ANY($3::bigint[]))
    AND ` + executionRFQNotDeletedSQL + ` AND ` + executionRFQVisibleStateSQL + ` AND ` + executionRFQCurrentVersionSQL + `
), remaining AS (
  SELECT s.*, count(*) OVER (PARTITION BY batch_key) AS total_specs,
    contract_requirement_open(s.tenant_id,s.id) - coalesce((
      SELECT sum(i.qty) FROM purchase_order_items i JOIN purchase_orders o ON o.tenant_id=i.tenant_id AND o.id=i.po_id
      WHERE i.tenant_id=s.tenant_id AND i.requirement_id=s.id AND o.status IN ('DRAFT','REJECTED','PENDING_APPROVAL')
    ),0) AS available_qty
  FROM scoped s WHERE $4::text='' OR batch_key=$4
), work AS (
  SELECT r.*, CASE
    WHEN EXISTS (SELECT 1 FROM purchase_execution_assignments a WHERE a.tenant_id=r.tenant_id AND a.requirement_id=r.id
      AND NOT a.cancelled AND a.po_id IS NULL AND a.negotiated_price IS NULL) THEN 'NEGOTIATING'
    WHEN EXISTS (SELECT 1 FROM purchase_execution_assignments a WHERE a.tenant_id=r.tenant_id AND a.requirement_id=r.id
      AND NOT a.cancelled AND a.po_id IS NULL) THEN 'WAITING_DRAFT'
    WHEN EXISTS (SELECT 1 FROM purchase_execution_supplier_quotes q WHERE q.tenant_id=r.tenant_id AND q.requirement_id=r.id)
      THEN 'WAITING_SELECTION' ELSE 'WAITING_QUOTE' END AS stage
  FROM remaining r WHERE open_for_rfq AND available_qty>0
), candidates AS (
  SELECT batch_key, min(required_date) AS earliest, array_agg(id ORDER BY id) AS ids,
    max(total_specs) AS total_specs,
    count(*) FILTER (WHERE stage='WAITING_QUOTE') AS waiting_quote,
    count(*) FILTER (WHERE stage='WAITING_SELECTION') AS waiting_selection,
    count(*) FILTER (WHERE stage='NEGOTIATING') AS negotiating,
    count(*) FILTER (WHERE stage='WAITING_DRAFT') AS waiting_draft
  FROM work
  GROUP BY batch_key
  HAVING ($5::text = '' OR bool_or(contract_no ILIKE '%' || $5 || '%' OR
    product_name ILIKE '%' || $5 || '%' OR product_code ILIKE '%' || $5 || '%'))
), quote_owners AS (
  SELECT r.batch_key, bool_or(q.created_by_id = $6 AND $6::bigint > 0) AS mine
  FROM candidates c
  JOIN work r ON r.batch_key = c.batch_key
  JOIN purchase_execution_supplier_quotes q ON q.tenant_id = r.tenant_id AND q.requirement_id = r.id
  GROUP BY r.batch_key
), matching AS (
  SELECT c.*, CASE WHEN q.mine THEN 'MY_QUOTED'
    WHEN q.batch_key IS NOT NULL THEN 'COLLEAGUE_QUOTED'
    ELSE 'WAITING' END AS quote_status
  FROM candidates c LEFT JOIN quote_owners q USING(batch_key)
), filtered AS (
  SELECT * FROM matching WHERE $7::text = '' OR quote_status = $7
), page AS (
  SELECT * FROM filtered
  ORDER BY earliest NULLS LAST, batch_key
  LIMIT $8::int OFFSET $9::bigint
)
SELECT coalesce(page.batch_key, ''), coalesce(page.quote_status, ''), coalesce(page.ids, '{}'::bigint[]), totals.total, coalesce(page.total_specs,0),coalesce(page.waiting_quote,0),coalesce(page.waiting_selection,0),coalesce(page.negotiating,0),coalesce(page.waiting_draft,0)
FROM (SELECT count(*) AS total FROM filtered) totals LEFT JOIN page ON true
ORDER BY page.earliest NULLS LAST, page.batch_key`

type ExecutionBatchProgress struct{ TotalSpecs, WaitingQuote, WaitingSelection, Negotiating, WaitingDraft int32 }

func (s *Service) ListExecutionBatchRequirements(ctx context.Context, tenantID int64, op Operator, keyword, batchKey, quoteStatus string, page, size int32, progress ...map[string]ExecutionBatchProgress) ([]store.ListRequirementsRow, int64, map[string]string, error) {
	switch quoteStatus {
	case "", "MY_QUOTED", "COLLEAGUE_QUOTED", "WAITING":
	default:
		return nil, 0, nil, apierr.Invalid("PR_EXECUTION_QUOTE_STATUS", "无效的实单报价状态")
	}
	visible, err := s.visibleRequirementsTo(ctx, op)
	if err != nil {
		return nil, 0, nil, err
	}
	page, size = normalizePage(page, size)
	if batchKey != "" {
		page, size, keyword, quoteStatus = 1, 1, "", ""
	}
	statuses := map[string]string{}
	var total int64
	var requirements []store.ListRequirementsRow
	err = pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, executionBatchPageSQL, tenantID, visible.All, visible.EmployeeIDs, batchKey, keyword, op.ID, quoteStatus, size, (int64(page)-1)*int64(size))
		if err != nil {
			return err
		}
		defer rows.Close()
		var ids []int64
		for rows.Next() {
			var key, status string
			var lines []int64
			var p ExecutionBatchProgress
			if err := rows.Scan(&key, &status, &lines, &total, &p.TotalSpecs, &p.WaitingQuote, &p.WaitingSelection, &p.Negotiating, &p.WaitingDraft); err != nil {
				return err
			}
			if key != "" {
				if len(progress) > 0 {
					progress[0][key] = p
				}
				statuses[key] = status
				ids = append(ids, lines...)
			}
		}
		if err := rows.Err(); err != nil || len(ids) == 0 {
			return err
		}
		requirements, err = s.q.WithTx(tx).ListRequirements(ctx, store.ListRequirementsParams{
			TenantID: tenantID, ScopeAll: visible.All, OwnerIds: visible.EmployeeIDs,
			RequirementIds: ids, RowLimit: math.MaxInt32,
		})
		return err
	})
	return requirements, total, statuses, err
}
