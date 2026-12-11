package app

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/sgao19/erp-go/pkg/apierr"
	"github.com/shopspring/decimal"
)

const BizTypeShippingRequote = "SHIPPING_REQUOTE"

type FreightLine struct {
	CargoSupplement                *string
	PreviousCargoSupplement        string
	ContractItemID                 int64
	Amount, LaycanStart, LaycanEnd string
}
type FinalRequoteInput struct {
	Lines                                                                                                                                                       []FreightLine
	OptionID, FinalForwarderID, ActualCarrierID                                                                                                                 int64
	LaycanStart, LaycanEnd                                                                                                                                      string
	FinalForwarderName, ActualCarrierName, FinalServiceOption, FinalCurrency, FinalFreightAmount, FinalETD, FinalETA, PaymentTerms, ForwarderContractNo, Remark string
}
type ShippingRequoteOption struct {
	ContractItemID                                          int64
	ID, HandoffID, ForwarderID, ActualCarrierID, CreatedBy  int64
	ForwarderName, ActualCarrierName, ServiceOption         string
	Currency, FreightAmount, ETD, ETA, PaymentTerms, Remark string
	CreatedByName, CreatedAt, UpdatedAt                     string
	LaycanStart, LaycanEnd                                  string
}
type ContractUpload struct {
	Key, URL string
	Expires  int32
}
type ContractHandoff struct {
	OperatorID                                                                                                                                                                                                                                                                                                                  int64
	ContractExpectedArrival                                                                                                                                                                                                                                                                                                     string
	ContractDeliveryDate, ContractIncoterm                                                                                                                                                                                                                                                                                      string
	OriginalFreightAmount, OriginalFreightCurrency, NegotiationAssignee                                                                                                                                                                                                                                                         string
	CanWithdrawDraft, CanWithdrawApproval                                                                                                                                                                                                                                                                                       bool
	InquiryParentID                                                                                                                                                                                                                                                                                                             int64
	NegotiationStatus                                                                                                                                                                                                                                                                                                           string
	NegotiationRemark                                                                                                                                                                                                                                                                                                           string
	SelectedQuoteID, SelectedByID, SelectedAuthorID                                                                                                                                                                                                                                                                             int64
	VisibleQuoteCount                                                                                                                                                                                                                                                                                                           int32
	CompareQuotes, CanOpenOrder                                                                                                                                                                                                                                                                                                 bool
	BatchQuantity                                                                                                                                                                                                                                                                                                               string
	LaycanStart, LaycanEnd                                                                                                                                                                                                                                                                                                      string
	ForwarderContractNoGenerated                                                                                                                                                                                                                                                                                                bool
	PresaleReferencesJSON, AllocationStatus                                                                                                                                                                                                                                                                                     string
	LinkedContractID                                                                                                                                                                                                                                                                                                            int64
	ManualOrderNo                                                                                                                                                                                                                                                                                                               string
	AmountMissing                                                                                                                                                                                                                                                                                                               bool
	ID, ContractID, ContractVersionID, CustomerID, ScheduleID                                                                                                                                                                                                                                                                   int64
	VersionNo, BatchNo                                                                                                                                                                                                                                                                                                          int32
	ContractNo, CustomerName, ShipmentGroupKey, CarrierForwarder, ServiceOptionName                                                                                                                                                                                                                                             string
	CustomerManaged                                                                                                                                                                                                                                                                                                             bool
	SourceSalesRemark                                                                                                                                                                                                                                                                                                           string
	Currency, FreightAmount, ChargeBasis, PortOfLoading, PortOfDischarge, EstimatedDeparture, EstimatedArrival, ValidUntil, Remark, Status, CreatedAt                                                                                                                                                                           string
	FinalForwarderID, ActualCarrierID, ApprovalInstanceID                                                                                                                                                                                                                                                                       int64
	FinalForwarderName, ActualCarrierName, FinalServiceOption, FinalCurrency, FinalFreightAmount, FinalETD, FinalETA, PaymentTerms, ForwarderContractNo, ReturnReason, OperatorName, SignedContractName, SignedContractURL, SignedContractUploadedAt, ContractVerifiedAt, ContractVerifiedByName, PaymentRequestedAt, UpdatedAt string
	SignedContractKey                                                                                                                                                                                                                                                                                                           string
	CargoItems                                                                                                                                                                                                                                                                                                                  []ContractShippingCargoItem
}
type ContractShippingCargoItem struct {
	CargoSupplement                                                    string
	QuoteClosed                                                        bool
	DraftHandoffID                                                     int64
	ID, ContractItemID                                                 int64
	LineNo                                                             int32
	ProductCode, ProductName, Specification, Quantity, UomCode, Remark string
}

