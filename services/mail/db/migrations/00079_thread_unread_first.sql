-- +goose NO TRANSACTION
-- +goose Up
-- Default inbox order, including the account and the pagination tie breaker.
CREATE INDEX CONCURRENTLY IF NOT EXISTS mail_thread_view_account_unread_idx
    ON mail_thread_view (tenant_id, owner_id, account_id, view, any_unread DESC, last_at DESC, last_id DESC);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS mail_thread_view_account_unread_idx;
