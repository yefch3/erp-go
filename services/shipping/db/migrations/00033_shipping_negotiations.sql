-- +goose Up
CREATE TABLE shipping_negotiations (
    id bigserial PRIMARY KEY,
    tenant_id bigint NOT NULL,
    handoff_id bigint NOT NULL REFERENCES contract_shipping_handoffs(id) ON DELETE CASCADE,
    option_id bigint NOT NULL,
    original jsonb NOT NULL,
    assigned_by bigint NOT NULL,
    assignee_id bigint NOT NULL,
    assignee_name text NOT NULL,
    instruction text NOT NULL DEFAULT '',
    status text NOT NULL CHECK(status IN ('ASSIGNED','COMPLETED','CANCELLED','GENERATED')),
    amount numeric(18,2) NOT NULL,
    laycan_start date,
    laycan_end date,
    carrier_id bigint NOT NULL DEFAULT 0,
    carrier_name text NOT NULL DEFAULT '',
    remark text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX shipping_one_active_negotiation ON shipping_negotiations(tenant_id,handoff_id)
    WHERE status IN ('ASSIGNED','COMPLETED');
CREATE INDEX shipping_negotiations_by_batch ON shipping_negotiations(tenant_id,handoff_id,id DESC);
ALTER TABLE contract_shipping_handoffs ADD COLUMN negotiation_remark text NOT NULL DEFAULT '';
-- +goose Down
ALTER TABLE contract_shipping_handoffs DROP COLUMN negotiation_remark;
DROP TABLE shipping_negotiations;
