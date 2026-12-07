package app

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/sgao19/erp-go/pkg/apierr"
)

// The caller holds the inquiry row lock. Contract item IDs survive a replay of
// the source cargo snapshot, unlike the local cargo rows' sequence IDs.
func checkLineAvailable(ctx context.Context, tx pgx.Tx, tenant, batch, item int64) error {
	var hasCargo, hasItem, closed, legacyTask bool
	err := tx.QueryRow(ctx, `SELECT
 EXISTS(SELECT 1 FROM contract_shipping_handoff_cargo WHERE tenant_id=$1 AND handoff_id=$2),
 EXISTS(SELECT 1 FROM contract_shipping_handoff_cargo WHERE tenant_id=$1 AND handoff_id=$2 AND contract_item_id=$3),
 EXISTS(SELECT 1 FROM contract_shipping_handoffs WHERE tenant_id=$1 AND inquiry_parent_id=$2 AND inquiry_item_id=$3 AND status<>'RETURNED'),
 EXISTS(SELECT 1 FROM shipping_negotiations WHERE tenant_id=$1 AND handoff_id=$2 AND contract_item_id=0 AND status IN ('ASSIGNED','COMPLETED'))`, tenant, batch, item).Scan(&hasCargo, &hasItem, &closed, &legacyTask)
	if err != nil {
		return err
	}
	if (item == 0 && hasCargo) || (item != 0 && !hasItem) {
		return apierr.Invalid("SHIPPING_QUOTE_LINE_INVALID", "请选择本批次中的产品规格")
	}
	if closed || (item != 0 && legacyTask) {
		return apierr.Conflict("SHIPPING_LINE_CLOSED", "该规格已有草稿，或整批历史议价仍在办理")
	}
	return nil
}

func lineDraft(ctx context.Context, tx pgx.Tx, tenant, batch, item int64) (int64, error) {
	if err := checkLineAvailable(ctx, tx, tenant, batch, item); err != nil {
		return 0, err
	}
	var draft int64
	err := tx.QueryRow(ctx, `INSERT INTO contract_shipping_handoffs(tenant_id,contract_id,contract_no,contract_version_id,version_no,batch_no,customer_id,customer_name,currency,port_of_loading,port_of_discharge,shipment_group_key,source_sales_remark,presale_references_json,allocation_status,contract_delivery_date,contract_incoterm,status,inquiry_parent_id,inquiry_item_id)
 SELECT tenant_id,contract_id,contract_no,contract_version_id,version_no,batch_no,customer_id,customer_name,currency,port_of_loading,port_of_discharge,shipment_group_key,source_sales_remark,presale_references_json,allocation_status,contract_delivery_date,contract_incoterm,'WAITING_REQUOTE',id,$3
 FROM contract_shipping_handoffs WHERE tenant_id=$1 AND id=$2 AND inquiry_parent_id IS NULL
 ON CONFLICT(tenant_id,inquiry_parent_id,inquiry_item_id) WHERE inquiry_parent_id IS NOT NULL
 DO UPDATE SET contract_delivery_date=excluded.contract_delivery_date,contract_incoterm=excluded.contract_incoterm,updated_at=now() WHERE contract_shipping_handoffs.status='RETURNED' RETURNING id`, tenant, batch, item).Scan(&draft)
	if err != nil {
		return 0, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO contract_shipping_handoff_cargo(tenant_id,handoff_id,contract_item_id,line_no,product_code,product_name,specification,quantity,uom_code,remark)
 SELECT tenant_id,$4,contract_item_id,line_no,product_code,product_name,specification,quantity,uom_code,remark FROM contract_shipping_handoff_cargo WHERE tenant_id=$1 AND handoff_id=$2 AND contract_item_id=$3
 ON CONFLICT(tenant_id,handoff_id,contract_item_id) DO UPDATE SET line_no=excluded.line_no,product_code=excluded.product_code,product_name=excluded.product_name,specification=excluded.specification,quantity=excluded.quantity,uom_code=excluded.uom_code,remark=excluded.remark`, tenant, batch, item, draft)
	if err != nil {
		return 0, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO shipping_cargo_descriptions(tenant_id,handoff_id,contract_item_id,supplement)
        SELECT $1,$4,$3,coalesce((SELECT supplement FROM shipping_cargo_descriptions WHERE tenant_id=$1 AND handoff_id=$2 AND contract_item_id=$3),'')
        ON CONFLICT(tenant_id,handoff_id,contract_item_id) DO UPDATE SET supplement=excluded.supplement`, tenant, batch, item, draft)
	return draft, err
}
