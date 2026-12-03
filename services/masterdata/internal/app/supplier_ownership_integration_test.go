package app

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	md "github.com/sgao19/erp-go/gen/go/erp/masterdata/v1"
	"github.com/sgao19/erp-go/pkg/pgdb"
)

func TestSupplierSharedOwnership(t *testing.T) {
	dsn := os.Getenv("MD_TEST_DSN")
	if dsn == "" {
		t.Skip("requires MD_TEST_DSN")
	}
	ctx := context.Background()
	pool, err := pgdb.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	svc := New(pool)
	tenant := time.Now().UnixNano()
	defer func() {
		for _, table := range []string{"supplier_ownership_requests", "supplier_change_logs", "supplier_owners", "suppliers", "number_sequences", "number_rules"} {
			if _, err := pool.Exec(ctx, "DELETE FROM "+table+" WHERE tenant_id=$1", tenant); err != nil {
				t.Error(err)
			}
		}
	}()
	const name = "ＡＣＭＥ　Tools"
	var wg sync.WaitGroup
	ids := make(chan int64, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s, err := svc.CreateSupplier(ctx, tenant, SupplierInput{NameZh: name, OperatorID: 1, OperatorName: "Original"})
			if err == nil {
				ids <- s.ID
			}
		}()
	}
	wg.Wait()
	close(ids)
	if len(ids) != 1 {
		t.Fatalf("concurrent creates: %d succeeded", len(ids))
	}
	id := <-ids
	employee := WithSupplierAccess(ctx, 2)
	lookup, err := svc.LookupSupplierName(employee, tenant, 2, " acme   tools ")
	if err != nil || !lookup.GetExists() || len(lookup.GetAccessible()) != 0 {
		t.Fatalf("private lookup: %v %v", lookup, err)
	}
	other, err := svc.LookupSupplierName(employee, tenant+1, 2, name)
	if err != nil || other.Exists {
		t.Fatalf("tenant isolation: %v %v", other, err)
	}
	apply := func() int64 {
		t.Helper()
		r, err := svc.ApplyOwnership(employee, tenant, 2, "New owner", "acme tools", "")
		if err != nil {
			t.Fatal(err)
		}
		return r.RequestId
	}
	request := apply()
	if apply() != request {
		t.Fatal("duplicate pending request")
	}
	decide := func(actor int64, approve bool, reason string, target int64) error {
		_, err := svc.DecideOwnership(ctx, tenant, actor, "Reviewer", &md.DecideSupplierOwnershipRequest{RequestId: request, SelectedSupplierId: target, Approve: approve, Reason: reason})
		return err
	}
	if decide(2, true, "", id) == nil || decide(3, false, "", 0) == nil || decide(3, true, "", id+1) == nil {
		t.Fatal("invalid decision allowed")
	}
	if err = decide(3, false, "请补充业务原因", 0); err != nil {
		t.Fatal(err)
	}
	mine, err := svc.ListOwnership(employee, tenant, 2, false)
	if err != nil || len(mine.Requests) != 1 || mine.Requests[0].DecisionReason == "" {
		t.Fatalf("rejected history: %v %v", mine, err)
	}
	request = apply()
	// Historical duplicates can predate name checks. Reviewers must select
	// one archive; approval must not grant access to both records.
	if _, err = pool.Exec(ctx, "INSERT INTO suppliers (tenant_id,code,name) VALUES ($1,'LEGACY-DUP',$2)", tenant, name); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.UpdateSupplier(WithSupplierAccess(ctx, 1), tenant, id, SupplierInput{NameZh: name, Remark: "legacy profile update", OperatorID: 1}); err != nil {
		t.Fatalf("maintain original archive: %v", err)
	}
	queue, err := svc.ListOwnership(ctx, tenant, 3, true)
	if err != nil || len(queue.Requests) != 1 || len(queue.Requests[0].Candidates) != 2 {
		t.Fatalf("queue: %v %v", queue, err)
	}
	if err = decide(3, true, "", id); err != nil {
		t.Fatal(err)
	}
	if decide(4, true, "", id) == nil {
		t.Fatal("duplicate decision")
	}
	lookup, err = svc.LookupSupplierName(employee, tenant, 2, name)
	if err != nil || len(lookup.Accessible) != 1 || lookup.Accessible[0].Id != id {
		t.Fatalf("approved access: %v %v", lookup, err)
	}
	var primary int64
	if err = pool.QueryRow(ctx, "SELECT employee_id FROM supplier_owners WHERE tenant_id=$1 AND supplier_id=$2 AND is_primary", tenant, id).Scan(&primary); err != nil || primary != 1 {
		t.Fatalf("primary: %d %v", primary, err)
	}
	_, imported, issues, err := svc.ImportSuppliers(ctx, tenant, []SupplierImportRow{{NameEn: "acme tools"}, {NameEn: "Other factory"}}, true, 1, "Original")
	if err != nil || imported != 1 || len(issues) != 1 {
		t.Fatalf("mixed import: %d %v %v", imported, issues, err)
	}
}
