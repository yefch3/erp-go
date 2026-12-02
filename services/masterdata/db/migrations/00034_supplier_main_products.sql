-- +goose Up
ALTER TABLE suppliers ADD COLUMN main_products text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE suppliers DROP COLUMN main_products;
