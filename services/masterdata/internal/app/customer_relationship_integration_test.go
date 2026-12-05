package app

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/sgao19/erp-go/pkg/pgdb"
)

func TestMailingContactSuggestions(t *testing.T) {
	dsn := os.Getenv("MD_TEST_DSN")
	if dsn == "" {
		t.Skip("MD_TEST_DSN not set; skipping DB-backed test")
	}
	ctx := context.Background()
	pool, err := pgdb.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	svc := New(pool)
	tenant := time.Now().UnixNano() / 1000
	defer func() {
		_, _ = pool.Exec(ctx, "DELETE FROM customer_owners WHERE tenant_id=$1", tenant)
		_, _ = pool.Exec(ctx, "DELETE FROM customers WHERE tenant_id=$1", tenant)
	}()
	customer := func(code, name, shortName string, owner int64) int64 {
		t.Helper()
		var id int64
		err := pool.QueryRow(ctx, "INSERT INTO customers(tenant_id, code, name, short_name) VALUES ($1,$2,$3,$4) RETURNING id",
			tenant, code, name, shortName).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, "INSERT INTO customer_owners(tenant_id, customer_id, employee_id, employee_name, responsibility_code) VALUES ($1,$2,$3,'Sales','SALES')",
			tenant, id, owner); err != nil {
			t.Fatal(err)
		}
		return id
	}
	contact := func(id int64, name, email, permission string) {
		t.Helper()
		if _, err := pool.Exec(ctx, "INSERT INTO customer_contacts(tenant_id, customer_id, name, email, email_permission) VALUES ($1,$2,$3,$4,$5)",
			tenant, id, name, email, permission); err != nil {
			t.Fatal(err)
		}
	}

	first := customer("FIRST", "AAA Services", "", 1)
	second := customer("SECOND", "ZZZ Services", "", 1)
	company := customer("COMPANY", "Boreal Trading", "Alex Supplies", 1)
	private := customer("PRIVATE", "Private Customer", "", 2)
	for i := range 15 {
		contact(first, fmt.Sprintf("Support Alex %d", i), fmt.Sprintf("support%d@example.com", i), "ALLOWED")
	}
	contact(first, "Alex Finance", "shared@example.com", "ALLOWED")
	contact(second, "Alex Logistics", "SHARED@example.com", "ALLOWED")
	contact(second, "Alex", "exact@example.com", "ALLOWED")
	contact(second, "Alex", "other@example.com", "ALLOWED")
	contact(company, "Purchasing", "buyer@example.com", "ALLOWED")
	contact(first, "Alex Opted Out", "blocked@example.com", "OPTED_OUT")
	contact(private, "Alex", "private@example.com", "ALLOWED")
	contact(first, "Ops%_Europe", "literal@example.com", "ALLOWED")
	contact(first, "OpsXXEurope", "wildcard@example.com", "ALLOWED")

	ownerCtx := WithCustomerAccess(ctx, 1)
	rows, err := svc.ListMailingContacts(ownerCtx, tenant, " alex ", nil, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 12 || rows[0].Email != "exact@example.com" || rows[1].Email != "other@example.com" {
		t.Fatalf("want 12 suggestions starting with both exact names, got %#v", rows)
	}
	if rows[2].Email != "shared@example.com" || rows[3].Email != "buyer@example.com" {
		t.Fatalf("contact and company prefixes must precede substring matches: %#v", rows)
	}
	if row := rows[2]; row.ContactID != 0 || row.Name != "" || row.CustomerID != 0 || row.CustomerName != "" {
		t.Fatalf("shared address must not resolve to either identity: %#v", row)
	}
	rows, err = svc.ListMailingContacts(ownerCtx, tenant, "alex logistics", nil, true)
	if err != nil || len(rows) != 1 || rows[0].CustomerID != second {
		t.Fatalf("unambiguous name must retain its customer: rows=%#v, err=%v", rows, err)
	}
	rows, err = svc.ListMailingContacts(ownerCtx, tenant, "ops%_", nil, true)
	if err != nil || len(rows) != 1 || rows[0].Email != "literal@example.com" {
		t.Fatalf("wildcard characters must be literal in suggestions: rows=%#v, err=%v", rows, err)
	}
	rows, err = svc.ListMailingContacts(ownerCtx, tenant, "shared@example.com", nil, false)
	if err != nil || len(rows) != 2 || rows[0].CustomerID != first || rows[1].CustomerID != second {
		t.Fatalf("book must retain both records in company order: rows=%#v, err=%v", rows, err)
	}
	for _, keyword := range []string{"blocked", "private", ""} {
		rows, err = svc.ListMailingContacts(ownerCtx, tenant, keyword, nil, true)
		if err != nil || len(rows) != 0 {
			t.Fatalf("want no suggestions for %q: rows=%#v, err=%v", keyword, rows, err)
		}
	}

	rows, err = svc.ListMailingContactsByEmails(ownerCtx, tenant, []string{
		" BUYER@EXAMPLE.COM ", "buyer@example.com", "buyer", "%", "blocked@example.com", "private@example.com",
	}, nil)
	if err != nil || len(rows) != 1 || rows[0].Email != "buyer@example.com" || rows[0].Name != "Purchasing" || rows[0].CustomerID != company {
		t.Fatalf("exact lookup must only return the accessible, opted-in address: rows=%#v, err=%v", rows, err)
	}

	contact(company, "Receiving", "Shared@example.com", "ALLOWED")
	rows, err = svc.ListMailingContactsByEmails(ownerCtx, tenant, []string{"shared@example.com"}, nil)
	if err != nil || len(rows) != 1 || !strings.EqualFold(rows[0].Email, "shared@example.com") || rows[0].ContactID != 0 || rows[0].CustomerID != 0 || rows[0].Name != "" {
		t.Fatalf("exact lookup must not guess between matching customer identities: rows=%#v, err=%v", rows, err)
	}

	rows, err = svc.ListMailingContactsByEmails(ownerCtx, tenant, []string{" "}, nil)
	if err != nil || len(rows) != 0 {
		t.Fatalf("a blank lookup must not list the address book: rows=%#v, err=%v", rows, err)
	}

	addresses := make([]string, 0, 15)
	for i := range 15 {
		addresses = append(addresses, fmt.Sprintf("support%d@example.com", i))
	}
	rows, err = svc.ListMailingContactsByEmails(ownerCtx, tenant, addresses, nil)
	if err != nil || len(rows) != 12 {
		t.Fatalf("exact lookup must be capped at 12: rows=%#v, err=%v", rows, err)
	}
}

