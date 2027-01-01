-- +goose Up
ALTER TABLE travel_reimbursements ADD COLUMN expense_lines jsonb NOT NULL DEFAULT '[]';
ALTER TABLE travel_reimbursement_files ADD COLUMN line_key text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE travel_reimbursement_files DROP COLUMN line_key;
ALTER TABLE travel_reimbursements DROP COLUMN expense_lines;
