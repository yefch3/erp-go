-- +goose Up
INSERT INTO permissions (code, name, module, menu_path)
VALUES ('shipping:order:approve', '审批物流实单', 'shipping', '')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (tenant_id, role_id, permission_id)
SELECT r.tenant_id, r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.code = 'SUPER_ADMIN' AND p.code = 'shipping:order:approve'
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM role_permissions WHERE permission_id IN (
    SELECT id FROM permissions WHERE code = 'shipping:order:approve'
);
DELETE FROM permissions WHERE code = 'shipping:order:approve';
