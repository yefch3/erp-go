-- +goose Up
ALTER TABLE purchase_execution_supplier_quotes ADD COLUMN specification_remark text NOT NULL DEFAULT '';
ALTER TABLE purchase_execution_assignments ADD COLUMN specification_remark text NOT NULL DEFAULT '';
ALTER TABLE purchase_order_items ADD COLUMN specification_remark text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE purchase_order_items DROP COLUMN specification_remark;
ALTER TABLE purchase_execution_assignments DROP COLUMN specification_remark;
ALTER TABLE purchase_execution_supplier_quotes DROP COLUMN specification_remark;
