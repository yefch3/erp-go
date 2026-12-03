-- +goose Up
CREATE FUNCTION customer_name_key(text) RETURNS text
LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE AS
'SELECT lower(btrim(regexp_replace(normalize($1, NFKC), ''[[:space:]]+'', '' '', ''g'')))';

CREATE INDEX customers_name_lookup ON customers (tenant_id,customer_name_key(name));
CREATE INDEX customers_en_lookup ON customers (tenant_id,customer_name_key(english_name));

CREATE TABLE customer_ownership_requests (
  id bigserial PRIMARY KEY,
  tenant_id bigint NOT NULL,
  applicant_id bigint NOT NULL,
  applicant_name text NOT NULL,
  name text NOT NULL,
  reason text NOT NULL,
  status text NOT NULL DEFAULT 'PENDING' CHECK(status IN ('PENDING','APPROVED','REJECTED')),
  selected_customer_id bigint REFERENCES customers(id) ON DELETE SET NULL,
  decision_reason text NOT NULL DEFAULT '',
  decided_by bigint,
  decided_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX customer_ownership_pending ON customer_ownership_requests
(tenant_id, applicant_id, customer_name_key(name)) WHERE status='PENDING';
CREATE INDEX customer_ownership_queue ON customer_ownership_requests (tenant_id,status,id);
-- Also protect imports, mail intake and subsequent renames.
-- +goose StatementBegin
CREATE FUNCTION guard_customer_name() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE previous_keys text[] := ARRAY[]::text[];
BEGIN
  IF TG_OP = 'UPDATE' THEN
    previous_keys := ARRAY[customer_name_key(OLD.name),customer_name_key(OLD.english_name)];
  END IF;
  IF EXISTS (SELECT FROM unnest(ARRAY[customer_name_key(NEW.name),customer_name_key(NEW.english_name)]) k
             WHERE k <> '' AND NOT (k = ANY(previous_keys))) THEN
    PERFORM pg_advisory_xact_lock(hashtextextended('customer-name:' || NEW.tenant_id::text,0));
    IF EXISTS (SELECT FROM customers c CROSS JOIN unnest(ARRAY[customer_name_key(NEW.name),customer_name_key(NEW.english_name)]) k
               WHERE c.tenant_id=NEW.tenant_id AND c.id<>NEW.id AND k<>'' AND NOT (k = ANY(previous_keys))
               AND k IN (customer_name_key(c.name),customer_name_key(c.english_name))) THEN
      RAISE EXCEPTION '该公司已建档' USING ERRCODE='23505', CONSTRAINT='customers_company_name';
    END IF;
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER customers_guard_name BEFORE INSERT OR UPDATE OF name,english_name ON customers
FOR EACH ROW EXECUTE FUNCTION guard_customer_name();
-- +goose Down
DROP TRIGGER customers_guard_name ON customers;
DROP FUNCTION guard_customer_name();
DROP TABLE customer_ownership_requests;
DROP INDEX customers_en_lookup, customers_name_lookup;
DROP FUNCTION customer_name_key(text);
