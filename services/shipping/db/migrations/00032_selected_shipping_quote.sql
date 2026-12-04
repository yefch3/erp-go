-- +goose Up
ALTER TABLE contract_shipping_handoffs ADD COLUMN selected_quote_id bigint, ADD COLUMN quote_selected_by bigint;
CREATE INDEX shipping_quote_by_author ON shipping_execution_requote_options(tenant_id,handoff_id,created_by);
-- +goose Down
DROP INDEX shipping_quote_by_author;
ALTER TABLE contract_shipping_handoffs DROP COLUMN selected_quote_id, DROP COLUMN quote_selected_by;
