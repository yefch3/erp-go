package app

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/sgao19/erp-go/pkg/apierr"
)

type NegotiationTerms struct {
	Amount, LaycanStart, LaycanEnd, CarrierName, Remark string
	CarrierID                                           int64
}
type Negotiation struct {
	DraftID, ID, AssigneeID, AssignedBy int64
	Status, AssigneeName, Instruction   string
	Original                            ShippingRequoteOption
	NegotiationTerms
}
type NegotiationChange struct {
	Action, Instruction          string
	TaskID, OptionID, AssigneeID int64
	NegotiationTerms
}

const negotiationSelect = `SELECT id,status,assignee_id,assignee_name,assigned_by,instruction,original,
amount::text,coalesce(laycan_start::text,''),coalesce(laycan_end::text,''),carrier_id,carrier_name,remark,coalesce(draft_handoff_id,0)
FROM shipping_negotiations`

func scanNegotiation(row pgx.Row) (Negotiation, error) {
	var n Negotiation
	err := row.Scan(&n.ID, &n.Status, &n.AssigneeID, &n.AssigneeName, &n.AssignedBy, &n.Instruction, &n.Original,
		&n.Amount, &n.LaycanStart, &n.LaycanEnd, &n.CarrierID, &n.CarrierName, &n.Remark, &n.DraftID)
	return n, err
}
func (s *Service) ListNegotiations(ctx context.Context, tenant, id int64, op Operator) ([]Negotiation, error) {
	all, err := s.allExecutionQuotes(ctx, op)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, negotiationSelect+` WHERE tenant_id=$1 AND handoff_id=$2 AND ($3 OR assignee_id=$4 OR assigned_by=$4) ORDER BY id DESC`, tenant, id, all, op.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Negotiation{}
	for rows.Next() {
		n, e := scanNegotiation(rows)
		if e != nil {
			return nil, e
		}
		if n.DraftID > 0 && op.ID != n.AssignedBy && op.ID != n.Original.CreatedBy {
			n.DraftID = 0
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
func (s *Service) canAssignNegotiation(ctx context.Context, op Operator) (bool, error) {
	all, err := s.allExecutionQuotes(ctx, op)
	if err != nil || !all {
		return false, err
	}
	return s.quotePermission(ctx, op, "shipping:quote:select")
}
func (s *Service) canDelegateNegotiation(ctx context.Context, op Operator) (bool, error) {
	admin, err := s.CanManageOthersQuotes(ctx, op)
	if err != nil || admin {
		return admin, err
	}
	all, err := s.allExecutionQuotes(ctx, op)
	if err != nil || !all {
		return false, err
	}
	return s.quotePermission(ctx, op, "shipping:negotiation:delegate")
}

func negotiationUnavailable() error {
	return apierr.Conflict("SHIPPING_NEGOTIATION_CHANGED", "议价任务状态已更新，请刷新后重试")
}
func (s *Service) UpdateNegotiation(ctx context.Context, tenant, id int64, in NegotiationChange, op Operator) error {
	if in.Action == "confirm_draft" {
		_, err := s.generateNegotiatedDraft(ctx, tenant, id, in.OptionID, in.TaskID, op, &in.NegotiationTerms)
		return err
	}
	if err := s.checkHandoffExecution(ctx, tenant, id); err != nil {
		return err
	}
	manager, err := s.canAssignNegotiation(ctx, op)
	if err != nil {
		return err
	}
	if in.Action != "complete" && !manager {
		return apierr.Permission("SHIPPING_NEGOTIATION_DENIED", "没有指派议价权限")
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var status string
		if e := tx.QueryRow(ctx, `SELECT status FROM contract_shipping_handoffs WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, tenant, id).Scan(&status); e != nil {
			return e
		}
		if status != "WAITING_REQUOTE" && status != "RETURNED" {
			return negotiationUnavailable()
		}
		if in.Action == "assign" {
			quote, e := scanRequoteOption(tx.QueryRow(ctx, requoteOptionSelect+` WHERE tenant_id=$1 AND handoff_id=$2 AND id=$3`, tenant, id, in.OptionID))
			if e == pgx.ErrNoRows {
				return apierr.NotFound("SHIPPING_QUOTE_MISSING", "未找到所选报价")
			}
			if e != nil {
				return e
			}
			if e := checkLineAvailable(ctx, tx, tenant, id, quote.ContractItemID); e != nil {
				return e
			}
			if quote.CreatedBy <= 0 {
				return apierr.Invalid("SHIPPING_ASSIGNEE_REQUIRED", "无法确定报价原录入人")
			}
			ok, e := s.quotePermission(ctx, Operator{ID: quote.CreatedBy}, "shipping:schedule:write")
			if e != nil {
				return e
			}
			if !ok {
				return apierr.Invalid("SHIPPING_ASSIGNEE_INVALID", "负责人需要物流办理权限")
			}
			name := quote.CreatedByName
			original, e := json.Marshal(quote)
			if e != nil {
				return e
			}
			cmd, e := tx.Exec(ctx, `INSERT INTO shipping_negotiations(tenant_id,handoff_id,option_id,original,assigned_by,assignee_id,assignee_name,instruction,status,amount,laycan_start,laycan_end,carrier_id,carrier_name,contract_item_id)
            VALUES($1,$2,$3,$4,$5,$6,$7,$8,'ASSIGNED',$9,NULLIF($10,'')::date,NULLIF($11,'')::date,$12,$13,$14) ON CONFLICT DO NOTHING`,
				tenant, id, quote.ID, original, op.ID, quote.CreatedBy, name, strings.TrimSpace(in.Instruction), quote.FreightAmount, quote.LaycanStart, quote.LaycanEnd, quote.ActualCarrierID, quote.ActualCarrierName, quote.ContractItemID)
			if e == nil && cmd.RowsAffected() == 0 {
				return negotiationUnavailable()
			}
			return e
		}
		n, e := scanNegotiation(tx.QueryRow(ctx, negotiationSelect+` WHERE tenant_id=$1 AND handoff_id=$2 AND id=$3`, tenant, id, in.TaskID))
		if e == pgx.ErrNoRows {
			return negotiationUnavailable()
		}
		if e != nil {
			return e
		}
		switch in.Action {
		case "cancel":
			if n.Status != "ASSIGNED" && n.Status != "COMPLETED" {
				return negotiationUnavailable()
			}
			_, e = tx.Exec(ctx, `UPDATE shipping_negotiations SET status='CANCELLED',updated_at=now() WHERE id=$1`, n.ID)
		case "complete":
			if n.AssigneeID != op.ID {
				allowed, err := s.canDelegateNegotiation(ctx, op)
				if err != nil {
					return err
				}
				if !allowed {
					return apierr.Permission("SHIPPING_NEGOTIATION_OWNER", "仅议价负责人或获授权的代办人可以填写结果")
				}
			}
			if n.Status != "ASSIGNED" {
				return negotiationUnavailable()
			}
			amount, e2 := validateCandidateQuote(FinalRequoteInput{FinalForwarderID: n.Original.ForwarderID, FinalForwarderName: n.Original.ForwarderName, FinalCurrency: n.Original.Currency, FinalFreightAmount: in.Amount, LaycanStart: in.LaycanStart, LaycanEnd: in.LaycanEnd})
			if e2 != nil {
				return e2
			}
			if in.CarrierID < 0 || (in.CarrierID > 0) != (strings.TrimSpace(in.CarrierName) != "") {
				return apierr.Invalid("SHIPPING_NEGOTIATION_CARRIER", "请选择有效承运方")
			}
			_, e = tx.Exec(ctx, `UPDATE shipping_negotiations SET status='COMPLETED',amount=$2,laycan_start=$3::date,laycan_end=$4::date,carrier_id=$5,carrier_name=$6,remark=$7,updated_at=now() WHERE id=$1`, n.ID, amount.StringFixed(2), in.LaycanStart, in.LaycanEnd, in.CarrierID, strings.TrimSpace(in.CarrierName), strings.TrimSpace(in.Remark))
		default:
			return apierr.Invalid("SHIPPING_NEGOTIATION_ACTION", "无效的议价操作")
		}
		return e
	})
}
