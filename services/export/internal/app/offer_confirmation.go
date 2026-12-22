package app

import (
	"context"
	"encoding/json"
	"sort"
	"strings"

	"time"

	"github.com/jackc/pgx/v5"
	"github.com/sgao19/erp-go/pkg/apierr"
	"github.com/sgao19/erp-go/pkg/grpcx"
	"github.com/sgao19/erp-go/pkg/pgdb"
	"github.com/sgao19/erp-go/services/export/internal/store"
	"github.com/shopspring/decimal"
)

func (s *Service) confirmOffer(ctx context.Context, op grpcx.Operator, id int64, view OfferView) error {
	b := view.Body
	if b.CategoryWorkflow {
		var err error
		b, err = categoryContractBody(b)
		if err != nil {
			return err
		}
	}
	ownerID := offerID(view.Source.OwnerID)
	if ownerID <= 0 {
		return apierr.Invalid("OFFER_OWNER_REQUIRED", "请先明确询盘负责销售")
	}
	ownerName := view.Source.Owner
	for _, line := range b.Lines {
		unitPrice, err := decimal.NewFromString(strings.TrimSpace(line.UnitPrice))
		if err != nil || unitPrice.IsNegative() {
			return apierr.Invalid("OFFER_PRICE_REQUIRED", "请在客户选定物流后核对最终单价，再确认成交")
		}
		if err := validateDealPricePrecision(unitPrice); err != nil {
			return err
		}
	}
	if len(b.Transports) > 0 && b.Incoterm != "FOB" {
		accepted := 0
		for _, t := range b.Transports {
			if t.Accepted {
				accepted++
			}
		}
		if accepted == 0 {
			return apierr.Invalid("OFFER_ACCEPTED_TRANSPORT", "请记录客户实际接受的运输方案和对应产品数量")
		}
		if accepted > 1 {
			return apierr.Invalid("OFFER_ONE_SHIPMENT", "一份合同当前只允许选择一个运输方案")
		}
	}
	if err := validBusinessDate(b.Delivery, "OFFER_DELIVERY", "交货日期"); err != nil {
		return err
	}
	rate, at, err := effectivePair(b.Rates, "USD", b.Currency)
	if err != nil {
		return err
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	total, err := decimal.NewFromString(b.Total)
	if err != nil {
		return err
	}
	quoteNo, err := s.number.Next(ctx, "QUOTATION")
	if err != nil {
		return err
	}
	contractNo, err := s.number.Next(ctx, "CONTRACT")
	if err != nil {
		return err
	}
	return pgdb.InTx(ctx, s.pool, func(ctx context.Context, tx pgx.Tx) error {
		if err := lockOfferInquiry(ctx, tx, op.TenantID, id); err != nil {
			return err
		}
		var revision, existing int64
		if err := tx.QueryRow(ctx, `SELECT revision,COALESCE(contract_id,0) FROM customer_offers WHERE tenant_id=$1 AND case_id=$2 FOR UPDATE`, op.TenantID, id).Scan(&revision, &existing); err != nil {
			return err
		}
		if existing > 0 {
			return nil
		}
		if revision != view.Revision {
			return apierr.Conflict("OFFER_REVISION", "报价已变化，请刷新后检查再确认")
		}
		q := s.q.WithTx(tx)
		baseAmount := total.DivRound(rate, 2).StringFixed(2)
		quotationID, err := q.CreateQuotation(ctx, store.CreateQuotationParams{TenantID: op.TenantID, QuoteNo: quoteNo, CustomerID: offerID(b.CustomerID), CustomerName: b.Customer, ContactID: offerID(b.ContactID), ContactName: b.Contact, Currency: b.Currency, Incoterm: b.Incoterm, PortOfLoading: b.LoadingPort, PortOfDischarge: b.DestinationPort, PaymentMethod: b.Payment, ValidUntil: b.ValidUntil, FxRate: rate.StringFixed(8), FxRateAt: tsFrom(at), FxSource: "MANUAL_EFFECTIVE", FxBaseCurrency: "USD", TotalAmount: b.Total, BaseAmount: baseAmount, Remark: b.Remark, SalesEmployeeID: ownerID, SalesEmployee: ownerName, CreatedBy: op.EmployeeID, SourceSourcingCaseID: id})
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE quotations SET source_sales_remark=$3 WHERE tenant_id=$1 AND id=$2`, op.TenantID, quotationID, strings.TrimSpace(view.Source.Body.Remark)); err != nil {
			return err
		}
		for i, line := range b.Lines {
			if err := q.AddQuotationItem(ctx, store.AddQuotationItemParams{TenantID: op.TenantID, QuotationID: quotationID, LineNo: int32(i + 1), ProductID: 0, ProductName: line.Product, Spec: offerSpecification(line.OfferProduct, view.Source), Qty: line.Quantity, UomCode: line.Unit, UnitPrice: line.UnitPrice, Amount: line.Amount, Remark: line.Remark}); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE quotations SET status='ACCEPTED',responded_at=now() WHERE tenant_id=$1 AND id=$2`, op.TenantID, quotationID); err != nil {
			return err
		}
		contractID, err := q.CreateContract(ctx, store.CreateContractParams{TenantID: op.TenantID, ContractNo: contractNo, QuotationID: quotationID, QuoteNo: quoteNo, CustomerID: offerID(b.CustomerID), CustomerName: b.Customer, SalesEmployeeID: ownerID, SalesEmployee: ownerName, CreatedBy: op.EmployeeID})
		if err != nil {
			return err
		}
		versionID, err := q.CreateContractVersion(ctx, store.CreateContractVersionParams{TenantID: op.TenantID, ContractID: contractID, VersionNo: 1, CustomerContact: contactSnapshot(b.Contact), BuyerName: b.Customer, SellerName: s.seller.Name, SellerAddress: s.seller.Address, Currency: b.Currency, Incoterm: b.Incoterm, PortOfLoading: b.LoadingPort, PortOfDischarge: b.DestinationPort, PaymentMethod: b.Payment, DeliveryDate: b.Delivery, Terms: b.Remark, TotalAmount: b.Total, BaseAmount: baseAmount, FxRate: rate.StringFixed(8), FxRateAt: tsFrom(at), FxSource: "MANUAL_EFFECTIVE", FxBaseCurrency: "USD", CreatedBy: op.EmployeeID})
		if err != nil {
			return err
		}
		for i, line := range b.Lines {
			if err := q.AddContractItem(ctx, store.AddContractItemParams{TenantID: op.TenantID, ContractVersionID: versionID, LineNo: int32(i + 1), ProductID: 0, ProductName: line.Product, Spec: offerSpecification(line.OfferProduct, view.Source), Qty: line.Quantity, UomCode: line.Unit, UnitPrice: line.UnitPrice, Amount: line.Amount, Remark: line.Remark}); err != nil {
				return err
			}
		}
		frozenBody, err := json.Marshal(b)
		if err != nil {
			return err
		}
		frozenSource, err := json.Marshal(view.Source)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE customer_offers SET quotation_id=$3,contract_id=$4,confirmed_at=now(),updated_at=now(),updated_by=$5,body=$6,source_snapshot=$7,revision=revision+1 WHERE tenant_id=$1 AND case_id=$2`, op.TenantID, id, quotationID, contractID, op.EmployeeID, frozenBody, frozenSource)
		return err
	})
}

func offerPDF(view OfferView) ([]byte, error) {
	b := view.Body
	q := store.GetQuotationRow{QuoteNo: view.Source.Number, CustomerName: b.Customer, Currency: b.Currency, Incoterm: b.Incoterm, PortOfLoading: b.LoadingPort, PortOfDischarge: b.DestinationPort, PaymentMethod: b.Payment, ValidUntil: b.ValidUntil, TotalAmount: b.Total, ContactName: b.Contact, Remark: "交货日期: " + b.Delivery + "\n" + b.Remark}
	items := make([]store.ListQuotationItemsRow, 0, len(b.Lines))
	for i, line := range b.Lines {
		items = append(items, store.ListQuotationItemsRow{LineNo: int32(i + 1), ProductName: line.Product, Spec: offerSpecification(line.OfferProduct, view.Source), Qty: line.Quantity, UomCode: line.Unit, UnitPrice: line.UnitPrice, Amount: line.Amount, Remark: line.Remark})
	}
	shipments := []store.ListQuotationShipmentsRow{}
	for i, tr := range b.Transports {
		var logistics struct {
			Company         string `json:"company"`
			Route           string `json:"route"`
			LoadingPort     string `json:"loadingPort"`
			DestinationPort string `json:"destinationPort"`
			Departure       string `json:"departure"`
			Arrival         string `json:"arrival"`
			ValidUntil      string `json:"validUntil"`
		}
		for _, source := range view.Source.Quotes {
			if source.ID == tr.QuoteID {
				if err := json.Unmarshal(source.Body, &logistics); err != nil {
					return nil, err
				}
			}
		}
		status := "候选方案"
		if tr.Accepted {
			status = "客户已选择"
			if b.Incoterm == "CFR" && b.LogisticsQuoteID == tr.QuoteID {
				status += "；运费已计入产品单价，不另加收"
			}
		}
		shipments = append(shipments, store.ListQuotationShipmentsRow{BatchNo: int32(i + 1), CarrierForwarder: logistics.Company, ServiceOptionName: tr.Title, Currency: tr.Currency, FreightAmount: tr.Price, PortOfLoading: logistics.LoadingPort, PortOfDischarge: logistics.DestinationPort, EstimatedDeparture: logistics.Departure, EstimatedArrival: logistics.Arrival, ValidUntil: logistics.ValidUntil, Remark: status + "；" + tr.Remark})
	}
	// Only explicit customer-facing fields are passed to the PDF renderer.
	// Source prices, internal formulas and effective-rate snapshots stay internal.
	return buildQuotationPDFLayout(q, items, shipments, true)
}

func categoryOfferPDF(view OfferView) ([]byte, error) {
	b := view.Body
	if len(b.CustomerSelections) == 0 {
		return nil, apierr.Invalid("OFFER_CATEGORY_EMPTY", "请至少选择一项客户报价")
	}
	prices := map[string]OfferNegotiation{}
	for _, negotiation := range b.Negotiations {
		key := negotiation.ProductID + ":" + negotiation.Category + ":" + negotiation.QuoteID
		prices[key] = negotiation
	}
	items := make([]store.ListQuotationItemsRow, 0, len(b.CustomerSelections))
	total := decimal.Zero
	for i, selection := range b.CustomerSelections {
		key := selection.ProductID + ":" + selection.Category + ":" + selection.QuoteID
		negotiation := prices[key]
		price := strings.TrimSpace(negotiation.ProposedPrice)
		if price == "" {
			price = strings.TrimSpace(negotiation.InitialPrice)
		}
		if price == "" {
			price = strings.TrimSpace(selection.CFRUnitPrice)
		}
		unitPrice, err := decimal.NewFromString(price)
		if err != nil || unitPrice.IsNegative() {
			return nil, apierr.Invalid("OFFER_CUSTOMER_PRICE_REQUIRED", "请先完成初始核算，或填写最新对客单价")
		}
		qty, err := decimal.NewFromString(selection.Product.Quantity)
		if err != nil || !qty.IsPositive() {
			return nil, apierr.Invalid("OFFER_CFR_QUANTITY", "产品数量必须大于零")
		}
		amount := unitPrice.Mul(qty).Round(2)
		total = total.Add(amount)
		items = append(items, store.ListQuotationItemsRow{LineNo: int32(i + 1), ProductName: selection.Product.Product, Spec: offerSpecification(selection.Product, view.Source), Qty: selection.Product.Quantity, UomCode: selection.Product.Unit, UnitPrice: unitPrice.StringFixed(4), Amount: amount.StringFixed(2), Remark: selection.Product.Remark})
	}
	q := store.GetQuotationRow{QuoteNo: view.Source.Number, CustomerName: b.Customer, ContactName: b.Contact, Currency: "USD", Incoterm: "CFR", PortOfLoading: b.LoadingPort, PortOfDischarge: b.DestinationPort, PaymentMethod: b.Payment, ValidUntil: b.ValidUntil, TotalAmount: total.StringFixed(2), Remark: b.Remark}
	return buildQuotationPDFLayoutLanguage(q, items, nil, false, b.DocumentLanguage)
}

// Flatten the frozen template's customer-facing specifications deterministically
// for both quotation PDF and contract lines; internal calculation fields never enter here.
func offerSpecification(p OfferProduct, source OfferInquiry) string {
	var template struct {
		Fields []struct {
			Key   string `json:"fieldKey"`
			Label string `json:"displayName"`
		} `json:"fields"`
	}
	_ = json.Unmarshal(source.Body.Template, &template)
	labels := map[string]string{}
	for _, f := range template.Fields {
		labels[f.Key] = f.Label
	}
	parts := []string{}
	if strings.TrimSpace(p.Specification) != "" {
		parts = append(parts, p.Specification)
	}
	keys := make([]string, 0, len(p.CustomFields))
	for k := range p.CustomFields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if value := strings.TrimSpace(p.CustomFields[k]); value != "" {
			label := labels[k]
			if label == "" {
				label = k
			}
			parts = append(parts, label+": "+value)
		}
	}
	return strings.Join(parts, "; ")
}
