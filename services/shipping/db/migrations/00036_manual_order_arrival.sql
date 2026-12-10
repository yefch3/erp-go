-- +goose Up
ALTER TABLE shipping_schedules
    ALTER COLUMN etd DROP NOT NULL,
    ALTER COLUMN eta DROP NOT NULL,
    ALTER COLUMN original_eta DROP NOT NULL;

ALTER TABLE manual_shipping_orders
    ADD COLUMN contract_expected_arrival TIMESTAMP WITHOUT TIME ZONE;

-- +goose Down
-- Refuse rollback while undated schedules exist instead of fabricating dates.
ALTER TABLE shipping_schedules
    ALTER COLUMN etd SET NOT NULL,
    ALTER COLUMN eta SET NOT NULL,
    ALTER COLUMN original_eta SET NOT NULL;

ALTER TABLE manual_shipping_orders DROP COLUMN contract_expected_arrival;
