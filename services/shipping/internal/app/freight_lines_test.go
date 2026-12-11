package app

import (
	"context"
	"testing"
)

func TestFreightSpecsNegotiateAndGenerateIndependently(t *testing.T) {
	ctx, pool, tenant := deliveryTestDB(t)
	svc := New(pool, nil)
	svc.UseAccessControl(shippingQuoteTestScopes{manager: 3}, nil)
	a, b, m := Operator{ID: 1}, Operator{ID: 2}, Operator{ID: 3}
	var batch int64
	err := pool.QueryRow(ctx, `INSERT INTO contract_shipping_handoffs(tenant_id,contract_id,contract_no,contract_version_id,version_no,batch_no,currency,status,contract_incoterm,contract_delivery_date) VALUES($1,1,'QA',1,1,7,'USD','WAITING_REQUOTE','CFR','2027-01-25') RETURNING id`, tenant).Scan(&batch)
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO contract_shipping_handoff_cargo(tenant_id,handoff_id,contract_item_id,line_no,product_name,specification,quantity,uom_code) VALUES($1,$2,11,1,'Steel','3 mm',60,'MT'),($1,$2,12,2,'Steel','4 mm',40,'MT')`, tenant, batch)
	if err != nil {
		t.Fatal(err)
	}
	assertListed := func(want bool) {
		t.Helper()
		rows, err := svc.ReadHandoffs(ctx, tenant, "", true, a)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rows {
			if row.ID == batch {
				if !want {
					t.Fatalf("closed batch %d still in inquiry list", batch)
				}
				return
			}
		}
		if want {
			t.Fatalf("open batch %d missing from inquiry list", batch)
		}
	}
	assertListed(true)
	line := func(item int64, amount string) FreightLine {
		return FreightLine{ContractItemID: item, Amount: amount, LaycanStart: "2026-12-04", LaycanEnd: "2026-12-05"}
	}
	in := FinalRequoteInput{FinalForwarderID: 10, FinalForwarderName: "QA A", FinalCurrency: "USD", Lines: []FreightLine{line(11, "1200"), line(999, "1500")}}
	if _, e := svc.SaveFinalRequoteDraft(ctx, tenant, batch, in, a); e == nil {
		t.Fatal("foreign cargo accepted")
	}
	if r, e := svc.ListShippingRequoteOptions(ctx, tenant, batch, a); e != nil || len(r) != 0 {
		t.Fatal("partial quote save", r, e)
	}
	in.Lines[1] = line(12, "1500")
	descriptions := map[int64]string{11: "Keep dry", 12: "Label each coil"}
	for i, l := range in.Lines {
		description := descriptions[l.ContractItemID]
		in.Lines[i].CargoSupplement = &description
	}
	if _, err = svc.SaveFinalRequoteDraft(ctx, tenant, batch, in, a); err != nil {
		t.Fatal(err)
	}
	in.FinalForwarderID = 20
	in.FinalForwarderName = "QA B"
	in.FinalCurrency = "CNY"
	in.Lines = []FreightLine{line(12, "7000")}
	if _, err = svc.SaveFinalRequoteDraft(ctx, tenant, batch, in, b); err != nil {
		t.Fatal(err)
	}
	offersA, err := svc.ListShippingRequoteOptions(ctx, tenant, batch, a)
	if err != nil || len(offersA) != 2 {
		t.Fatal(offersA, err)
	}
	offersB, err := svc.ListShippingRequoteOptions(ctx, tenant, batch, b)
	if err != nil || len(offersB) != 1 {
		t.Fatal(offersB, err)
	}
	var offerA ShippingRequoteOption
	for _, o := range offersA {
		if o.ContractItemID == 11 {
			offerA = o
		}
	}
	for _, o := range []ShippingRequoteOption{offerA, offersB[0]} {
		change := NegotiationChange{Action: "assign", OptionID: o.ID, AssigneeID: m.ID, Instruction: o.ForwarderName}
		if err = svc.UpdateNegotiation(ctx, tenant, batch, change, m); err != nil {
			t.Fatal(err)
		}
		if err = svc.UpdateNegotiation(ctx, tenant, batch, change, m); err == nil {
			t.Fatal("double assignment for same specification")
		}
	}
	ids := map[int64]bool{}
	for _, owner := range []Operator{a, b} {
		tasks, e := svc.ListNegotiations(ctx, tenant, batch, owner)
		if e != nil || len(tasks) != 1 {
			t.Fatal(tasks, e)
		}
		n := tasks[0]
		if n.AssigneeID != n.Original.CreatedBy || n.Instruction != n.Original.ForwarderName {
			t.Fatal("assignment lost original quote owner or instruction", n)
		}
		if _, e = svc.SelectFinalRequoteDraft(ctx, tenant, batch, n.Original.ID, n.ID, m); e == nil {
			t.Fatal("draft before agreement")
		}
		change := NegotiationChange{Action: "complete", TaskID: n.ID, NegotiationTerms: NegotiationTerms{Amount: "900", LaycanStart: n.LaycanStart, LaycanEnd: n.LaycanEnd, Remark: "Agreed"}}
		if e = svc.UpdateNegotiation(ctx, tenant, batch, change, owner); e != nil {
			t.Fatal(e)
		}
		draft, e := svc.SelectFinalRequoteDraft(ctx, tenant, batch, n.Original.ID, n.ID, owner)
		if e != nil || draft.ID == batch || ids[draft.ID] || draft.InquiryParentID != batch || draft.BatchNo != 7 || len(draft.CargoItems) != 1 || draft.CargoItems[0].ContractItemID != n.Original.ContractItemID || draft.FinalCurrency != n.Original.Currency || draft.FinalForwarderID != n.Original.ForwarderID || draft.FinalFreightAmount != "900.00" {
			t.Fatal("incorrect split", draft, e)
		}
		snapshot, e := svc.GetContractHandoff(ctx, tenant, draft.ID)
		if e != nil || len(snapshot.CargoItems) != 1 || snapshot.ContractIncoterm != "CFR" || snapshot.ContractDeliveryDate != "2027-01-25" || snapshot.CargoItems[0].CargoSupplement != descriptions[n.Original.ContractItemID] {
			t.Fatalf("incorrect contract or cargo snapshot: %+v, %v", snapshot, e)
		}
		ids[draft.ID] = true
		assertListed(len(ids) < 2)
		// Simulate a later revision of the inquiry without changing the draft.
		if _, e = pool.Exec(ctx, `UPDATE shipping_cargo_descriptions SET supplement='Updated source' WHERE tenant_id=$1 AND handoff_id=$2 AND contract_item_id=$3`, tenant, batch, n.Original.ContractItemID); e != nil {
			t.Fatal(e)
		}
		saved, e := svc.GetContractHandoff(ctx, tenant, draft.ID)
		if e != nil || len(saved.CargoItems) != 1 || saved.CargoItems[0].CargoSupplement != descriptions[n.Original.ContractItemID] {
			t.Fatal("source revision changed existing draft", saved, e)
		}
		retry, e := svc.SelectFinalRequoteDraft(ctx, tenant, batch, n.Original.ID, n.ID, owner)
		if e != nil || retry.ID != draft.ID {
			t.Fatal("duplicate draft", retry, e)
		}
	}
	parent, e := svc.ReadHandoff(ctx, tenant, batch, true, a)
	if e != nil || len(parent.CargoItems) != 2 {
		t.Fatal(parent, e)
	}
	for _, c := range parent.CargoItems {
		if !c.QuoteClosed || (c.DraftHandoffID > 0) != (c.ContractItemID == 11) {
			t.Fatal("wrong draft visibility", c)
		}
	}

	// Withdrawing approval keeps the draft; withdrawing the draft reopens only its specification.
	tasks, err := svc.ListNegotiations(ctx, tenant, batch, a)
	if err != nil || len(tasks) != 1 {
		t.Fatal(tasks, err)
	}
	task := tasks[0]
	draft, err := svc.ReadHandoff(ctx, tenant, task.DraftID, false, a)
	if err != nil || !draft.CanWithdrawDraft || draft.OriginalFreightAmount != "1200.00" {
		t.Fatal(draft, err)
	}
	approvals := &draftWithdrawalRecorder{}
	svc.UseApprovals(approvals)
	pending, err := svc.SubmitFinalRequote(ctx, tenant, draft.ID, FinalRequoteInput{}, a)
	if err != nil {
		t.Fatal(err)
	}
	if err = svc.WithdrawShippingDraft(ctx, tenant, draft.ID, "PENDING_APPROVAL", pending.UpdatedAt, m); err == nil {
		t.Fatal("non-submitter withdrew approval")
	}
	if err = svc.WithdrawShippingDraft(ctx, tenant, draft.ID, "PENDING_APPROVAL", pending.UpdatedAt, a); err != nil || approvals.instance != pending.ApprovalInstanceID {
		t.Fatal(approvals, err)
	}
	restored, err := svc.ReadHandoff(ctx, tenant, draft.ID, false, a)
	if err != nil || restored.Status != "DRAFT" || restored.ApprovalInstanceID != 0 || restored.ID != draft.ID {
		t.Fatal(restored, err)
	}
	assertListed(false)
	if err = svc.WithdrawShippingDraft(ctx, tenant, draft.ID, "DRAFT", restored.UpdatedAt, b); err == nil {
		t.Fatal("foreign draft withdrawn")
	}
	if err = svc.WithdrawShippingDraft(ctx, tenant, draft.ID, "DRAFT", restored.UpdatedAt, a); err != nil {
		t.Fatal(err)
	}
	assertListed(true)
	parent, err = svc.ReadHandoff(ctx, tenant, batch, true, m)
	if err != nil || len(parent.CargoItems) != 2 {
		t.Fatal(parent, err)
	}
	for _, cargo := range parent.CargoItems {
		if cargo.QuoteClosed != (cargo.ContractItemID == 12) {
			t.Fatalf("withdrawing one draft changed availability of the wrong specification: %+v", cargo)
		}
	}
	taskRows, err := svc.ListNegotiations(ctx, tenant, batch, a)
	if err != nil || len(taskRows) != 1 || taskRows[0].Status != "ASSIGNED" || taskRows[0].DraftID != 0 || taskRows[0].Amount != "900.00" || taskRows[0].Remark != "Agreed" {
		t.Fatal(taskRows, err)
	}
	other, err := svc.ListNegotiations(ctx, tenant, batch, b)
	if err != nil || len(other) != 1 || other[0].Status != "GENERATED" {
		t.Fatal(other, err)
	}
	change := NegotiationChange{Action: "confirm_draft", TaskID: task.ID, OptionID: task.Original.ID, NegotiationTerms: NegotiationTerms{Amount: "850", Remark: "Revised"}}
	if err = svc.UpdateNegotiation(ctx, tenant, batch, change, a); err != nil {
		t.Fatal(err)
	}
	again, err := svc.ReadHandoff(ctx, tenant, draft.ID, false, a)
	if err != nil || again.Status != "DRAFT" || again.FinalFreightAmount != "850.00" || again.NegotiationRemark != "Revised" {
		t.Fatal(again, err)
	}
	assertListed(false)
	if err = svc.WithdrawShippingDraft(ctx, tenant, draft.ID, "DRAFT", restored.UpdatedAt, a); err == nil {
		t.Fatal("stale click withdrew regenerated draft")
	}
	resubmitted, err := svc.SubmitFinalRequote(ctx, tenant, again.ID, FinalRequoteInput{}, a)
	if err != nil || resubmitted.ID != draft.ID || resubmitted.Status != "PENDING_APPROVAL" || approvals.input.Amount != "850.00" {
		t.Fatal("resubmit revised draft", resubmitted, err)
	}
	if err := svc.ApplyRequoteApproval(ctx, tenant, draft.ID, resubmitted.ApprovalInstanceID, "REJECTED", "补齐资料", nil); err != nil {
		t.Fatal(err)
	}
	rejected, err := svc.ReadHandoff(ctx, tenant, draft.ID, false, a)
	if err != nil || rejected.Status != "DRAFT" || rejected.ReturnReason != "补齐资料" || rejected.FinalFreightAmount != "850.00" {
		t.Fatalf("rejected draft lost its reason or terms: %+v, %v", rejected, err)
	}
	assertListed(false)
	if err := svc.ApplyRequoteApproval(ctx, tenant, draft.ID, resubmitted.ApprovalInstanceID, "APPROVED", "", nil); err != nil {
		t.Fatal(err)
	}
	replayed, err := svc.GetContractHandoff(ctx, tenant, draft.ID)
	if err != nil || replayed.Status != "DRAFT" || replayed.ReturnReason != "补齐资料" {
		t.Fatalf("old decision changed the rejected draft: %+v, %v", replayed, err)
	}
}

func TestShippingSubmitterCanWithdrawWholeOrderApproval(t *testing.T) {
	ctx, pool, tenant := deliveryTestDB(t)
	svc := New(pool, nil)
	svc.UseAccessControl(shippingQuoteTestScopes{manager: 3}, nil)
	approvals := &draftWithdrawalRecorder{}
	svc.UseApprovals(approvals)
	var id int64
	err := pool.QueryRow(ctx, `INSERT INTO contract_shipping_handoffs
		(tenant_id,contract_id,contract_no,contract_version_id,version_no,batch_no,currency,status,final_forwarder_id,final_forwarder_name,final_currency,final_freight_amount)
		VALUES($1,1,'QA',1,1,1,'USD','DRAFT',1,'测试货代','USD',100) RETURNING id`, tenant).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	submitter := Operator{ID: 1, Name: "提交人"}
	pending, err := svc.SubmitFinalRequote(ctx, tenant, id, FinalRequoteInput{}, submitter)
	if err != nil {
		t.Fatal(err)
	}
	ownerView, err := svc.ReadHandoff(ctx, tenant, id, false, submitter)
	if err != nil || !ownerView.CanWithdrawApproval {
		t.Fatalf("submitter cannot see withdrawal for a whole order: %+v, %v", ownerView, err)
	}
	if err := svc.WithdrawShippingDraft(ctx, tenant, id, "PENDING_APPROVAL", pending.UpdatedAt, Operator{ID: 3}); err == nil {
		t.Fatal("an approver withdrew someone else's approval")
	}
	if err := svc.WithdrawShippingDraft(ctx, tenant, id, "PENDING_APPROVAL", pending.UpdatedAt, submitter); err != nil {
		t.Fatal(err)
	}
	draft, err := svc.ReadHandoff(ctx, tenant, id, false, submitter)
	if err != nil || draft.Status != "DRAFT" || draft.FinalFreightAmount != "100.00" || approvals.instance != pending.ApprovalInstanceID {
		t.Fatalf("whole draft wasn't restored: %+v, %v", draft, err)
	}
}

type draftWithdrawalRecorder struct {
	laycanApprovalRecorder
	instance int64
}

func (r *draftWithdrawalRecorder) Withdraw(_ context.Context, instance int64) error {
	r.instance = instance
	return nil
}
