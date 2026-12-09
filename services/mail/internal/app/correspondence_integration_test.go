package app

import "testing"

func TestCorrespondenceLimitsDetailsAndPreservesReadState(t *testing.T) {
	f, ctx := newSupervisionFixture(t)
	const self, team, outside = int64(7201), int64(7202), int64(7203)
	mine := f.seedEmployeeMail(t, self, "Customer request")
	theirs := f.seedEmployeeMail(t, team, "Colleague request")
	private := f.seedEmployeeMail(t, outside, "Outside department")
	if _, err := f.pool.Exec(ctx, `UPDATE email_inbound SET from_email='other@example.test' WHERE tenant_id=$1 AND id=$2`, f.tenantID, mine); err != nil {
		t.Fatal(err)
	}
	viewer := SupervisionViewer{EmployeeID: self, Name: "Reviewer"}
	filter := CorrespondenceFilter{CustomerID: 100, Emails: []string{"buyer@overseas.test"}, Linked: []int64{mine}, Employees: []int64{self, team}}
	rows, total, err := f.svc.ReadCorrespondence(ctx, f.tenantID, viewer, filter)
	if err != nil || total != 2 || len(rows) != 2 {
		t.Fatalf("expected two authorized messages, got %d: %v", total, err)
	}
	filter.Source, filter.ID = "mailbox", private
	if _, _, err := f.svc.ReadCorrespondence(ctx, f.tenantID, viewer, filter); err == nil {
		t.Fatal("opened mail outside the allowed employees")
	}
	filter.ID = theirs
	filter.Excluded = []int64{theirs}
	if _, _, err := f.svc.ReadCorrespondence(ctx, f.tenantID, viewer, filter); err == nil {
		t.Fatal("opened mail explicitly linked to another record")
	}
	filter.Excluded = nil
	rows, _, err = f.svc.ReadCorrespondence(ctx, f.tenantID, viewer, filter)
	if err != nil || len(rows) != 1 || rows[0].Body != "hello" {
		t.Fatalf("authorized message did not open: %v", err)
	}
	if f.isRead(t, theirs) || f.logCount(t, "OPEN") != 1 {
		t.Fatal("opening a colleague's mail must leave it unread and create one audit entry")
	}
}

func TestCorrespondenceRequiresActualRecipientAddress(t *testing.T) {
	addresses := map[string]bool{"buyer@example.test": true}
	if _, ok := correspondenceRecipient(addresses, `"buyer@example.test" <someone@example.test>`); ok {
		t.Fatal("display name must not grant access to a message")
	}
	contact, ok := correspondenceRecipient(addresses, `Other <someone@example.test>`, `"Chen, Amy" <BUYER@example.test>`)
	if !ok || contact.Name != "Chen, Amy" {
		t.Fatal("expected to match the actual CC recipient")
	}
}
