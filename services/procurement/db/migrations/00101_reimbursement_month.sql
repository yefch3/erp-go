-- +goose Up
-- Blank is reserved for historical records and legacy clients.
ALTER TABLE travel_reimbursements ADD COLUMN reimbursement_month text NOT NULL DEFAULT ''
  CHECK (reimbursement_month = '' OR reimbursement_month ~ '^[0-9]{4}-(0[1-9]|1[0-2])$');

-- +goose Down
ALTER TABLE travel_reimbursements DROP COLUMN reimbursement_month;
