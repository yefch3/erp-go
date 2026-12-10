package app

import (
	"context"
	"sync"
	"testing"
)

type shippingAdminTestDirectory struct{ stubDirectory }

func (shippingAdminTestDirectory) IsSuperAdmin(_ context.Context, id int64) (bool, error) {
	return id == 91, nil
}

type shippingQuoteTestScopes struct{ manager int64 }

func (s shippingQuoteTestScopes) VisibleEmployees(_ context.Context, id int64, module string) (Visibility, error) {
	return Visibility{All: (module == "shipping" && id == s.manager) || (module == "shipping_execution_quote" && (id == s.manager || id == 90 || id == 92))}, nil
}
func (s shippingQuoteTestScopes) CheckPermission(_ context.Context, id int64, permission string) (bool, error) {
	return (permission == "shipping:negotiation:delegate" && (id == 92 || id == 93)) || (permission == "shipping:schedule:write" && (id == 1 || id == 2)) || id == s.manager || (id == 80 && permission == "shipping:order:handle") || (id == 81 && permission == "shipping:order:approve"), nil
}

func TestShippingApprovalPermissionSurfacesPendingOrders(t *testing.T) {
	svc := New(nil, nil)
	svc.UseAccessControl(shippingQuoteTestScopes{manager: 3}, nil)
	orders := []ContractHandoff{
		{ID: 1, Status: "PENDING_APPROVAL", FinalForwarderName: "货代"},
		{ID: 2, Status: "DRAFT"},
		{ID: 3, Status: "APPROVED"},
	}
	got, err := svc.orderReads(context.Background(), orders, Operator{ID: 81})
	if err != nil || len(got) != 1 || got[0].ID != orders[0].ID || got[0].FinalForwarderName != orders[0].FinalForwarderName {
		t.Fatalf("approval role should see pending order details: %+v, %v", got, err)
	}
	got, err = svc.orderReads(context.Background(), orders, Operator{ID: 82})
	if err != nil || len(got) != 0 {
		t.Fatalf("unrelated employee received orders: %+v, %v", got, err)
	}
}

func TestShippingNegotiationDelegateAuthorization(t *testing.T) {
	svc := New(nil, nil)
	svc.UseAccessControl(shippingQuoteTestScopes{manager: 3}, nil)
	svc.UseDirectory(shippingAdminTestDirectory{})
	for _, tc := range []struct {
		id   int64
		want bool
	}{{91, true}, {92, true}, {90, false}, {93, false}, {1, false}} {
		got, err := svc.canDelegateNegotiation(context.Background(), Operator{ID: tc.id})
		if err != nil || got != tc.want {
			t.Errorf("employee %d: got %v, err %v", tc.id, got, err)
		}
	}
}

