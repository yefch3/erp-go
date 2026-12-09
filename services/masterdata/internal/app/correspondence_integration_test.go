package app

import (
	"context"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/sgao19/erp-go/pkg/pgdb"
)

func TestCorrespondenceIdentityUsesUniqueEmailsAndCurrentAssignments(t *testing.T) {
	dsn := os.Getenv("MD_TEST_DSN")
	if dsn == "" {
		t.Skip("MD_TEST_DSN not set")
	}
	ctx := context.Background()
	pool, err := pgdb.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tenant := time.Now().UnixNano()
	defer func() {
		_, _ = pool.Exec(ctx, `DELETE FROM customer_owners WHERE tenant_id=$1`, tenant)
		_, _ = pool.Exec(ctx, `DELETE FROM customers WHERE tenant_id=$1`, tenant)
		_, _ = pool.Exec(ctx, `DELETE FROM suppliers WHERE tenant_id=$1`, tenant)
	}()
	var customer, supplier int64
	if err := pool.QueryRow(ctx, `INSERT INTO customers (tenant_id,code,name,company_email) VALUES ($1,'C-1','Test customer','shared@example.test') RETURNING id`, tenant).Scan(&customer); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO suppliers (tenant_id,code,name,contact_email) VALUES ($1,'S-1','Test supplier','shared@example.test') RETURNING id`, tenant).Scan(&supplier); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO customer_contacts (tenant_id,customer_id,name,email,additional_emails) VALUES ($1,$2,'Contact','Buyer@example.test',ARRAY['alias@example.test'])`, tenant, customer); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO customer_owners (tenant_id,customer_id,employee_id,employee_name,responsibility_code,end_date) VALUES ($1,$2,10,'Owner','SALES',CURRENT_DATE-1)`, tenant, customer); err != nil {
		t.Fatal(err)
	}
	svc := New(pool)
	identity, err := svc.CorrespondenceIdentity(ctx, tenant, 10, "customer", customer)
	if err != nil || identity.Assigned || !slices.Equal(identity.Emails, []string{"alias@example.test", "buyer@example.test"}) {
		t.Fatalf("unexpected customer match: %+v, %v", identity, err)
	}
	identity, err = svc.CorrespondenceIdentity(ctx, tenant, 10, "supplier", supplier)
	if err != nil || len(identity.Emails) != 0 {
		t.Fatalf("ambiguous supplier email matched: %+v, %v", identity, err)
	}
}
