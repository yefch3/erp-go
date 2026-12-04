-- +goose Up
INSERT INTO permissions(code,name,module,menu_path) VALUES
('shipping:quote:select','选定实单物流报价并生成草稿','shipping',''),
('shipping:order:handle','办理成交物流实单','shipping','');
INSERT INTO role_permissions(tenant_id,role_id,permission_id)
SELECT r.tenant_id,r.id,p.id FROM roles r CROSS JOIN permissions p
WHERE r.code IN ('SHIPPING_MANAGER','SUPER_ADMIN','BOSS') AND p.code='shipping:quote:select';
INSERT INTO role_permissions(tenant_id,role_id,permission_id)
SELECT r.tenant_id,r.id,p.id FROM roles r CROSS JOIN permissions p
WHERE r.code IN ('SHIPPING_MANAGER','SUPER_ADMIN','BOSS','FINANCE','FINANCE_MANAGER') AND p.code='shipping:order:handle';
INSERT INTO role_data_scopes(tenant_id,role_id,module,scope_type)
SELECT tenant_id,id,'shipping_execution_quote','ALL' FROM roles
WHERE code IN ('SHIPPING_MANAGER','SUPER_ADMIN','BOSS')
ON CONFLICT (tenant_id,role_id,module) DO NOTHING;
-- +goose Down
DELETE FROM role_data_scopes WHERE module='shipping_execution_quote';
DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE code IN ('shipping:quote:select','shipping:order:handle'));
DELETE FROM permissions WHERE code IN ('shipping:quote:select','shipping:order:handle');
