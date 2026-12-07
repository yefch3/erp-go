package app

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"github.com/sgao19/erp-go/pkg/apierr"
	"github.com/sgao19/erp-go/pkg/pgdb"
)

type ExecutionSupplierQuote struct {
	FactoryContractNo, SpecificationRemark          string
	ID, RequirementID, SupplierID, CreatedByID      int64
	SupplierCode, SupplierName, Currency, UnitPrice string
	ExpectedDate, PaymentTerms, ValidUntil, Remark  string
	CreatedByName, CreatedAt, UpdatedAt             string
	Selected                                        bool
	SelectedByID                                    int64
	SelectedByName, SelectedAt                      string
	QuoteCategory, Incoterm, CalculatedUnitPrice    string
	CalculationInput, CalculatedAt                  string
	CalculatedByID                                  int64
	CalculatedByName                                string
}

type SaveExecutionSupplierQuoteInput struct {
	FactoryContractNo, SpecificationRemark                              string
	ID, RequirementID, SupplierID                                       int64
	Currency, UnitPrice, ExpectedDate, PaymentTerms, ValidUntil, Remark string
	QuoteCategory, Incoterm, CalculatedUnitPrice, CalculationInput      string
}

func (s *Service) ListExecutionSupplierQuotes(ctx context.Context, tenantID, requirementID int64) ([]ExecutionSupplierQuote, error) {
	rows, err := s.pool.Query(ctx, `SELECT id,requirement_id,supplier_id,supplier_code,supplier_name,currency,unit_price::text,
		coalesce(expected_date::text,''),payment_terms,coalesce(valid_until::text,''),remark,factory_contract_no,specification_remark,created_by_id,created_by_name,
		created_at::text,updated_at::text,selected,selected_by_id,selected_by_name,coalesce(selected_at::text,''),quote_category,incoterm,
		coalesce(calculated_unit_price::text,''),calculation_input::text,coalesce(calculated_at::text,''),calculated_by_id,calculated_by_name FROM purchase_execution_supplier_quotes
		WHERE tenant_id=$1 AND requirement_id=$2 ORDER BY updated_at DESC,id DESC`, tenantID, requirementID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ExecutionSupplierQuote{}
	for rows.Next() {
		var q ExecutionSupplierQuote
		if err := rows.Scan(&q.ID, &q.RequirementID, &q.SupplierID, &q.SupplierCode, &q.SupplierName, &q.Currency, &q.UnitPrice,
			&q.ExpectedDate, &q.PaymentTerms, &q.ValidUntil, &q.Remark, &q.FactoryContractNo, &q.SpecificationRemark, &q.CreatedByID, &q.CreatedByName, &q.CreatedAt, &q.UpdatedAt,
			&q.Selected, &q.SelectedByID, &q.SelectedByName, &q.SelectedAt, &q.QuoteCategory, &q.Incoterm, &q.CalculatedUnitPrice, &q.CalculationInput, &q.CalculatedAt, &q.CalculatedByID, &q.CalculatedByName); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

func (s *Service) SelectExecutionSupplierQuote(ctx context.Context, tenantID, requirementID, quoteID int64, op Operator) (ExecutionSupplierQuote, error) {
	if requirementID == 0 || quoteID == 0 {
		return ExecutionSupplierQuote{}, apierr.Invalid("EXECUTION_QUOTE_SELECTION_REQUIRED", "请选择最终工厂报价")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ExecutionSupplierQuote{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var eligible bool
	if err := tx.QueryRow(ctx, `SELECT `+executionRFQOpenSQL+`
		FROM purchase_requirements r WHERE r.tenant_id=$1 AND r.id=$2 FOR UPDATE`, tenantID, requirementID).Scan(&eligible); err == pgx.ErrNoRows {
		return ExecutionSupplierQuote{}, apierr.NotFound("REQUIREMENT_NOT_FOUND", "采购需求不存在")
	} else if err != nil {
		return ExecutionSupplierQuote{}, err
	}
	if !eligible {
		return ExecutionSupplierQuote{}, apierr.Conflict("EXECUTION_QUOTE_REQUIREMENT_STATE", "当前采购需求不能再选择实单报价")
	}
	var alreadySelected bool
	if err := tx.QueryRow(ctx, `SELECT selected FROM purchase_execution_supplier_quotes WHERE tenant_id=$1 AND requirement_id=$2 AND id=$3 FOR UPDATE`, tenantID, requirementID, quoteID).Scan(&alreadySelected); err == pgx.ErrNoRows {
		return ExecutionSupplierQuote{}, apierr.NotFound("EXECUTION_QUOTE_NOT_FOUND", "实单报价不存在")
	} else if err != nil {
		return ExecutionSupplierQuote{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE purchase_execution_supplier_quotes SET selected=FALSE,selected_by_id=0,selected_by_name='',selected_at=NULL WHERE tenant_id=$1 AND requirement_id=$2 AND selected`, tenantID, requirementID); err != nil {
		return ExecutionSupplierQuote{}, err
	}
	// Clicking the current choice again clears it. This lets a purchaser correct
	// an accidental choice without selecting a different supplier first.
	if !alreadySelected {
		if _, err := tx.Exec(ctx, `UPDATE purchase_execution_supplier_quotes SET selected=TRUE,selected_by_id=$4,selected_by_name=$5,selected_at=now(),updated_at=now() WHERE tenant_id=$1 AND requirement_id=$2 AND id=$3`, tenantID, requirementID, quoteID, op.ID, op.Name); err != nil {
			return ExecutionSupplierQuote{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return ExecutionSupplierQuote{}, err
	}
	s.nudge(ctx, tenantID)
	return s.executionSupplierQuoteByID(ctx, tenantID, quoteID)
}

func (s *Service) SaveExecutionSupplierQuote(ctx context.Context, tenantID int64, in SaveExecutionSupplierQuoteInput, op Operator) (ExecutionSupplierQuote, error) {
	if in.RequirementID == 0 {
		return ExecutionSupplierQuote{}, apierr.Invalid("EXECUTION_QUOTE_REQUIREMENT_REQUIRED", "请选择采购产品")
	}
	if _, err := s.GetRequirement(ctx, tenantID, in.RequirementID); err != nil {
		return ExecutionSupplierQuote{}, err
	}
	supplier, err := s.supplierForOrder(ctx, in.SupplierID)
	if err != nil {
		return ExecutionSupplierQuote{}, err
	}
	in.Currency = strings.ToUpper(strings.TrimSpace(in.Currency))
	if in.QuoteCategory != "" {
		currency, ok := procurementQuoteCurrencies[in.QuoteCategory]
		if !ok {
			return ExecutionSupplierQuote{}, apierr.Invalid("EXECUTION_QUOTE_FORMAT_INVALID", "请选择有效的报价格式")
		}
		in.Currency = currency
	}
	if in.Currency == "" {
		in.Currency = strings.ToUpper(strings.TrimSpace(supplier.Currency))
	}
	if !validExecutionQuoteCurrency(in.Currency) {
		return ExecutionSupplierQuote{}, apierr.Invalid("EXECUTION_QUOTE_CURRENCY_INVALID", "币种请输入三位字母代码")
	}
	// Execution purchases use the factory's original price and currency.
	// Keep legacy wire fields but do not apply sales trade-term calculations.
	in.Incoterm = ""
	price, err := decimal.NewFromString(in.UnitPrice)
	if err != nil || price.LessThanOrEqual(decimal.Zero) {
		return ExecutionSupplierQuote{}, apierr.Invalid("EXECUTION_QUOTE_PRICE_INVALID", "工厂报价单价必须大于 0")
	}
	for _, item := range []struct{ value, code, label string }{{in.ExpectedDate, "EXECUTION_QUOTE_EXPECTED_DATE_INVALID", "预计交货日期"}, {in.ValidUntil, "EXECUTION_QUOTE_VALID_UNTIL_INVALID", "报价有效期"}} {
		if item.value != "" {
			if _, err := time.Parse("2006-01-02", item.value); err != nil {
				return ExecutionSupplierQuote{}, apierr.Invalid(item.code, item.label+"无效")
			}
		}
	}
	if strings.TrimSpace(in.PaymentTerms) == "" {
		return ExecutionSupplierQuote{}, apierr.Invalid("EXECUTION_QUOTE_PAYMENT_TERMS_REQUIRED", "请填写付款条件")
	}
	var id int64
	err = pgdb.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		var eligible bool
		if err := tx.QueryRow(ctx, `SELECT `+executionRFQOpenSQL+`
			FROM purchase_requirements r WHERE r.tenant_id=$1 AND r.id=$2 FOR UPDATE`, tenantID, in.RequirementID).Scan(&eligible); err != nil {
			return err
		}
		if !eligible {
			return apierr.Conflict("EXECUTION_QUOTE_REQUIREMENT_STATE", "当前采购需求不能保存实单报价")
		}
		if in.ID == 0 {
			return tx.QueryRow(ctx, `INSERT INTO purchase_execution_supplier_quotes
			(tenant_id,requirement_id,supplier_id,supplier_code,supplier_name,currency,unit_price,expected_date,payment_terms,valid_until,remark,created_by_id,created_by_name,quote_category,incoterm,specification_remark,factory_contract_no)
			VALUES($1,$2,$3,$4,$5,$6,$7::numeric,nullif($8,'')::date,$9,nullif($10,'')::date,$11,$12,$13,$14,$15,$16,$17) RETURNING id`,
				tenantID, in.RequirementID, supplier.ID, supplier.Code, supplier.Name, in.Currency, price.String(), in.ExpectedDate, strings.TrimSpace(in.PaymentTerms), in.ValidUntil, strings.TrimSpace(in.Remark), op.ID, op.Name, in.QuoteCategory, strings.TrimSpace(in.Incoterm), strings.TrimSpace(in.SpecificationRemark), strings.TrimSpace(in.FactoryContractNo)).Scan(&id)
		}
		var supplierID int64
		var currency, storedFormat string
		var assigned bool
		err := tx.QueryRow(ctx, `SELECT q.supplier_id, q.currency, q.quote_category,
				EXISTS (SELECT 1 FROM purchase_execution_assignments a WHERE a.tenant_id=q.tenant_id AND a.quote_id=q.id AND NOT a.cancelled)
				FROM purchase_execution_supplier_quotes q WHERE q.tenant_id=$1 AND q.id=$2 AND q.requirement_id=$3`,
			tenantID, in.ID, in.RequirementID).Scan(&supplierID, &currency, &storedFormat, &assigned)
		if err == pgx.ErrNoRows {
			return apierr.NotFound("EXECUTION_QUOTE_NOT_FOUND", "实单报价不存在")
		}
		if err != nil {
			return err
		}
		if storedFormat != "" && (in.QuoteCategory != "" && in.QuoteCategory != storedFormat || in.Currency != currency) {
			return apierr.Conflict("EXECUTION_QUOTE_FORMAT_CHANGED", "请按原报价格式和币种编辑，其他格式请另行报价")
		}
		if assigned && (supplierID != supplier.ID || currency != in.Currency) {
			return apierr.Conflict("EXECUTION_QUOTE_ASSIGNED", "已选定的报价不可更换工厂或币种")
		}
		_, err = tx.Exec(ctx, `UPDATE purchase_execution_supplier_quotes SET supplier_id=$4,supplier_code=$5,supplier_name=$6,currency=$7,unit_price=$8::numeric,
			expected_date=nullif($9,'')::date,payment_terms=$10,valid_until=nullif($11,'')::date,remark=$12,quote_category=coalesce(nullif($13,''),quote_category),incoterm=$14,specification_remark=$15,factory_contract_no=$16,
			calculated_unit_price=NULL,calculation_input='{}',calculated_at=NULL,calculated_by_id=0,calculated_by_name='',updated_at=now()
			WHERE tenant_id=$1 AND id=$2 AND requirement_id=$3`, tenantID, in.ID, in.RequirementID, supplier.ID, supplier.Code, supplier.Name, in.Currency, price.String(), in.ExpectedDate, strings.TrimSpace(in.PaymentTerms), in.ValidUntil, strings.TrimSpace(in.Remark), in.QuoteCategory, strings.TrimSpace(in.Incoterm), strings.TrimSpace(in.SpecificationRemark), strings.TrimSpace(in.FactoryContractNo))
		id = in.ID
		return err
	})
	if err != nil {
		return ExecutionSupplierQuote{}, err
	}
	s.nudge(ctx, tenantID)
	return s.executionSupplierQuoteByID(ctx, tenantID, id)
}

func (s *Service) DeleteExecutionSupplierQuote(ctx context.Context, tenantID, requirementID, quoteID int64) error {
	err := pgdb.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		var active bool
		if err := tx.QueryRow(ctx, `SELECT `+executionRFQNotDeletedSQL+` FROM purchase_requirements r WHERE r.tenant_id=$1 AND r.id=$2 FOR UPDATE`, tenantID, requirementID).Scan(&active); err != nil {
			return err
		}
		if !active {
			return apierr.Conflict("EXECUTION_RFQ_DELETED", "这批实单询价已删除")
		}
		var used bool
		if err := tx.QueryRow(ctx, `SELECT
		EXISTS(SELECT 1 FROM purchase_order_items WHERE tenant_id=$1 AND execution_quote_id=$2)
		OR EXISTS(SELECT 1 FROM purchase_execution_assignments WHERE tenant_id=$1 AND quote_id=$2)`, tenantID, quoteID).Scan(&used); err != nil {
			return err
		}
		if used {
			return apierr.Conflict("EXECUTION_QUOTE_IN_USE", "该报价已有议价指派或采购订单，需保留作为采购记录")
		}
		command, err := tx.Exec(ctx, `DELETE FROM purchase_execution_supplier_quotes WHERE tenant_id=$1 AND id=$2 AND requirement_id=$3`, tenantID, quoteID, requirementID)
		if err != nil {
			return err
		}
		if command.RowsAffected() == 0 {
			return apierr.NotFound("EXECUTION_QUOTE_NOT_FOUND", "实单报价不存在")
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.nudge(ctx, tenantID)
	return nil
}

func (s *Service) executionSupplierQuoteByID(ctx context.Context, tenantID, id int64) (ExecutionSupplierQuote, error) {
	var q ExecutionSupplierQuote
	err := s.pool.QueryRow(ctx, `SELECT id,requirement_id,supplier_id,supplier_code,supplier_name,currency,unit_price::text,
		coalesce(expected_date::text,''),payment_terms,coalesce(valid_until::text,''),remark,factory_contract_no,specification_remark,created_by_id,created_by_name,created_at::text,updated_at::text,
		selected,selected_by_id,selected_by_name,coalesce(selected_at::text,''),quote_category,incoterm,coalesce(calculated_unit_price::text,''),calculation_input::text,coalesce(calculated_at::text,''),calculated_by_id,calculated_by_name
		FROM purchase_execution_supplier_quotes WHERE tenant_id=$1 AND id=$2`, tenantID, id).Scan(&q.ID, &q.RequirementID, &q.SupplierID, &q.SupplierCode, &q.SupplierName, &q.Currency, &q.UnitPrice, &q.ExpectedDate, &q.PaymentTerms, &q.ValidUntil, &q.Remark, &q.FactoryContractNo, &q.SpecificationRemark, &q.CreatedByID, &q.CreatedByName, &q.CreatedAt, &q.UpdatedAt, &q.Selected, &q.SelectedByID, &q.SelectedByName, &q.SelectedAt, &q.QuoteCategory, &q.Incoterm, &q.CalculatedUnitPrice, &q.CalculationInput, &q.CalculatedAt, &q.CalculatedByID, &q.CalculatedByName)
	if err == pgx.ErrNoRows {
		return q, apierr.NotFound("EXECUTION_QUOTE_NOT_FOUND", "实单报价不存在")
	}
	return q, err
}

func validExecutionQuoteCurrency(currency string) bool {
	if len(currency) != 3 {
		return false
	}
	for _, letter := range currency {
		if letter < 'A' || letter > 'Z' {
			return false
		}
	}
	return true
}
