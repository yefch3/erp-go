-- +goose Up
ALTER TABLE shipping_execution_requote_options ADD COLUMN contract_item_id bigint NOT NULL DEFAULT 0;
ALTER TABLE shipping_negotiations ADD COLUMN contract_item_id bigint NOT NULL DEFAULT 0,
  ADD COLUMN draft_handoff_id bigint REFERENCES contract_shipping_handoffs(id) ON DELETE SET NULL;
DROP INDEX shipping_one_active_negotiation;
CREATE UNIQUE INDEX shipping_one_active_negotiation ON shipping_negotiations(tenant_id,handoff_id,contract_item_id)
  WHERE status IN ('ASSIGNED','COMPLETED');
ALTER TABLE contract_shipping_handoffs ADD COLUMN inquiry_parent_id bigint REFERENCES contract_shipping_handoffs(id) ON DELETE CASCADE,
  ADD COLUMN inquiry_item_id bigint NOT NULL DEFAULT 0;
ALTER TABLE contract_shipping_handoffs DROP CONSTRAINT contract_shipping_handoffs_tenant_id_contract_version_id_ba_key;
CREATE UNIQUE INDEX shipping_source_batch ON contract_shipping_handoffs(tenant_id,contract_version_id,batch_no) WHERE inquiry_parent_id IS NULL;
CREATE UNIQUE INDEX shipping_spec_draft ON contract_shipping_handoffs(tenant_id,inquiry_parent_id,inquiry_item_id) WHERE inquiry_parent_id IS NOT NULL;
-- Historical whole-batch offers remain separate; guessing a split would change their price basis.
-- +goose Down
-- A downgrade must stop if multiple drafts or active tasks now exist for the same batch.
ALTER TABLE contract_shipping_handoffs ADD UNIQUE(tenant_id,contract_version_id,batch_no);
DROP INDEX shipping_spec_draft;
DROP INDEX shipping_source_batch;
ALTER TABLE contract_shipping_handoffs DROP COLUMN inquiry_parent_id, DROP COLUMN inquiry_item_id;
DROP INDEX shipping_one_active_negotiation;
CREATE UNIQUE INDEX shipping_one_active_negotiation ON shipping_negotiations(tenant_id,handoff_id) WHERE status IN ('ASSIGNED','COMPLETED');
ALTER TABLE shipping_negotiations DROP COLUMN draft_handoff_id, DROP COLUMN contract_item_id;
ALTER TABLE shipping_execution_requote_options DROP COLUMN contract_item_id;
