package app

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/sgao19/erp-go/pkg/pgdb"
)

func TestCustomerTypeLabels(t *testing.T) {
	for raw, want := range map[string]string{
		"潜在客户": "PROSPECT", "Potential Customer（潜在客户）": "PROSPECT", "Cliente potencial": "PROSPECT",
		"Importer 进口商": "IMPORTER", "经销商 / Distributor": "DISTRIBUTOR", "Cliente final": "END_CUSTOMER",
		"END_CUSTOMER": "END_CUSTOMER", "Agente": "AGENT", "其他": "OTHER", "Custom-B": "Custom-B",
	} {
		if got := canonicalCustomerType(raw); got != want {
			t.Errorf("%q: got %q, want %q", raw, got, want)
		}
	}
}

func TestCustomerTypeFilter(t *testing.T) {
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
	_, err = pool.Exec(ctx, `INSERT INTO customers (tenant_id,code,name,customer_type,business_status) VALUES
 ($1,'A','First','','PROSPECT'),
 ($1,'B','Second','Potential Customer（潜在客户）','COOPERATING'),
 ($1,'C','Third','Importer 进口商','PROSPECT'),
 ($1,'D','Fourth','','COOPERATING'),
 ($1,'E','Fifth','CUSTOM','PROSPECT')`, tenant)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := pool.Exec(ctx, "DELETE FROM customers WHERE tenant_id=$1", tenant); err != nil {
			t.Errorf("clean up test customers: %v", err)
		}
	}()
	svc := New(pool)
	for _, tc := range []struct {
		filter, status string
		total          int64
		want           string
	}{
		{"PROSPECT", "", 2, ""},
		{"潜在客户", "PROSPECT", 1, ""},
		{"Cliente potencial", "COOPERATING", 1, "PROSPECT"},
		{"IMPORTER", "", 1, "IMPORTER"},
		{"CUSTOM", "", 1, "CUSTOM"},
	} {
		rows, total, err := svc.ListCustomers(ctx, tenant, "", "", "", tc.filter, tc.status, "", 0, 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		if total != tc.total || len(rows) != 1 || (total == 1 && rows[0].CustomerType != tc.want) {
			t.Errorf("%+v: got total=%d rows=%+v", tc, total, rows)
		}
	}
}
