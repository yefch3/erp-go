package httpapi

import (
	"strconv"
	"strings"

	commonv1 "github.com/sgao19/erp-go/gen/go/erp/common/v1"
	prv1 "github.com/sgao19/erp-go/gen/go/erp/procurement/v1"
)

// Use the same RPC for default and explicit order so all scope and filter
// rules are applied by the original service before paging the ordered rows.
func sortRPC[T any, R interface{ GetMeta() *commonv1.PageMeta }](order listOrder, page *commonv1.PageRequest,
	fields orderFields[T], fetch func() (R, error), items func(R) *[]T) (R, error) {
	requested, size := page.Page, page.PageSize
	return sortedList(order, requested, size, fields, func(p, n int32) (R, error) {
		page.Page, page.PageSize = p, n
		return fetch()
	}, func(r R) ([]T, int64) { return *items(r), r.GetMeta().GetTotal() }, func(r R, rows []T) {
		*items(r) = rows
		if meta := r.GetMeta(); meta != nil {
			meta.Page = max(1, requested)
			meta.PageSize = size
			if size <= 0 {
				meta.PageSize = 100
			}
		}
	})
}

// Match executionRFQBatchKeySQL and purchaseBatchKey. The list count is a
// count of batches, not product lines. Never split a batch across pages.
func requirementGroupKey(r *prv1.Requirement) string {
	if r.ContractId != 0 {
		return "CONTRACT-ID:" + strconv.FormatInt(r.ContractId, 10)
	}
	if no := strings.TrimSpace(r.ContractNo); no != "" {
		return "CONTRACT-NO:" + no
	}
	if r.QuotationId != 0 {
		return "QUOTATION-ID:" + strconv.FormatInt(r.QuotationId, 10)
	}
	if no := strings.TrimSpace(r.QuotationNo); no != "" {
		return "QUOTATION-NO:" + no
	}
	return "MANUAL:" + strconv.FormatInt(r.Id, 10)
}

type purchaseSortBatch struct {
	key, required, received, quoteStatus string
	progress                             *prv1.ExecutionBatchProgress
	lines                                []*prv1.Requirement
}

func purchaseSortGroups(r *prv1.ListRequirementsResponse) ([]*purchaseSortBatch, int64) {
	byKey := make(map[string]*purchaseSortBatch)
	var out []*purchaseSortBatch
	for _, line := range r.Requirements {
		key := requirementGroupKey(line)
		b := byKey[key]
		if b == nil {
			b = &purchaseSortBatch{key: key, quoteStatus: r.ExecutionQuoteStatuses[key], progress: r.ExecutionProgress[key]}
			byKey[key] = b
			out = append(out, b)
		}
		b.lines = append(b.lines, line)
		if line.RequiredDate != "" && (b.required == "" || line.RequiredDate < b.required) {
			b.required = line.RequiredDate
		}
		if line.CreatedAt != "" && (b.received == "" || line.CreatedAt < b.received) {
			b.received = line.CreatedAt
		}
	}
	return out, r.GetMeta().GetTotal()
}

func sortedPurchaseBatches(order listOrder, req *prv1.ListRequirementsRequest, fetch func() (*prv1.ListRequirementsResponse, error)) (*prv1.ListRequirementsResponse, error) {
	if !req.ExecutionBatchView || req.ExecutionBatchKey != "" || order.field == "" {
		return fetch()
	}
	page, size := req.Page.Page, req.Page.PageSize
	return sortedList(order, page, size, orderFields[*purchaseSortBatch]{
		"batch": func(b *purchaseSortBatch) sortValue {
			return labelValue(firstLabel(b.lines[0].ContractNo, b.lines[0].QuotationNo))
		},
		"customer":     func(b *purchaseSortBatch) sortValue { return labelValue(b.lines[0].CustomerName) },
		"requiredDate": func(b *purchaseSortBatch) sortValue { return dateValue(b.required) },
		"receivedDate": func(b *purchaseSortBatch) sortValue { return dateValue(b.received) },
		"products":     func(b *purchaseSortBatch) sortValue { return amountValue(strconv.Itoa(len(b.lines))) },
		"progress": func(b *purchaseSortBatch) sortValue {
			if b.progress == nil {
				return sortValue{}
			}
			switch {
			case b.progress.WaitingQuote > 0:
				return labelValue("1")
			case b.progress.WaitingSelection > 0:
				return labelValue("2")
			case b.progress.Negotiating > 0:
				return labelValue("3")
			case b.progress.WaitingDraft > 0:
				return labelValue("4")
			default:
				return labelValue("5")
			}
		},
	}, func(p, n int32) (*prv1.ListRequirementsResponse, error) {
		req.Page.Page, req.Page.PageSize = p, n
		return fetch()
	}, purchaseSortGroups, func(r *prv1.ListRequirementsResponse, groups []*purchaseSortBatch) {
		r.Requirements = nil
		r.ExecutionQuoteStatuses = map[string]string{}
		r.ExecutionProgress = map[string]*prv1.ExecutionBatchProgress{}
		for _, b := range groups {
			r.Requirements = append(r.Requirements, b.lines...)
			if b.quoteStatus != "" {
				r.ExecutionQuoteStatuses[b.key] = b.quoteStatus
			}
			if b.progress != nil {
				r.ExecutionProgress[b.key] = b.progress
			}
		}
		if r.Meta != nil {
			r.Meta.Page = max(1, page)
			r.Meta.PageSize = size
			if size < 1 {
				r.Meta.PageSize = 100
			}
		}
	})
}
