-- +goose Up
ALTER TABLE purchase_execution_assignments ADD COLUMN overall_quote_remark text NOT NULL DEFAULT '';
ALTER TABLE purchase_order_items ADD COLUMN overall_quote_remark text NOT NULL DEFAULT '';
UPDATE purchase_execution_assignments a SET overall_quote_remark=q.remark
FROM purchase_execution_supplier_quotes q
WHERE a.tenant_id=q.tenant_id AND a.requirement_id=q.requirement_id AND a.quote_id=q.id AND q.remark<>'';
UPDATE purchase_order_items i SET overall_quote_remark=q.remark
FROM purchase_execution_supplier_quotes q
WHERE i.tenant_id=q.tenant_id AND i.requirement_id=q.requirement_id AND i.execution_quote_id=q.id AND q.remark<>'';

-- +goose Down
ALTER TABLE purchase_order_items DROP COLUMN overall_quote_remark;
ALTER TABLE purchase_execution_assignments DROP COLUMN overall_quote_remark;
