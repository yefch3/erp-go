-- +goose Up
INSERT INTO permissions(code,name,module,menu_path)
VALUES ('shipping:negotiation:delegate','代办物流议价','shipping','');

INSERT INTO role_permissions(tenant_id,role_id,permission_id)
SELECT r.tenant_id,r.id,p.id FROM roles r JOIN permissions p ON p.code='shipping:negotiation:delegate'
WHERE r.code='SUPER_ADMIN' ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE code='shipping:negotiation:delegate');
DELETE FROM permissions WHERE code='shipping:negotiation:delegate';
