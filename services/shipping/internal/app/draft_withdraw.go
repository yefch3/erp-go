package app

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/sgao19/erp-go/pkg/apierr"
)

// Only expose the winning negotiation snapshot after the ordinary order access check.
func (s *Service) populateDraftDetail(ctx context.Context, tenant int64, h *ContractHandoff, op Operator) error {
	var source ShippingRequoteOption
	var assignee, submitter int64
	err := s.pool.QueryRow(ctx, `SELECT n.original,n.assignee_id,n.assignee_name,h.operator_id
 FROM contract_shipping_handoffs h JOIN shipping_negotiations n ON n.tenant_id=h.tenant_id
 AND n.draft_handoff_id=h.id AND n.option_id=h.selected_quote_id AND n.handoff_id=h.inquiry_parent_id
 AND n.contract_item_id=h.inquiry_item_id AND n.status='GENERATED'
 WHERE h.tenant_id=$1 AND h.id=$2`, tenant, h.ID).Scan(&source, &assignee, &h.NegotiationAssignee, &submitter)
	if err == pgx.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	h.OriginalFreightAmount = source.FreightAmount
	h.OriginalFreightCurrency = source.Currency
	if h.Status == "PENDING_APPROVAL" {
		h.CanWithdrawApproval = op.ID > 0 && op.ID == submitter
		return nil
	}
	if assignee == op.ID && op.ID > 0 {
		h.CanWithdrawDraft = true
		return nil
	}
	h.CanWithdrawDraft, err = s.canDelegateNegotiation(ctx, op)
	return err
}

type approvalWithdrawer interface {
	Withdraw(context.Context, int64) error
}

func (s *Service) WithdrawShippingDraft(ctx context.Context, tenant, id int64, expected, revision string, op Operator) error {
	h, err := s.ReadHandoff(ctx, tenant, id, false, op)
	if err != nil {
		return err
	}
	if h.InquiryParentID == 0 || revision == "" || h.UpdatedAt != revision || h.Status != expected {
		return negotiationUnavailable()
	}
	if !(expected == "DRAFT" && h.CanWithdrawDraft || expected == "PENDING_APPROVAL" && h.CanWithdrawApproval) {
		return apierr.Permission("SHIPPING_WITHDRAW_DENIED", "当前人员无权撤回这份单据")
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Generation locks the batch before its specification draft. Use the same lock order.
		var parent int64
		if err := tx.QueryRow(ctx, `SELECT id FROM contract_shipping_handoffs WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, tenant, h.InquiryParentID).Scan(&parent); err != nil {
			return err
		}
		var instance int64
		err := tx.QueryRow(ctx, `SELECT coalesce(approval_instance_id,0) FROM contract_shipping_handoffs
 WHERE tenant_id=$1 AND id=$2 AND status=$3 AND updated_at::text=$4 FOR UPDATE`, tenant, id, expected, revision).Scan(&instance)
		if err == pgx.ErrNoRows {
			return negotiationUnavailable()
		}
		if err != nil {
			return err
		}
		if expected == "PENDING_APPROVAL" {
			client, ok := s.approvals.(approvalWithdrawer)
			if !ok || instance <= 0 {
				return apierr.Conflict("SHIPPING_APPROVAL_UNAVAILABLE", "审批服务未配置")
			}
			if err := client.Withdraw(ctx, instance); err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `UPDATE contract_shipping_handoffs SET status='DRAFT',approval_instance_id=0,updated_at=now() WHERE tenant_id=$1 AND id=$2`, tenant, id)
			return err
		}
		cmd, err := tx.Exec(ctx, `UPDATE shipping_negotiations SET status='ASSIGNED',draft_handoff_id=NULL,updated_at=now()
 WHERE tenant_id=$1 AND handoff_id=$2 AND draft_handoff_id=$3 AND option_id=$4 AND status='GENERATED'`, tenant, parent, id, h.SelectedQuoteID)
		if err != nil {
			return err
		}
		if cmd.RowsAffected() != 1 {
			return negotiationUnavailable()
		}
		// A returned specification slot is reusable by lineDraft; keep the original task, terms and notes.
		_, err = tx.Exec(ctx, `UPDATE contract_shipping_handoffs SET status='RETURNED',return_reason='撤回至议价',updated_at=now() WHERE tenant_id=$1 AND id=$2`, tenant, id)
		return err
	})
}