const handoffSelect = `SELECT coalesce((SELECT to_char(m.contract_expected_arrival,'YYYY-MM-DD HH24:MI') FROM manual_shipping_orders m WHERE m.tenant_id=contract_shipping_handoffs.tenant_id AND m.handoff_id=contract_shipping_handoffs.id),''),contract_delivery_date,contract_incoterm,presale_references_json,allocation_status,id,contract_id,contract_no,contract_version_id,version_no,customer_id,customer_name,batch_no,shipment_group_key,carrier_forwarder,service_option_name,customer_managed,currency,freight_amount::text,charge_basis,port_of_loading,port_of_discharge,coalesce(estimated_departure::text,''),coalesce(estimated_arrival::text,''),coalesce(valid_until::text,''),remark,source_sales_remark,status,coalesce(schedule_id,0),created_at::text,final_forwarder_id,final_forwarder_name,actual_carrier_id,actual_carrier_name,final_service_option,final_currency,final_freight_amount::text,coalesce(final_etd::text,''),coalesce(final_eta::text,''),payment_terms,forwarder_contract_no,coalesce(approval_instance_id,0),return_reason,operator_name,signed_contract_key,signed_contract_name,coalesce(signed_contract_uploaded_at::text,''),coalesce(contract_verified_at::text,''),contract_verified_by_name,coalesce(payment_requested_at::text,''),updated_at::text,coalesce((SELECT m.order_no FROM manual_shipping_orders m WHERE m.tenant_id=contract_shipping_handoffs.tenant_id AND m.handoff_id=contract_shipping_handoffs.id),''),coalesce((SELECT m.amount_missing FROM manual_shipping_orders m WHERE m.tenant_id=contract_shipping_handoffs.tenant_id AND m.handoff_id=contract_shipping_handoffs.id),false),coalesce((SELECT m.linked_contract_id FROM manual_shipping_orders m WHERE m.tenant_id=contract_shipping_handoffs.tenant_id AND m.handoff_id=contract_shipping_handoffs.id),0),forwarder_contract_no_generated,coalesce(laycan_start::text,''),coalesce(laycan_end::text,''),coalesce(selected_quote_id,0),coalesce(quote_selected_by,0),
 coalesce((SELECT o.created_by FROM shipping_execution_requote_options o WHERE o.tenant_id=contract_shipping_handoffs.tenant_id AND o.handoff_id=coalesce(contract_shipping_handoffs.inquiry_parent_id,contract_shipping_handoffs.id) AND o.id=contract_shipping_handoffs.selected_quote_id),0),negotiation_remark,coalesce(inquiry_parent_id,0),operator_id FROM contract_shipping_handoffs`

