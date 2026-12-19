-- name: ListThreadsUnreadFirst :many
-- Page on native index keys before fetching message headers. Only the page
-- needs the legacy text key used by existing clients for the next cursor.
SELECT m.id, m.from_email, m.from_name, m.subject, m.snippet, m.thread_key,
       (NOT t.any_unread)::boolean AS is_read, t.any_starred::boolean AS is_starred,
       t.any_attachment::boolean AS has_attachments, m.is_answered::boolean AS is_answered,
       m.received_at, m.sent_at, t.msg_count::int AS thread_count, m.raw_size,
       (CASE WHEN t.any_unread THEN '1' ELSE '0' END ||
        to_char(t.last_at AT TIME ZONE 'UTC', 'YYYYMMDDHH24MISSUS'))::text AS sort_key
FROM (
    SELECT tenant_id, last_id, last_at, any_unread, any_starred, any_attachment, msg_count
    FROM mail_thread_view
    WHERE tenant_id = sqlc.arg(tenant_id)::bigint AND owner_id = sqlc.arg(owner_id)::bigint
      AND account_id = sqlc.arg(account_id)::bigint AND view = sqlc.arg(view)::text
      AND (NOT sqlc.arg(unread_only)::boolean OR any_unread)
      AND (sqlc.narg(cursor_at)::timestamptz IS NULL
           OR (any_unread, last_at, last_id) <
              (sqlc.arg(cursor_unread)::boolean, sqlc.narg(cursor_at)::timestamptz, sqlc.arg(cursor_id)::bigint))
    ORDER BY any_unread DESC, last_at DESC, last_id DESC
    LIMIT sqlc.arg(row_limit)::int
) t
JOIN email_inbound m ON m.tenant_id = t.tenant_id AND m.id = t.last_id
ORDER BY t.any_unread DESC, t.last_at DESC, t.last_id DESC;