func TestShippingQuoteVisibilityAndConcurrentSelection(t *testing.T) {
	ctx, pool, tenant := deliveryTestDB(t)
	svc := New(pool, nil)
	svc.UseAccessControl(shippingQuoteTestScopes{manager: 3}, nil)
	var id int64
	if err := pool.QueryRow(ctx, `INSERT INTO contract_shipping_handoffs(tenant_id,contract_id,contract_no,contract_version_id,version_no,batch_no,currency,status) VALUES($1,1,'QA',1,1,1,'USD','WAITING_REQUOTE') RETURNING id`, tenant).Scan(&id); err != nil {
		t.Fatal(err)
	}
	a, b, m := Operator{ID: 1}, Operator{ID: 2}, Operator{ID: 3}
	quote := FinalRequoteInput{FinalForwarderID: 1, FinalForwarderName: "QA", FinalCurrency: "USD", FinalFreightAmount: "100", LaycanStart: "2026-12-01", LaycanEnd: "2026-12-02", Remark: "A"}
	for _, op := range []Operator{a, b} {
		if _, err := svc.SaveFinalRequoteDraft(ctx, tenant, id, quote, op); err != nil {
			t.Fatal(err)
		}
		quote.Remark = "B"
	}
	own, err := svc.ListShippingRequoteOptions(ctx, tenant, id, a)
	if err != nil || len(own) != 1 || own[0].Remark != "A" {
		t.Fatalf("own quotes %v %v", own, err)
	}
	all, err := svc.ListShippingRequoteOptions(ctx, tenant, id, m)
	if err != nil || len(all) != 2 {
		t.Fatalf("manager: %v %v", all, err)
	}
	for _, op := range []Operator{b, m} {
		quote.OptionID = own[0].ID
		if _, err = svc.SaveFinalRequoteDraft(ctx, tenant, id, quote, op); err == nil {
			t.Fatal("foreign update")
		}
		if err = svc.DeleteShippingRequoteOption(ctx, tenant, id, quote.OptionID, op); err == nil {
			t.Fatal("foreign delete")
		}
	}
	svc.UseDirectory(shippingAdminTestDirectory{})
	admin := Operator{ID: 91}
	quote.OptionID = own[0].ID
	quote.Remark = "admin edit"
	if _, err = svc.SaveFinalRequoteDraft(ctx, tenant, id, quote, admin); err != nil {
		t.Fatal(err)
	}
	edited, err := svc.ListShippingRequoteOptions(ctx, tenant, id, a)
	if err != nil || len(edited) != 1 || edited[0].Remark != "admin edit" || edited[0].CreatedBy != a.ID {
		t.Fatal(edited, err)
	}
	quote.OptionID = 0
	if _, err = svc.SaveFinalRequoteDraft(ctx, tenant, id, quote, a); err != nil {
		t.Fatal(err)
	}
	extra, err := svc.ListShippingRequoteOptions(ctx, tenant, id, a)
	if err != nil || len(extra) != 2 {
		t.Fatal(extra, err)
	}
	for _, o := range extra {
		if o.ID != own[0].ID {
			if err = svc.DeleteShippingRequoteOption(ctx, tenant, id, o.ID, admin); err != nil {
				t.Fatal(err)
			}
		}
	}
	quote.OptionID = own[0].ID
	chg := NegotiationChange{Action: "assign", OptionID: own[0].ID, AssigneeID: a.ID, Instruction: "Target 90"}
	for _, op := range []Operator{b, {ID: 90}} {
		if err = svc.UpdateNegotiation(ctx, tenant, id, chg, op); err == nil {
			t.Fatal("unauthorized assignment")
		}
	}
	if err = svc.UpdateNegotiation(ctx, tenant, id, chg, m); err != nil {
		t.Fatal(err)
	}
	if err = svc.UpdateNegotiation(ctx, tenant, id, chg, m); err == nil {
		t.Fatal("duplicate assignment")
	}
	tasks, err := svc.ListNegotiations(ctx, tenant, id, a)
	if err != nil || len(tasks) != 1 {
		t.Fatal(tasks, err)
	}
	previous := tasks[0]
	if err = svc.UpdateNegotiation(ctx, tenant, id, NegotiationChange{Action: "cancel", TaskID: previous.ID}, m); err != nil {
		t.Fatal(err)
	}
	if err = svc.UpdateNegotiation(ctx, tenant, id, chg, m); err != nil {
		t.Fatal(err)
	}
	tasks, err = svc.ListNegotiations(ctx, tenant, id, a)
	if err != nil || len(tasks) != 2 || tasks[1].Status != "CANCELLED" {
		t.Fatal(tasks, err)
	}
	if _, err = svc.SelectFinalRequoteDraft(ctx, tenant, id, own[0].ID, previous.ID, m); err == nil {
		t.Fatal("cancelled task generated a draft")
	}
	task := tasks[0]
	hidden, err := svc.ListNegotiations(ctx, tenant, id, b)
	if err != nil || len(hidden) != 0 {
		t.Fatal("foreign task", hidden, err)
	}
	if _, err = svc.SelectFinalRequoteDraft(ctx, tenant, id, own[0].ID, task.ID, m); err == nil {
		t.Fatal("generated without completed negotiation")
	}
	complete := NegotiationChange{Action: "complete", TaskID: task.ID, NegotiationTerms: NegotiationTerms{Amount: "90", LaycanStart: quote.LaycanStart, LaycanEnd: quote.LaycanEnd, Remark: "Agreed"}}
	if err = svc.UpdateNegotiation(ctx, tenant, id, complete, b); err == nil {
		t.Fatal("foreign completion")
	}
	for _, operator := range []Operator{{ID: 90}, {ID: 93}} {
		if err = svc.UpdateNegotiation(ctx, tenant, id, complete, operator); err == nil {
			t.Fatal("delegation requires scope and permission", operator.ID)
		}
	}
	details := NegotiationChange{Action: "confirm_draft", TaskID: task.ID, OptionID: own[0].ID,
		NegotiationTerms: NegotiationTerms{Amount: "89", Remark: "Draft note"}}
	if err := svc.UpdateNegotiation(ctx, tenant, id, details, b); err == nil {
		t.Fatal("foreign bidder confirmed a draft")
	}
	var group sync.WaitGroup
	for i := 0; i < 2; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			if err := svc.UpdateNegotiation(ctx, tenant, id, details, Operator{ID: 92}); err != nil {
				t.Error(err)
				return
			}
			draft, e := svc.SelectFinalRequoteDraft(ctx, tenant, id, own[0].ID, task.ID, m)
			if e != nil || draft.ID != id || draft.Status != "DRAFT" || draft.Remark != "admin edit" || draft.NegotiationRemark != "Draft note" || draft.FinalFreightAmount != "89.00" || draft.LaycanStart != quote.LaycanStart || draft.LaycanEnd != quote.LaycanEnd {
				t.Errorf("draft: %v %v", draft, e)
			}
		}()
	}
	group.Wait()
	for _, op := range []Operator{a, m, {ID: 80}} {
		if _, err = svc.ReadHandoff(ctx, tenant, id, false, op); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = svc.ReadHandoff(ctx, tenant, id, false, b); err == nil {
		t.Fatal("losing bidder saw order")
	}
	closed, err := svc.ReadHandoff(ctx, tenant, id, true, b)
	if err != nil || closed.VisibleQuoteCount != 1 || closed.CanOpenOrder || closed.Remark != "" || closed.FinalFreightAmount != "" {
		t.Fatalf("closed inquiry: %v %v", closed, err)
	}
	downstream, err := svc.ListShippingRequoteOptions(ctx, tenant, id, Operator{ID: 80})
	if err != nil || len(downstream) != 0 {
		t.Fatal("downstream candidate list", downstream, err)
	}
}
