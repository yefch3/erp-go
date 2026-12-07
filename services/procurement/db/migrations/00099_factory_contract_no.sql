-- +goose Up
ALTER TABLE purchase_execution_supplier_quotes ADD COLUMN factory_contract_no text NOT NULL DEFAULT '';
ALTER TABLE purchase_execution_assignments ADD COLUMN factory_contract_no text NOT NULL DEFAULT '';
ALTER TABLE purchase_order_items ADD COLUMN factory_contract_no text NOT NULL DEFAULT '';
ALTER TABLE historical_purchase_orders ADD COLUMN factory_contract_no text NOT NULL DEFAULT '';
ALTER TABLE purchase_order_items ADD COLUMN withdrawn_negotiation_remark text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE purchase_order_items DROP COLUMN withdrawn_negotiation_remark;
ALTER TABLE historical_purchase_orders DROP COLUMN factory_contract_no;
ALTER TABLE purchase_order_items DROP COLUMN factory_contract_no;
ALTER TABLE purchase_execution_assignments DROP COLUMN factory_contract_no;
ALTER TABLE purchase_execution_supplier_quotes DROP COLUMN factory_contract_no;