func scanHandoff(row pgx.Row) (ContractHandoff, error) {
	var v ContractHandoff
	err := row.Scan(&v.ContractExpectedArrival, &v.ContractDeliveryDate, &v.ContractIncoterm, &v.PresaleReferencesJSON, &v.AllocationStatus, &v.ID, &v.ContractID, &v.ContractNo, &v.ContractVersionID, &v.VersionNo, &v.CustomerID, &v.CustomerName, &v.BatchNo, &v.ShipmentGroupKey, &v.CarrierForwarder, &v.ServiceOptionName, &v.CustomerManaged, &v.Currency, &v.FreightAmount, &v.ChargeBasis, &v.PortOfLoading, &v.PortOfDischarge, &v.EstimatedDeparture, &v.EstimatedArrival, &v.ValidUntil, &v.Remark, &v.SourceSalesRemark, &v.Status, &v.ScheduleID, &v.CreatedAt, &v.FinalForwarderID, &v.FinalForwarderName, &v.ActualCarrierID, &v.ActualCarrierName, &v.FinalServiceOption, &v.FinalCurrency, &v.FinalFreightAmount, &v.FinalETD, &v.FinalETA, &v.PaymentTerms, &v.ForwarderContractNo, &v.ApprovalInstanceID, &v.ReturnReason, &v.OperatorName, &v.SignedContractKey, &v.SignedContractName, &v.SignedContractUploadedAt, &v.ContractVerifiedAt, &v.ContractVerifiedByName, &v.PaymentRequestedAt, &v.UpdatedAt, &v.ManualOrderNo, &v.AmountMissing, &v.LinkedContractID, &v.ForwarderContractNoGenerated, &v.LaycanStart, &v.LaycanEnd, &v.SelectedQuoteID, &v.SelectedByID, &v.SelectedAuthorID, &v.NegotiationRemark, &v.InquiryParentID, &v.OperatorID)
	return v, err
}
func (s *Service) GetContractHandoff(ctx context.Context, tenantID, id int64) (ContractHandoff, error) {
	v, err := scanHandoff(s.pool.QueryRow(ctx, handoffSelect+` WHERE tenant_id=$1 AND id=$2`, tenantID, id))
	if err == pgx.ErrNoRows {
		return v, apierr.NotFound("SHIPPING_HANDOFF_NOT_FOUND", "正式船期任务不存在")
	}
	if err == nil && v.SignedContractKey != "" && s.files != nil {
		v.SignedContractURL, _ = s.files.PresignDownload(ctx, v.SignedContractKey, v.SignedContractName)
	}
	if err == nil {
		rows, cargoErr := s.pool.Query(ctx, `SELECT id,contract_item_id,line_no,product_code,product_name,specification,quantity::text,uom_code,remark,coalesce((SELECT supplement FROM shipping_cargo_descriptions d WHERE d.handoff_id=c.handoff_id AND d.tenant_id=c.tenant_id AND d.contract_item_id=c.contract_item_id),'') FROM contract_shipping_handoff_cargo c WHERE tenant_id=$1 AND handoff_id=$2 ORDER BY line_no,id`, tenantID, id)
		if cargoErr != nil {
			return v, cargoErr
		}
		defer rows.Close()
		for rows.Next() {
			var item ContractShippingCargoItem
			if cargoErr = rows.Scan(&item.ID, &item.ContractItemID, &item.LineNo, &item.ProductCode, &item.ProductName, &item.Specification, &item.Quantity, &item.UomCode, &item.Remark, &item.CargoSupplement); cargoErr != nil {
				return v, cargoErr
			}
			v.CargoItems = append(v.CargoItems, item)
		}
		if cargoErr = rows.Err(); cargoErr != nil {
			return v, cargoErr
		}
	}
	return v, err
}
func (s *Service) ListD4ContractHandoffs(ctx context.Context, tenantID int64, status string) ([]ContractHandoff, error) {
	rows, err := s.pool.Query(ctx, handoffSelect+` WHERE tenant_id=$1 AND ($2='' OR status=$2) ORDER BY CASE status WHEN 'WAITING_REQUOTE' THEN 0 WHEN 'RETURNED' THEN 1 WHEN 'PENDING_APPROVAL' THEN 2 ELSE 3 END,updated_at DESC,id DESC`, tenantID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ContractHandoff
	for rows.Next() {
		v, e := scanHandoff(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func validD4Date(v string) bool {
	if strings.TrimSpace(v) == "" {
		return false
	}
	_, e := time.Parse("2006-01-02", v)
	return e == nil
}
func validateFinalRequote(in FinalRequoteInput) (decimal.Decimal, error) {
	amount, err := decimal.NewFromString(strings.TrimSpace(in.FinalFreightAmount))
	if err != nil || !amount.IsPositive() {
		return decimal.Zero, apierr.Invalid("SHIPPING_FINAL_AMOUNT", "请填写有效的最终物流费用")
	}
	if in.FinalForwarderID == 0 || strings.TrimSpace(in.FinalForwarderName) == "" || strings.TrimSpace(in.FinalCurrency) == "" {
		return decimal.Zero, apierr.Invalid("SHIPPING_FINAL_TERMS_REQUIRED", "请填写货代和币种")
	}
	return amount, nil
}
func scanRequoteOption(row pgx.Row) (ShippingRequoteOption, error) {
	var v ShippingRequoteOption
	err := row.Scan(&v.ID, &v.HandoffID, &v.ForwarderID, &v.ForwarderName, &v.ActualCarrierID, &v.ActualCarrierName,
		&v.ServiceOption, &v.Currency, &v.FreightAmount, &v.ETD, &v.ETA, &v.PaymentTerms, &v.Remark,
		&v.CreatedBy, &v.CreatedByName, &v.CreatedAt, &v.UpdatedAt, &v.LaycanStart, &v.LaycanEnd, &v.ContractItemID)
	return v, err
}

// Keep the comparison list readable if a later deployment stores candidates
// without preliminary ETD/ETA and the service is rolled back to this version.
const requoteOptionSelect = `SELECT id,handoff_id,forwarder_id,forwarder_name,actual_carrier_id,actual_carrier_name,
	service_option,currency,freight_amount::text,coalesce(etd::text,''),coalesce(eta::text,''),payment_terms,remark,
	created_by,created_by_name,created_at::text,updated_at::text,coalesce(laycan_start::text,''),coalesce(laycan_end::text,''),contract_item_id FROM shipping_execution_requote_options`

func (s *Service) ListShippingRequoteOptions(ctx context.Context, tenantID, handoffID int64, op Operator) ([]ShippingRequoteOption, error) {
	all, err := s.allExecutionQuotes(ctx, op)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, requoteOptionSelect+` WHERE tenant_id=$1 AND handoff_id=$2 AND ($3 OR (created_by=$4 AND $4>0)) ORDER BY updated_at DESC,id DESC`, tenantID, handoffID, all, op.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ShippingRequoteOption{}
	for rows.Next() {
		v, e := scanRequoteOption(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func validateLaycan(start, end string) error {
	if !validD4Date(start) || !validD4Date(end) || start > end {
		return apierr.Invalid("SHIPPING_LAYCAN_INVALID", "请选择有效的受载期，结束日期不能早于开始日期")
	}
	return nil
}

// Candidate quotes use Laycan; schedule dates and payment terms belong to later stages.
func validateCandidateQuote(in FinalRequoteInput) (decimal.Decimal, error) {
	if in.FinalForwarderID <= 0 || strings.TrimSpace(in.FinalForwarderName) == "" {
		return decimal.Zero, apierr.Invalid("SHIPPING_QUOTE_FORWARDER", "请选择签约货代")
	}
	currency := strings.ToUpper(strings.TrimSpace(in.FinalCurrency))
	if len(currency) != 3 || strings.Trim(currency, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
		return decimal.Zero, apierr.Invalid("SHIPPING_QUOTE_CURRENCY", "请选择有效的币种")
	}
	amount, err := validateFinalRequote(in)
	if err != nil {
		return decimal.Zero, err
	}
	if amount.Exponent() < -2 || amount.GreaterThanOrEqual(decimal.New(1, 16)) {
		return decimal.Zero, apierr.Invalid("SHIPPING_FINAL_AMOUNT", "物流费用整数最多16位，小数最多2位")
	}
	if in.LaycanStart == "" || in.LaycanEnd == "" {
		return decimal.Zero, apierr.Invalid("SHIPPING_LAYCAN_INVALID", "请选择受载期开始和结束日期")
	}
	return amount, validateLaycan(in.LaycanStart, in.LaycanEnd)
}

func (s *Service) SaveFinalRequoteDraft(ctx context.Context, tenantID, id int64, in FinalRequoteInput, op Operator) (ContractHandoff, error) {
	if err := s.checkHandoffExecution(ctx, tenantID, id); err != nil {
		return ContractHandoff{}, err
	}
	lines := in.Lines
	legacy := len(lines) == 0
	if legacy {
		lines = []FreightLine{{Amount: in.FinalFreightAmount, LaycanStart: in.LaycanStart, LaycanEnd: in.LaycanEnd}}
	}
	if in.OptionID != 0 && len(lines) != 1 {
		return ContractHandoff{}, apierr.Invalid("SHIPPING_QUOTE_LINE_INVALID", "编辑报价时请选择一条规格")
	}
	var admin bool
	var err error
	if in.OptionID != 0 {
		admin, err = s.CanManageOthersQuotes(ctx, op)
		if err != nil {
			return ContractHandoff{}, err
		}
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var lockedID int64
		e := tx.QueryRow(ctx, `SELECT id FROM contract_shipping_handoffs WHERE tenant_id=$1 AND id=$2 AND inquiry_parent_id IS NULL AND status IN ('WAITING_REQUOTE','RETURNED') FOR UPDATE`, tenantID, id).Scan(&lockedID)
		if e == pgx.ErrNoRows {
			return apierr.Conflict("SHIPPING_REQUOTE_NOT_EDITABLE", "当前任务不能保存候选物流方案")
		}
		if e != nil {
			return e
		}
		seen := map[int64]bool{}
		for _, line := range lines {
			if seen[line.ContractItemID] || (!legacy && line.ContractItemID <= 0) {
				return apierr.Invalid("SHIPPING_QUOTE_LINE_INVALID", "请选择有效的产品规格")
			}
			seen[line.ContractItemID] = true
			if err := checkLineAvailable(ctx, tx, tenantID, id, line.ContractItemID); err != nil {
				return err
			}
			in.FinalFreightAmount, in.LaycanStart, in.LaycanEnd = line.Amount, line.LaycanStart, line.LaycanEnd
			amount, err := validateCandidateQuote(in)
			if err != nil {
				return err
			}
			if line.CargoSupplement != nil && !legacy {
				var current string
				if err := tx.QueryRow(ctx, `SELECT coalesce((SELECT supplement FROM shipping_cargo_descriptions WHERE tenant_id=$1 AND handoff_id=$2 AND contract_item_id=$3),'')`, tenantID, id, line.ContractItemID).Scan(&current); err != nil {
					return err
				}
				next := strings.TrimSpace(*line.CargoSupplement)
				if current != next && current != line.PreviousCargoSupplement {
					return apierr.Conflict("SHIPPING_CARGO_CHANGED", "货物描述已更新，请刷新后再保存")
				}
				if _, err := tx.Exec(ctx, `INSERT INTO shipping_cargo_descriptions(tenant_id,handoff_id,contract_item_id,supplement) VALUES($1,$2,$3,$4) ON CONFLICT(tenant_id,handoff_id,contract_item_id) DO UPDATE SET supplement=excluded.supplement`, tenantID, id, line.ContractItemID, next); err != nil {
					return err
				}
			}
			if in.OptionID == 0 {
				_, e = tx.Exec(ctx, `INSERT INTO shipping_execution_requote_options
				(tenant_id,handoff_id,forwarder_id,forwarder_name,actual_carrier_id,actual_carrier_name,service_option,currency,freight_amount,laycan_start,laycan_end,remark,created_by,created_by_name,contract_item_id)
				VALUES($1,$2,$3,$4,$5,$6,$7,upper($8),$9::numeric,$10::date,$11::date,$12,$13,$14,$15)`, tenantID, id, in.FinalForwarderID, strings.TrimSpace(in.FinalForwarderName), in.ActualCarrierID, strings.TrimSpace(in.ActualCarrierName), strings.TrimSpace(in.FinalServiceOption), strings.TrimSpace(in.FinalCurrency), amount.StringFixed(2), in.LaycanStart, in.LaycanEnd, strings.TrimSpace(in.Remark), op.ID, op.Name, line.ContractItemID)
				if e != nil {
					return e
				}
				continue
			}
			cmd, e := tx.Exec(ctx, `UPDATE shipping_execution_requote_options SET forwarder_id=$4,forwarder_name=$5,actual_carrier_id=$6,actual_carrier_name=$7,service_option=$8,currency=upper($9),freight_amount=$10::numeric,laycan_start=$11::date,laycan_end=$12::date,remark=$13,updated_at=now() WHERE tenant_id=$1 AND handoff_id=$2 AND id=$3 AND (created_by=$14 OR $16) AND $14>0 AND contract_item_id=$15
 AND NOT EXISTS (SELECT 1 FROM shipping_negotiations n WHERE n.tenant_id=$1 AND n.handoff_id=$2 AND n.contract_item_id=$15 AND n.status IN ('ASSIGNED','COMPLETED'))`, tenantID, id, in.OptionID, in.FinalForwarderID, strings.TrimSpace(in.FinalForwarderName), in.ActualCarrierID, strings.TrimSpace(in.ActualCarrierName), strings.TrimSpace(in.FinalServiceOption), strings.TrimSpace(in.FinalCurrency), amount.StringFixed(2), in.LaycanStart, in.LaycanEnd, strings.TrimSpace(in.Remark), op.ID, line.ContractItemID, admin)
			if e != nil {
				return e
			}
			if cmd.RowsAffected() == 0 {
				return apierr.NotFound("SHIPPING_REQUOTE_OPTION_NOT_FOUND", "候选物流方案不存在")
			}
		}
		return nil
	})
	if err != nil {
		return ContractHandoff{}, err
	}
	return s.ReadHandoff(ctx, tenantID, id, true, op)
}
func (s *Service) DeleteShippingRequoteOption(ctx context.Context, tenantID, handoffID, optionID int64, op Operator) error {
	admin, err := s.CanManageOthersQuotes(ctx, op)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var status string
		err := tx.QueryRow(ctx, `SELECT status FROM contract_shipping_handoffs WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, tenantID, handoffID).Scan(&status)
		if err != nil && err != pgx.ErrNoRows {
			return err
		}
		if status == "WAITING_REQUOTE" || status == "RETURNED" {
			cmd, err := tx.Exec(ctx, `DELETE FROM shipping_execution_requote_options o
    WHERE tenant_id=$1 AND handoff_id=$2 AND id=$3 AND (created_by=$4 OR $5) AND $4>0
    AND NOT EXISTS(SELECT 1 FROM shipping_negotiations n WHERE n.tenant_id=$1 AND n.handoff_id=$2 AND (n.option_id=$3 AND n.status<>'CANCELLED' OR n.contract_item_id=o.contract_item_id AND n.status IN ('ASSIGNED','COMPLETED')))
    AND NOT EXISTS(SELECT 1 FROM contract_shipping_handoffs h WHERE h.tenant_id=$1 AND h.inquiry_parent_id=$2 AND h.inquiry_item_id=o.contract_item_id AND h.status<>'RETURNED')`, tenantID, handoffID, optionID, op.ID, admin)
			if err != nil {
				return err
			}
			if cmd.RowsAffected() == 1 {
				return nil
			}
		}
		return apierr.NotFound("SHIPPING_REQUOTE_OPTION_NOT_FOUND", "候选物流方案不存在或当前不可删除")
	})
}
func (s *Service) SelectFinalRequoteDraft(ctx context.Context, tenantID, id, optionID, taskID int64, op Operator) (ContractHandoff, error) {
	return s.generateNegotiatedDraft(ctx, tenantID, id, optionID, taskID, op, nil)
}

func (s *Service) generateNegotiatedDraft(ctx context.Context, tenantID, id, optionID, taskID int64, op Operator, details *NegotiationTerms) (ContractHandoff, error) {
	if err := s.checkHandoffExecution(ctx, tenantID, id); err != nil {
		return ContractHandoff{}, err
	}
	manager, err := s.canAssignNegotiation(ctx, op)
	if err != nil {
		return ContractHandoff{}, err
	}
	draftID := id
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var status string
		var selected int64
		err := tx.QueryRow(ctx, `SELECT status,coalesce(selected_quote_id,0) FROM contract_shipping_handoffs WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, tenantID, id).Scan(&status, &selected)
		if err != nil {
			return err
		}
		n, err := scanNegotiation(tx.QueryRow(ctx, negotiationSelect+` WHERE tenant_id=$1 AND handoff_id=$2 AND id=$3`, tenantID, id, taskID))
		if err == pgx.ErrNoRows {
			return negotiationUnavailable()
		}
		if err != nil {
			return err
		}
		if !manager && n.AssigneeID != op.ID {
			allowed, err := s.canDelegateNegotiation(ctx, op)
			if err != nil {
				return err
			}
			if !allowed {
				return apierr.Permission("SHIPPING_NEGOTIATION_DENIED", "无权使用该议价结果")
			}
		}
		if n.Original.ID != optionID {
			return apierr.Permission("SHIPPING_NEGOTIATION_DENIED", "无权使用该议价结果")
		}
		if n.Status == "GENERATED" && n.DraftID > 0 {
			draftID = n.DraftID
			return nil
		}
		if n.Status == "GENERATED" && status == "DRAFT" && selected == optionID {
			return nil
		}
		pendingConfirmation := details != nil && n.Status == "ASSIGNED"
		if (!pendingConfirmation && n.Status != "COMPLETED") || (status != "WAITING_REQUOTE" && status != "RETURNED") {
			return negotiationUnavailable()
		}
		if details != nil {
			amount, err := validateFinalRequote(FinalRequoteInput{FinalForwarderID: n.Original.ForwarderID, FinalForwarderName: n.Original.ForwarderName, FinalCurrency: n.Original.Currency, FinalFreightAmount: details.Amount})
			if err != nil || !amount.Equal(amount.Round(2)) {
				return apierr.Invalid("SHIPPING_FINAL_AMOUNT", "议定运费须大于零且最多两位小数")
			}
			previous, err := decimal.NewFromString(n.Amount)
			if err != nil {
				return err
			}
			if n.AssigneeID != op.ID && (pendingConfirmation || !amount.Equal(previous)) {
				allowed, err := s.canDelegateNegotiation(ctx, op)
				if err != nil {
					return err
				}
				if !allowed {
					return apierr.Permission("SHIPPING_NEGOTIATION_OWNER", "无权代办该规格议价")
				}
			}
			n.Amount, n.Remark = amount.StringFixed(2), strings.TrimSpace(details.Remark)
		}
		option := n.Original
		if option.ContractItemID != 0 {
			draftID, err = lineDraft(ctx, tx, tenantID, id, option.ContractItemID)
			if err != nil {
				return err
			}
		}
		option.FreightAmount = n.Amount
		option.LaycanStart, option.LaycanEnd = n.LaycanStart, n.LaycanEnd
		option.ActualCarrierID, option.ActualCarrierName = n.CarrierID, n.CarrierName
		amount, err := validateFinalRequote(FinalRequoteInput{FinalForwarderID: option.ForwarderID, FinalForwarderName: option.ForwarderName, FinalCurrency: option.Currency, FinalFreightAmount: option.FreightAmount})
		if err != nil {
			return err
		}
		// Preserve historical selections without treating their ETD/ETA as Laycan.
		etd, eta, payment := option.ETD, option.ETA, option.PaymentTerms
		if option.LaycanStart != "" {
			etd, eta, payment = "", "", ""
		}
		_, err = tx.Exec(ctx, `UPDATE contract_shipping_handoffs SET final_forwarder_id=$3,final_forwarder_name=$4,actual_carrier_id=$5,actual_carrier_name=$6,final_service_option=$7,final_currency=upper($8),final_freight_amount=$9::numeric,final_etd=NULLIF($10,'')::date,final_eta=NULLIF($11,'')::date,payment_terms=$12,forwarder_contract_no='',forwarder_contract_no_generated=false,remark=$13,approval_instance_id=0,selected_quote_id=$18,quote_selected_by=$19,negotiation_remark=$20,status='DRAFT',return_reason='',operator_id=$14,operator_name=$15,laycan_start=NULLIF($16,'')::date,laycan_end=NULLIF($17,'')::date,updated_at=now() WHERE tenant_id=$1 AND id=$2 AND status IN ('WAITING_REQUOTE','RETURNED')`, tenantID, draftID, option.ForwarderID, strings.TrimSpace(option.ForwarderName), option.ActualCarrierID, strings.TrimSpace(option.ActualCarrierName), strings.TrimSpace(option.ServiceOption), strings.TrimSpace(option.Currency), amount.StringFixed(2), etd, eta, strings.TrimSpace(payment), strings.TrimSpace(option.Remark), op.ID, op.Name, option.LaycanStart, option.LaycanEnd, option.ID, n.AssignedBy, n.Remark)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE shipping_negotiations SET status='GENERATED',draft_handoff_id=$2,amount=$3::numeric,remark=$4,updated_at=now() WHERE id=$1`, taskID, draftID, n.Amount, n.Remark)
		return err
	})
	if err != nil {
		return ContractHandoff{}, err
	}
	h, err := s.GetContractHandoff(ctx, tenantID, draftID)
	if err != nil {
		return ContractHandoff{}, err
	}
	if !selectedParticipant(h, op) {
		return inquiryDemand(h), nil
	}
	return h, nil
}
func (s *Service) SubmitFinalRequote(ctx context.Context, tenantID, id int64, in FinalRequoteInput, op Operator) (ContractHandoff, error) {
	if err := s.checkHandoffExecution(ctx, tenantID, id); err != nil {
		return ContractHandoff{}, err
	}
	if s.approvals == nil {
		return ContractHandoff{}, apierr.Conflict("SHIPPING_APPROVAL_UNAVAILABLE", "审批服务未配置")
	}
	v, err := s.GetContractHandoff(ctx, tenantID, id)
	if err != nil {
		return v, err
	}
	if v.Status != "DRAFT" {
		return v, apierr.Conflict("SHIPPING_REQUOTE_NOT_DRAFT", "请先在实单物流询价中选择方案并提交到草稿")
	}
	in = FinalRequoteInput{FinalForwarderID: v.FinalForwarderID, FinalForwarderName: v.FinalForwarderName, ActualCarrierID: v.ActualCarrierID, ActualCarrierName: v.ActualCarrierName, FinalServiceOption: v.FinalServiceOption, FinalCurrency: v.FinalCurrency, FinalFreightAmount: v.FinalFreightAmount, FinalETD: v.FinalETD, FinalETA: v.FinalETA, PaymentTerms: v.PaymentTerms, Remark: v.Remark}
	amount, err := validateFinalRequote(in)
	if err != nil {
		return ContractHandoff{}, err
	}
	fields := map[string]string{"contract": v.ContractNo, "forwarder": in.FinalForwarderName, "carrier": in.ActualCarrierName, "amount": amount.StringFixed(2) + " " + strings.ToUpper(in.FinalCurrency)}
	if v.LaycanStart != "" {
		fields["laycan"] = v.LaycanStart + " ~ " + v.LaycanEnd
	} else {
		// Existing drafts and historical orders may still carry these values.
		fields["etd"], fields["payment_terms"] = in.FinalETD, in.PaymentTerms
	}
	summary, _ := json.Marshal(fields)
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var locked int64
		err := tx.QueryRow(ctx, `SELECT id FROM contract_shipping_handoffs WHERE tenant_id=$1 AND id=$2 AND status='DRAFT' AND updated_at::text=$3 FOR UPDATE`, tenantID, id, v.UpdatedAt).Scan(&locked)
		if err == pgx.ErrNoRows {
			return negotiationUnavailable()
		}
		if err != nil {
			return err
		}
		instance, err := s.approvals.Submit(ctx, ApprovalSubmission{BizType: BizTypeShippingRequote, BizID: id, BizNo: v.ContractNo, Summary: string(summary), SubmitterID: op.ID, SubmitterName: op.Name, Amount: amount.StringFixed(2)})
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE contract_shipping_handoffs SET approval_instance_id=$3,status='PENDING_APPROVAL',return_reason='',operator_id=$4,operator_name=$5,updated_at=now() WHERE tenant_id=$1 AND id=$2 AND status='DRAFT'`, tenantID, id, instance, op.ID, op.Name)
		return err
	})
	if err != nil {
		return v, err
	}
	return s.GetContractHandoff(ctx, tenantID, id)
}
func (s *Service) ApplyRequoteApproval(ctx context.Context, tenantID, id, instance int64, result, comment string, claim EventClaim) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if claim != nil {
			if err := claim(ctx, tx); err != nil {
				return err
			}
		}
		if result != "APPROVED" && result != "REJECTED" && result != "RETURNED" {
			return nil
		}
		// Serialize with submission and withdrawal. A replay for a completed or
		// superseded approval cannot change the current order.
		var currentStatus string
		var currentInstance int64
		err := tx.QueryRow(ctx, `SELECT status,coalesce(approval_instance_id,0)
			FROM contract_shipping_handoffs WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, tenantID, id).Scan(&currentStatus, &currentInstance)
		if err == pgx.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		if currentStatus != "PENDING_APPROVAL" || currentInstance != instance {
			return nil
		}
		status := "DRAFT"
		reason := strings.TrimSpace(comment)
		if result == "APPROVED" {
			status = "APPROVED"
		} else if reason == "" {
			reason = "物流实单审批未通过"
		}
		_, err = tx.Exec(ctx, `UPDATE contract_shipping_handoffs SET status=$3,return_reason=$4,updated_at=now() WHERE tenant_id=$1 AND id=$2`, tenantID, id, status, reason)
		return err
	})
}
func shippingContractPrefix(tenantID, id int64) string {
	return fmt.Sprintf("d4-contracts/shipping/%d/%d/", tenantID, id)
}
func (s *Service) PresignShippingContract(ctx context.Context, tenantID, id int64, fileName string) (ContractUpload, error) {
	if s.files == nil {
		return ContractUpload{}, apierr.Conflict("SHIPPING_FILES_UNAVAILABLE", "文件存储未配置")
	}
	if _, err := s.GetContractHandoff(ctx, tenantID, id); err != nil {
		return ContractUpload{}, err
	}
	name := strings.TrimSpace(path.Base(strings.ReplaceAll(fileName, "\\", "/")))
	if name == "" || name == "." {
		return ContractUpload{}, apierr.Invalid("SHIPPING_CONTRACT_FILE_REQUIRED", "请选择签署合同文件")
	}
	key := fmt.Sprintf("%s%d-%s", shippingContractPrefix(tenantID, id), time.Now().UnixNano(), name)
	url, expires, err := s.files.PresignPut(ctx, key)
	return ContractUpload{key, url, expires}, err
}
func (s *Service) SaveShippingContract(ctx context.Context, tenantID, id int64, key, name, contractNo string) (ContractHandoff, error) {
	if err := s.checkHandoffExecution(ctx, tenantID, id); err != nil {
		return ContractHandoff{}, err
	}
	key, name, contractNo = strings.TrimSpace(key), strings.TrimSpace(name), strings.TrimSpace(contractNo)
	if key == "" || name == "" || !strings.HasPrefix(key, shippingContractPrefix(tenantID, id)) {
		return ContractHandoff{}, apierr.Invalid("SHIPPING_CONTRACT_FILE_MISMATCH", "合同文件与正式船期任务不匹配")
	}
	if _, _, err := s.files.Stat(ctx, key); err != nil {
		return ContractHandoff{}, apierr.Invalid("SHIPPING_CONTRACT_FILE_MISSING", "上传的合同文件不存在")
	}
	cmd, err := s.pool.Exec(ctx, `UPDATE contract_shipping_handoffs SET signed_contract_key=$3,signed_contract_name=$4,forwarder_contract_no=CASE WHEN $5::text<>'' THEN $5 WHEN forwarder_contract_no<>'' THEN forwarder_contract_no ELSE (SELECT 'LC-'||to_char(now(),'YYYYMM')||'-'||lpad(n::text,greatest(6,length(n::text)),'0') FROM (SELECT nextval('logistics_contract_number_seq') AS n) seq) END,forwarder_contract_no_generated=CASE WHEN $5::text<>'' AND $5 IS DISTINCT FROM forwarder_contract_no THEN false WHEN forwarder_contract_no<>'' THEN forwarder_contract_no_generated ELSE true END,signed_contract_uploaded_at=now(),contract_verified_at=null,contract_verified_by=0,contract_verified_by_name='',payment_requested_at=null,status='CONTRACT_UPLOADED',updated_at=now() WHERE tenant_id=$1 AND id=$2 AND status IN ('APPROVED','CONTRACT_UPLOADED')`, tenantID, id, key, name, contractNo)
	if err != nil {
		return ContractHandoff{}, err
	}
	if cmd.RowsAffected() == 0 {
		return ContractHandoff{}, apierr.Conflict("SHIPPING_CONTRACT_NOT_EDITABLE", "物流方案批准后才能上传货代合同")
	}
	return s.GetContractHandoff(ctx, tenantID, id)
}
func (s *Service) VerifyShippingContract(ctx context.Context, tenantID, id int64, op Operator) (ContractHandoff, error) {
	cmd, err := s.pool.Exec(ctx, `UPDATE contract_shipping_handoffs SET contract_verified_at=coalesce(contract_verified_at,now()),contract_verified_by=CASE WHEN contract_verified_at IS NULL THEN $3 ELSE contract_verified_by END,contract_verified_by_name=CASE WHEN contract_verified_at IS NULL THEN $4 ELSE contract_verified_by_name END,payment_requested_at=coalesce(payment_requested_at,now()),status=CASE WHEN status='SCHEDULED' THEN status ELSE 'PAYMENT_REQUESTED' END,updated_at=now() WHERE tenant_id=$1 AND id=$2 AND status IN ('CONTRACT_UPLOADED','PAYMENT_REQUESTED','SCHEDULED') AND signed_contract_key<>''`, tenantID, id, op.ID, op.Name)
	if err != nil {
		return ContractHandoff{}, err
	}
	if cmd.RowsAffected() == 0 {
		return ContractHandoff{}, apierr.Conflict("SHIPPING_CONTRACT_NOT_VERIFIABLE", "请先上传当前货代双方签署的合同")
	}
	return s.GetContractHandoff(ctx, tenantID, id)
}
func (s *Service) MarkShippingPaymentRequested(ctx context.Context, tenantID, id int64) (ContractHandoff, error) {
	cmd, err := s.pool.Exec(ctx, `UPDATE contract_shipping_handoffs SET payment_requested_at=now(),status='PAYMENT_REQUESTED',updated_at=now() WHERE tenant_id=$1 AND id=$2 AND status='CONTRACT_VERIFIED'`, tenantID, id)
	if err != nil {
		return ContractHandoff{}, err
	}
	if cmd.RowsAffected() == 0 {
		return ContractHandoff{}, apierr.Conflict("SHIPPING_PAYMENT_NOT_READY", "货代合同经财务上级或老板核验后才能申请付款")
	}
	return s.GetContractHandoff(ctx, tenantID, id)
}
