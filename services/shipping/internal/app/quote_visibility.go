package app

import (
	"context"

	"github.com/sgao19/erp-go/pkg/apierr"
)

func (s *Service) allExecutionQuotes(ctx context.Context, op Operator) (bool, error) {
	if s.scopes == nil || op.ID <= 0 {
		return false, nil
	}
	visibility, err := s.scopes.VisibleEmployees(ctx, op.ID, "shipping_execution_quote")
	return visibility.All, err
}

func (s *Service) quotePermission(ctx context.Context, op Operator, permission string) (bool, error) {
	checker, ok := s.scopes.(interface {
		CheckPermission(context.Context, int64, string) (bool, error)
	})
	if !ok || op.ID <= 0 {
		return false, nil
	}
	return checker.CheckPermission(ctx, op.ID, permission)
}

// Project only demand fields into the inquiry workspace. For example, Remark
// on the handoff becomes the winning quote's note once an order is selected.
func inquiryDemand(h ContractHandoff) ContractHandoff {
	return ContractHandoff{ContractDeliveryDate: h.ContractDeliveryDate, ContractIncoterm: h.ContractIncoterm, ID: h.ID, InquiryParentID: h.InquiryParentID, ContractID: h.ContractID, ContractNo: h.ContractNo, VersionNo: h.VersionNo,
		ContractVersionID: h.ContractVersionID, BatchNo: h.BatchNo, CustomerID: h.CustomerID, CustomerName: h.CustomerName,
		PortOfLoading: h.PortOfLoading, PortOfDischarge: h.PortOfDischarge, Status: h.Status, AllocationStatus: h.AllocationStatus,
		PresaleReferencesJSON: h.PresaleReferencesJSON, CarrierForwarder: h.CarrierForwarder, ServiceOptionName: h.ServiceOptionName, Currency: h.Currency, FreightAmount: h.FreightAmount, EstimatedDeparture: h.EstimatedDeparture, EstimatedArrival: h.EstimatedArrival, SourceSalesRemark: h.SourceSalesRemark, CargoItems: h.CargoItems, CreatedAt: h.CreatedAt}
}

type quoteSummary struct {
	count      int32
	quantity   string
	taskStatus string
}

