-- +goose Up
CREATE FUNCTION supplier_name_key(text) RETURNS text
LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE AS
'SELECT lower(btrim(regexp_replace(normalize($1, NFKC), ''[[:space:]]+'', '' '', ''g'')))';

CREATE INDEX suppliers_name_lookup ON suppliers (tenant_id,supplier_name_key(name));
CREATE INDEX suppliers_zh_lookup ON suppliers (tenant_id,supplier_name_key(name_zh));
CREATE INDEX suppliers_en_lookup ON suppliers (tenant_id,supplier_name_key(name_en));

CREATE TABLE supplier_ownership_requests (
  id bigserial PRIMARY KEY,
  tenant_id bigint NOT NULL,
  applicant_id bigint NOT NULL,
  applicant_name text NOT NULL,
  name text NOT NULL,
  reason text NOT NULL,
  status text NOT NULL DEFAULT 'PENDING' CHECK(status IN ('PENDING','APPROVED','REJECTED')),
  selected_supplier_id bigint REFERENCES suppliers(id) ON DELETE SET NULL,
  decision_reason text NOT NULL DEFAULT '',
  decided_by bigint,
  decided_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX supplier_ownership_pending ON supplier_ownership_requests
(tenant_id, applicant_id, supplier_name_key(name)) WHERE status='PENDING';
CREATE INDEX supplier_ownership_queue ON supplier_ownership_requests (tenant_id,status,id);
-- +goose Down
DROP TABLE supplier_ownership_requests;
DROP INDEX suppliers_en_lookup, suppliers_zh_lookup, suppliers_name_lookup;
DROP FUNCTION supplier_name_key(text);