// TestCustomerRelationshipLifecycle 覆盖 B2 最容易出错的三件事：主要联系人唯一、
// 同员工同职责不能重复，以及每次关系变化都能在客户历史中追溯。
func TestCustomerRelationshipLifecycle(t *testing.T) {
	dsn := os.Getenv("MD_TEST_DSN")
	if dsn == "" {
		t.Skip("MD_TEST_DSN not set; skipping DB-backed test")
	}
	ctx := context.Background()
	pool, err := pgdb.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	svc := New(pool)
	customer, _, err := svc.CreateCustomer(ctx, 1, CustomerInput{Name: "Relationship Lifecycle Probe", CountryCode: "CN"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = pool.Exec(ctx, "DELETE FROM customer_change_logs WHERE tenant_id=1 AND customer_id=$1", customer.ID)
		_, _ = pool.Exec(ctx, "DELETE FROM customer_owners WHERE tenant_id=1 AND customer_id=$1", customer.ID)
		_, _ = pool.Exec(ctx, "DELETE FROM customer_contacts WHERE tenant_id=1 AND customer_id=$1", customer.ID)
		_, _ = pool.Exec(ctx, "DELETE FROM customers WHERE tenant_id=1 AND id=$1", customer.ID)
	}()

	first, err := svc.CreateCustomerContact(ctx, 1, customer.ID, CustomerContactInput{Name: "Alice", Email: "alice@example.com", IsPrimary: true, OperatorID: 9, OperatorName: "测试员"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.CreateCustomerContact(ctx, 1, customer.ID, CustomerContactInput{Name: "Bob", IsPrimary: true, OperatorID: 9, OperatorName: "测试员"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateCustomerContact(ctx, 1, customer.ID, CustomerContactInput{
		Name: "Opted Out", Email: "optedout@example.com", EmailPermission: "OPTED_OUT",
		OperatorID: 9, OperatorName: "测试员",
	}); err != nil {
		t.Fatal(err)
	}
	mailingContacts, err := svc.ListMailingContacts(ctx, 1, "optedout", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(mailingContacts) != 0 {
		t.Fatalf("opted-out contact leaked into mail picker: %#v", mailingContacts)
	}
	contacts, err := svc.ListCustomerContactsDetailed(ctx, 1, customer.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(contacts) != 3 || contacts[0].ID != second.ID || !contacts[0].IsPrimary || contacts[1].ID != first.ID || contacts[1].IsPrimary {
		t.Fatalf("primary contact switch failed: %#v", contacts)
	}
	if _, err := svc.UpdateCustomerProfile(ctx, 1, customer.ID, CustomerProfileInput{BusinessStatus: "COOPERATING"}); err == nil {
		t.Fatal("customer without owner should not become cooperating")
	}

	owner, err := svc.CreateCustomerOwner(ctx, 1, customer.ID, CustomerOwnerInput{EmployeeID: 77, EmployeeName: "王业务", ResponsibilityCode: "SALES", IsPrimary: true, OperatorID: 9, OperatorName: "测试员"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateCustomerOwner(ctx, 1, customer.ID, CustomerOwnerInput{EmployeeID: 77, EmployeeName: "王业务", ResponsibilityCode: "SALES"}); err == nil {
		t.Fatal("duplicate owner responsibility should be rejected")
	}
	secondOwner, err := svc.CreateCustomerOwner(ctx, 1, customer.ID, CustomerOwnerInput{EmployeeID: 88, EmployeeName: "李跟单", ResponsibilityCode: "FOLLOW_UP", OperatorID: 9, OperatorName: "测试员"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UpdateCustomerOwner(ctx, 1, customer.ID, secondOwner.ID, CustomerOwnerInput{
		ResponsibilityCode: "FINANCE", StartDate: "2026-08-12", IsPrimary: true,
		OperatorID: 9, OperatorName: "测试员",
	}); err != nil {
		t.Fatalf("update owner and switch primary: %v", err)
	}
	owners, err := svc.ListCustomerOwners(ctx, 1, customer.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	primaryCount := 0
	for _, candidate := range owners {
		if candidate.IsPrimary {
			primaryCount++
			if candidate.ID != secondOwner.ID || candidate.ResponsibilityCode != "FINANCE" {
				t.Fatalf("unexpected primary owner after update: %#v", candidate)
			}
		}
		if candidate.ID == owner.ID && candidate.IsPrimary {
			t.Fatal("previous primary owner was not cleared")
		}
	}
	if primaryCount != 1 {
		t.Fatalf("expected exactly one primary owner, got %d", primaryCount)
	}
	if _, err := svc.UpdateCustomerProfile(ctx, 1, customer.ID, CustomerProfileInput{BusinessStatus: "COOPERATING", OperatorID: 9, OperatorName: "测试员"}); err != nil {
		t.Fatalf("customer with country and owner should become cooperating: %v", err)
	}
	if err := svc.DeactivateCustomerOwner(ctx, 1, customer.ID, owner.ID, "", 9, "测试员"); err != nil {
		t.Fatal(err)
	}
	changes, total, err := svc.ListCustomerChanges(ctx, 1, customer.ID, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if total < 4 || len(changes) < 4 {
		t.Fatalf("expected relationship history, total=%d rows=%d", total, len(changes))
	}
}

// TestCustomerImportAllOrNothing 确认预检和正式导入使用同一套规则，
// 任意一行错误时整批数据都不会写入数据库。
func TestCustomerImportAllOrNothing(t *testing.T) {
	dsn := os.Getenv("MD_TEST_DSN")
	if dsn == "" {
		t.Skip("MD_TEST_DSN not set; skipping DB-backed test")
	}
	ctx := context.Background()
	pool, err := pgdb.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	svc := New(pool)
	rows := []CustomerImportRow{
		{Code: "B2-IMPORT-OK", Name: "B2 Import Valid Probe", CountryCode: "US"},
		{Code: "B2-IMPORT-BAD", Name: "B2 Import Invalid Probe", CountryCode: "USA"},
	}
	verdicts, imported, err := svc.ImportCustomers(ctx, 1, rows, nil, false, 9, "测试员")
	if err != nil {
		t.Fatal(err)
	}
	if imported != 0 || len(verdicts) != 2 || !verdicts[0].OK || verdicts[1].OK {
		t.Fatalf("unexpected import verdicts: imported=%d verdicts=%#v", imported, verdicts)
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM customers WHERE tenant_id=1 AND code IN ('B2-IMPORT-OK','B2-IMPORT-BAD')").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("invalid batch wrote %d customer rows", count)
	}
}

func TestCustomerImportCreatesDynamicFieldsAtomically(t *testing.T) {
	dsn := os.Getenv("MD_TEST_DSN")
	if dsn == "" {
		t.Skip("MD_TEST_DSN not set; skipping DB-backed test")
	}
	ctx := context.Background()
	pool, err := pgdb.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	svc := New(pool)
	rows := []CustomerImportRow{{Code: "B2-DYNAMIC-FIELD", Name: "Dynamic Field Probe", CustomFields: map[string]string{"column_2": "A级"}}}
	mappings := []CustomerImportFieldMapping{{SourceKey: "column_2", DisplayName: "客户等级", Aliases: []string{"等级"}}}
	if _, imported, err := svc.ImportCustomers(ctx, 1, rows, mappings, true, 9, "测试员"); err != nil || imported != 0 {
		t.Fatalf("dry run failed: imported=%d err=%v", imported, err)
	}
	if _, imported, err := svc.ImportCustomers(ctx, 1, rows, mappings, false, 9, "测试员"); err != nil || imported != 1 {
		t.Fatalf("commit failed: imported=%d err=%v", imported, err)
	}
	defer func() {
		_, _ = pool.Exec(ctx, "DELETE FROM customers WHERE tenant_id=1 AND code='B2-DYNAMIC-FIELD'")
		_, _ = pool.Exec(ctx, "DELETE FROM customer_field_definitions WHERE tenant_id=1 AND field_key=$1", customerFieldKey("客户等级"))
	}()
	var value string
	err = pool.QueryRow(ctx, `SELECT v.value FROM customer_custom_field_values v JOIN customers c ON c.id=v.customer_id JOIN customer_field_definitions d ON d.id=v.field_id WHERE c.tenant_id=1 AND c.code='B2-DYNAMIC-FIELD' AND d.field_key=$1`, customerFieldKey("客户等级")).Scan(&value)
	if err != nil || value != "A级" {
		t.Fatalf("dynamic value missing: value=%q err=%v", value, err)
	}
}

func TestCustomerImportRoutesKnownFieldsToCustomerModules(t *testing.T) {
	dsn := os.Getenv("MD_TEST_DSN")
	if dsn == "" {
		t.Skip("MD_TEST_DSN not set; skipping DB-backed test")
	}
	ctx := context.Background()
	pool, err := pgdb.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	svc := New(pool)
	rows := []CustomerImportRow{{
		Code: "B2-ROUTED-IMPORT", Name: "Routed Import Probe", CountryCode: "US",
		Address: "100 Test Street", AddressState: "California", PostalCode: "94105",
		ContactName: "Amy Chen", ContactEmail: "amy@example.com", ContactPhone: "+1-415-555-0103", ContactMobile: "+1-415-555-0104",
		CreditGrade: "B", OwnerEmployeeID: 77, OwnerName: "王业务",
	}}
	if _, imported, err := svc.ImportCustomers(ctx, 1, rows, nil, false, 9, "测试员"); err != nil || imported != 1 {
		t.Fatalf("commit failed: imported=%d err=%v", imported, err)
	}
	defer func() {
		_, _ = pool.Exec(ctx, "DELETE FROM customer_owners WHERE tenant_id=1 AND customer_id IN (SELECT id FROM customers WHERE tenant_id=1 AND code='B2-ROUTED-IMPORT')")
		_, _ = pool.Exec(ctx, "DELETE FROM customers WHERE tenant_id=1 AND code='B2-ROUTED-IMPORT'")
	}()
	var ownerCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM customer_owners o JOIN customers c ON c.tenant_id=o.tenant_id AND c.id=o.customer_id WHERE c.tenant_id=1 AND c.code='B2-ROUTED-IMPORT' AND o.status='ACTIVE' AND o.employee_id IN (9,77)`).Scan(&ownerCount); err != nil || ownerCount != 2 {
		t.Fatalf("import must preserve selected owner and assign creator: count=%d err=%v", ownerCount, err)
	}
	var contactName, contactMobile, address, postalCode, ownerName, grade string
	err = pool.QueryRow(ctx, `
		SELECT cc.name, cc.mobile, ca.address_line, ca.postal_code, co.employee_name, c.credit_grade
		FROM customers c
		JOIN customer_contacts cc ON cc.tenant_id=c.tenant_id AND cc.customer_id=c.id AND cc.status='ACTIVE'
		JOIN customer_addresses ca ON ca.tenant_id=c.tenant_id AND ca.customer_id=c.id AND ca.status='ACTIVE'
		JOIN customer_owners co ON co.tenant_id=c.tenant_id AND co.customer_id=c.id AND co.status='ACTIVE'
		WHERE c.tenant_id=1 AND c.code='B2-ROUTED-IMPORT' AND co.employee_id=77`).Scan(&contactName, &contactMobile, &address, &postalCode, &ownerName, &grade)
	if err != nil {
		t.Fatal(err)
	}
	if contactName != "Amy Chen" || contactMobile != "+1-415-555-0104" || address != "100 Test Street" || postalCode != "94105" || ownerName != "王业务" || grade != "B" {
		t.Fatalf("routed values mismatch: %q %q %q %q %q %q", contactName, contactMobile, address, postalCode, ownerName, grade)
	}
}

func TestCustomerContactValidation(t *testing.T) {
	for _, input := range []CustomerContactInput{
		{},
		{Name: "Alice", Email: "not-an-email"},
		{Name: "Alice", Phone: "call-me"},
		{Name: "Alice", EmailPermission: "UNKNOWN"},
		{Name: "Alice", EmailCategories: []string{"UNKNOWN"}},
	} {
		if err := input.normalizeAndValidate(); err == nil {
			t.Fatalf("expected invalid contact: %#v", input)
		}
	}

	valid := CustomerContactInput{
		Name: " Alice ", Email: "alice@example.com", Phone: "+1 (212) 555-0100",
		EmailCategories: []string{"shipping", "SHIPPING", "business"},
	}
	if err := valid.normalizeAndValidate(); err != nil {
		t.Fatalf("valid contact: %v", err)
	}
	if valid.EmailPermission != "ALLOWED" || len(valid.EmailCategories) != 2 {
		t.Fatalf("normalized email preferences = %q/%#v", valid.EmailPermission, valid.EmailCategories)
	}
}