func (s *Service) inquirySummaries(ctx context.Context, tenant, id int64, op Operator, all bool) (map[int64]quoteSummary, error) {
	rows, err := s.pool.Query(ctx, `SELECT h.id,
 (SELECT count(*) FROM shipping_execution_requote_options o WHERE o.tenant_id=h.tenant_id AND o.handoff_id=h.id AND ($3 OR (o.created_by=$4 AND $4>0))),
 coalesce((SELECT string_agg(trim_scale(qty)::text||' '||uom_code,' / ' ORDER BY uom_code) FROM
 (SELECT sum(quantity) qty,uom_code FROM contract_shipping_handoff_cargo c WHERE c.tenant_id=h.tenant_id AND c.handoff_id=h.id GROUP BY uom_code) quantities),''),
 CASE WHEN EXISTS (SELECT 1 FROM contract_shipping_handoffs d WHERE d.inquiry_parent_id=h.id AND d.tenant_id=h.tenant_id AND d.status<>'RETURNED')
 AND NOT EXISTS (SELECT 1 FROM contract_shipping_handoff_cargo c WHERE c.handoff_id=h.id AND c.tenant_id=h.tenant_id AND NOT EXISTS
 (SELECT 1 FROM contract_shipping_handoffs d WHERE d.inquiry_parent_id=h.id AND d.tenant_id=h.tenant_id AND d.inquiry_item_id=c.contract_item_id AND d.status<>'RETURNED'))
 THEN 'CLOSED' ELSE coalesce((SELECT n.status FROM shipping_negotiations n WHERE n.tenant_id=h.tenant_id AND n.handoff_id=h.id AND n.status<>'CANCELLED' AND ($3 OR n.assignee_id=$4 OR n.assigned_by=$4) ORDER BY (n.status IN ('ASSIGNED','COMPLETED')) DESC,n.id DESC LIMIT 1),'') END
 FROM contract_shipping_handoffs h WHERE tenant_id=$1 AND ($2::bigint=0 OR id=$2)`, tenant, id, all, op.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	summaries := map[int64]quoteSummary{}
	for rows.Next() {
		var key int64
		var v quoteSummary
		if err := rows.Scan(&key, &v.count, &v.quantity, &v.taskStatus); err != nil {
			return nil, err
		}
		summaries[key] = v
	}
	return summaries, rows.Err()
}

func (s *Service) projectInquiries(ctx context.Context, tenant, id int64, rows []ContractHandoff, op Operator) ([]ContractHandoff, error) {
	all, err := s.allExecutionQuotes(ctx, op)
	if err != nil {
		return nil, err
	}
	downstream, err := s.quotePermission(ctx, op, "shipping:order:handle")
	if err != nil {
		return nil, err
	}
	summaries, err := s.inquirySummaries(ctx, tenant, id, op, all)
	if err != nil {
		return nil, err
	}
	out := make([]ContractHandoff, 0, len(rows))
	for _, h := range rows {
		if h.InquiryParentID != 0 {
			continue
		}
		summary := summaries[h.ID]
		open := h.Status == "WAITING_REQUOTE" || h.Status == "RETURNED"
		if id == 0 && (!open || summary.taskStatus == "CLOSED") {
			continue
		}
		if !open && summary.count == 0 && summary.taskStatus == "" && !((downstream || selectedParticipant(h, op)) && h.SelectedQuoteID > 0) {
			continue
		}
		row := inquiryDemand(h)
		if id > 0 && len(row.CargoItems) > 0 {
			draftRows, err := s.pool.Query(ctx, `SELECT h.inquiry_item_id,h.status<>'RETURNED',CASE WHEN $4 OR h.quote_selected_by=$3 OR o.created_by=$3 THEN h.id ELSE 0 END
     FROM contract_shipping_handoffs h LEFT JOIN shipping_execution_requote_options o ON o.tenant_id=h.tenant_id AND o.handoff_id=h.inquiry_parent_id AND o.id=h.selected_quote_id
     WHERE h.tenant_id=$1 AND h.inquiry_parent_id=$2`, tenant, id, op.ID, downstream)
			if err != nil {
				return nil, err
			}
			for draftRows.Next() {
				var item, draft int64
				var closed bool
				if err = draftRows.Scan(&item, &closed, &draft); err != nil {
					draftRows.Close()
					return nil, err
				}
				for i, c := range row.CargoItems {
					if c.ContractItemID == item {
						row.CargoItems[i].QuoteClosed = closed
						row.CargoItems[i].DraftHandoffID = draft
						break
					}
				}
			}
			draftRows.Close()
			if err = draftRows.Err(); err != nil {
				return nil, err
			}
		}
		row.CompareQuotes = all
		row.VisibleQuoteCount = summary.count
		row.NegotiationStatus = summary.taskStatus
		row.BatchQuantity = summary.quantity
		row.CanOpenOrder = !open && (selectedParticipant(h, op) || downstream)
		out = append(out, row)
	}
	return out, nil
}

func selectedParticipant(h ContractHandoff, op Operator) bool {
	return op.ID > 0 && (h.SelectedAuthorID == op.ID || h.SelectedByID == op.ID)
}

func (s *Service) orderReads(ctx context.Context, rows []ContractHandoff, op Operator) ([]ContractHandoff, error) {
	allowed, err := s.quotePermission(ctx, op, "shipping:order:handle")
	if err != nil {
		return nil, err
	}
	if allowed {
		return rows, nil
	}
	approver, err := s.quotePermission(ctx, op, "shipping:order:approve")
	if err != nil {
		return nil, err
	}
	out := make([]ContractHandoff, 0, len(rows))
	for _, h := range rows {

		if h.Status == "WAITING_REQUOTE" || h.Status == "RETURNED" {
			out = append(out, inquiryDemand(h))
			continue
		}
		ownSubmission := op.ID > 0 && h.OperatorID == op.ID && (h.Status == "PENDING_APPROVAL" || h.Status == "DRAFT")
		if ownSubmission || (approver && h.Status == "PENDING_APPROVAL") || (h.ManualOrderNo != "" && h.SelectedQuoteID == 0) || selectedParticipant(h, op) {
			out = append(out, h)
		}
	}
	return out, nil
}

func (s *Service) ReadHandoffs(ctx context.Context, tenant int64, status string, inquiry bool, op Operator) ([]ContractHandoff, error) {
	rows, err := s.ListD4ContractHandoffs(ctx, tenant, status)
	if err != nil {
		return nil, err
	}
	if inquiry {
		return s.projectInquiries(ctx, tenant, 0, rows, op)
	}
	return s.orderReads(ctx, rows, op)
}

func (s *Service) ReadHandoff(ctx context.Context, tenant, id int64, inquiry bool, op Operator) (ContractHandoff, error) {
	h, err := s.GetContractHandoff(ctx, tenant, id)
	if err != nil {
		return ContractHandoff{}, err
	}
	rows := []ContractHandoff{h}
	if inquiry {
		rows, err = s.projectInquiries(ctx, tenant, id, rows, op)
	} else {
		rows, err = s.orderReads(ctx, rows, op)
	}
	if err != nil {
		return ContractHandoff{}, err
	}
	if len(rows) == 0 {
		return ContractHandoff{}, apierr.NotFound("SHIPPING_HANDOFF_NOT_FOUND", "物流任务不存在")
	}
	result := rows[0]
	if !inquiry && result.Status == "PENDING_APPROVAL" {
		result.CanWithdrawApproval = result.ApprovalInstanceID > 0 && op.ID > 0 && result.OperatorID == op.ID
	}
	if !inquiry && result.InquiryParentID > 0 && (result.Status == "DRAFT" || result.Status == "PENDING_APPROVAL") {
		if err := s.populateDraftDetail(ctx, tenant, &result, op); err != nil {
			return ContractHandoff{}, err
		}
	}
	return result, nil
}

func (s *Service) CanManageOthersQuotes(ctx context.Context, op Operator) (bool, error) {
	dir, ok := s.directory.(interface {
		IsSuperAdmin(context.Context, int64) (bool, error)
	})
	if !ok || op.ID <= 0 {
		return false, nil
	}
	return dir.IsSuperAdmin(ctx, op.ID)
}
