-- +goose Up
-- Backfill prerequisites for roles that already received the new operations.
INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT DISTINCT rp.tenant_id, rp.role_id, required.id
FROM role_permissions rp
JOIN permissions granted ON granted.id = rp.permission_id
JOIN permissions required ON required.code = 'shipping:schedule:read'
  OR (required.code = 'shipping:schedule:write' AND granted.code = 'shipping:quote:select')
WHERE granted.code IN ('shipping:quote:select', 'shipping:order:handle')
ON CONFLICT DO NOTHING;

-- +goose Down
-- Shared prerequisites can predate this migration and support other operations.
SELECT 1;
