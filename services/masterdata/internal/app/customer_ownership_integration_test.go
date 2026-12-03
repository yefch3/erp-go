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

func TestCustomerSharedOwnership(t *testing.T) {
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
		for _, table := range []string{"customer_ownership_requests", "customer_change_logs", "customer_owners", "customers", "number_sequences", "number_rules"} {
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
			s, _, err := svc.CreateCustomer(ctx, tenant, CustomerInput{Currency: "USD", Name: name, OperatorID: 1, OperatorName: "Original"})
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
	employee := WithCustomerAccess(ctx, 2)
	lookup, err := svc.LookupCustomerName(employee, tenant, 2, " acme   tools ")
	if err != nil || !lookup.GetExists() || len(lookup.GetAccessible()) != 0 {
		t.Fatalf("private lookup: %v %v", lookup, err)
	}
	other, err := svc.LookupCustomerName(employee, tenant+1, 2, name)
	if err != nil || other.Exists {
		t.Fatalf("tenant isolation: %v %v", other, err)
	}
	apply := func() int64 {
		t.Helper()
		r, err := svc.ApplyCustomerOwnership(employee, tenant, 2, "New owner", "acme tools", "")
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
		_, err := svc.DecideCustomerOwnership(ctx, tenant, actor, "Reviewer", &md.DecideCustomerOwnershipRequest{RequestId: request, SelectedCustomerId: target, Approve: approve, Reason: reason})
		return err
	}
	if decide(2, true, "", id) == nil || decide(3, false, "", 0) == nil || decide(3, true, "", id+1) == nil {
		t.Fatal("invalid decision allowed")
	}
	if err = decide(3, false, "请补充业务原因", 0); err != nil {
		t.Fatal(err)
	}
	mine, err := svc.ListCustomerOwnership(employee, tenant, 2, false)
	if err != nil || len(mine.Requests) != 1 || mine.Requests[0].DecisionReason == "" {
		t.Fatalf("rejected history: %v %v", mine, err)
	}
	request = apply()
	queue, err := svc.ListCustomerOwnership(ctx, tenant, 3, true)
	if err != nil || len(queue.Requests) != 1 || len(queue.Requests[0].Candidates) != 1 {
		t.Fatalf("queue: %v %v", queue, err)
	}
	if err = decide(3, true, "", id); err != nil {
		t.Fatal(err)
	}
	if decide(4, true, "", id) == nil {
		t.Fatal("duplicate decision")
	}
	lookup, err = svc.LookupCustomerName(employee, tenant, 2, name)
	if err != nil || len(lookup.Accessible) != 1 || lookup.Accessible[0].Id != id {
		t.Fatalf("approved access: %v %v", lookup, err)
	}
	var primary int64
	if err = pool.QueryRow(ctx, "SELECT employee_id FROM customer_owners WHERE tenant_id=$1 AND customer_id=$2 AND is_primary", tenant, id).Scan(&primary); err != nil || primary != 1 {
		t.Fatalf("primary: %d %v", primary, err)
	}
}
