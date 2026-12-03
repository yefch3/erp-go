-- +goose Up
INSERT INTO permissions(code,name,module,menu_path) VALUES
('masterdata:supplier:approve_shared_owner','审批供应商共同负责申请','masterdata','');
INSERT INTO role_permissions(tenant_id,role_id,permission_id)
SELECT r.tenant_id,r.id,p.id FROM roles r CROSS JOIN permissions p
WHERE r.code='SUPER_ADMIN' AND p.code='masterdata:supplier:approve_shared_owner';
-- +goose Down
DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE code='masterdata:supplier:approve_shared_owner');
DELETE FROM permissions WHERE code='masterdata:supplier:approve_shared_owner';
