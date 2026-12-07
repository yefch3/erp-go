-- +goose Up
ALTER TABLE contract_shipping_handoffs
    ADD COLUMN contract_delivery_date text NOT NULL DEFAULT '',
    ADD COLUMN contract_incoterm text NOT NULL DEFAULT '';
CREATE TABLE shipping_cargo_descriptions (
    tenant_id bigint NOT NULL,
    handoff_id bigint NOT NULL REFERENCES contract_shipping_handoffs(id) ON DELETE CASCADE,
    contract_item_id bigint NOT NULL,
    supplement text NOT NULL,
    PRIMARY KEY (tenant_id, handoff_id, contract_item_id)
);

-- +goose Down
DROP TABLE shipping_cargo_descriptions;
ALTER TABLE contract_shipping_handoffs DROP COLUMN contract_delivery_date, DROP COLUMN contract_incoterm;
