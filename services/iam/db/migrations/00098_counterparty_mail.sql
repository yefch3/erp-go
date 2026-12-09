-- +goose Up
INSERT INTO permissions(code,name,module,menu_path)
VALUES ('mail:counterparty:read','查看客户／供应商邮件来往','mail','');

INSERT INTO role_permissions(tenant_id,role_id,permission_id)
SELECT r.tenant_id,r.id,p.id FROM roles r JOIN permissions p ON p.code='mail:counterparty:read'
WHERE r.code='SUPER_ADMIN' ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM role_data_scopes WHERE module='counterparty_mail';
DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE code='mail:counterparty:read');
DELETE FROM permissions WHERE code='mail:counterparty:read';
