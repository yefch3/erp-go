package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"
	"time"

	"google.golang.org/grpc"

	mailv1 "github.com/sgao19/erp-go/gen/go/erp/mail/v1"
	mdv1 "github.com/sgao19/erp-go/gen/go/erp/masterdata/v1"
	"github.com/sgao19/erp-go/pkg/authtoken"
)

type recipientHistoryMailStub struct {
	mailv1.EmailServiceClient
	requests []*mailv1.ListRecipientHistorySuggestionsRequest
}

func (s *recipientHistoryMailStub) ListRecipientHistorySuggestions(_ context.Context, req *mailv1.ListRecipientHistorySuggestionsRequest, _ ...grpc.CallOption) (*mailv1.ListRecipientHistorySuggestionsResponse, error) {
	s.requests = append(s.requests, req)
	return &mailv1.ListRecipientHistorySuggestionsResponse{
		Contacts: []*mailv1.RecipientHistorySuggestion{
			{Email: "contact@example.test", Name: "Mail Name", LastContactAt: 1780041600},
			{Email: "shared@example.test", Name: "Shared Correspondence", LastContactAt: 1780041560},
		},
	}, nil
}

type recipientHistoryBookStub struct {
	mdv1.CustomerServiceClient
	request *mdv1.ListMailingContactsRequest
	err     error
}

func (s *recipientHistoryBookStub) ListMailingContacts(_ context.Context, req *mdv1.ListMailingContactsRequest, _ ...grpc.CallOption) (*mdv1.ListMailingContactsResponse, error) {
	s.request = req
	if s.err != nil {
		return nil, s.err
	}
	return &mdv1.ListMailingContactsResponse{
		Contacts: []*mdv1.MailingContact{
			{Email: "Contact@Example.Test", ContactId: 51, CustomerId: 71, Name: "Canonical Name", CustomerName: "Example Metals"},
			{Email: "shared@example.test"},
		},
	}, nil
}

func TestMailRecipientSuggestionsRequireReadAndWritePermission(t *testing.T) {
	const secret = "recipient-suggestions-permission-test"
	session, err := authtoken.Issue(secret, time.Hour, 1, 2, "Fixture", "fixture@example.test")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		granted  map[string]bool
		wantCode string
	}{
		{"read only", map[string]bool{"mail:email:read": true}, "AUTH_PERMISSION_DENIED"},
		{"write only", map[string]bool{"mail:email:write": true}, "AUTH_PERMISSION_DENIED"},
		{"both", map[string]bool{"mail:email:read": true, "mail:email:write": true}, "MAIL_HISTORY_LOCKED"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mail := &recipientHistoryMailStub{}
			s := &Server{JWTSecret: secret, Access: homeAccessStub{allowed: tc.granted}, Emails: mail}
			req := httptest.NewRequest(http.MethodGet, "/api/mail-recipient-suggestions?account_id=11&keyword=contact", nil)
			req.Header.Set("Authorization", "Bearer "+session)
			w := httptest.NewRecorder()
			s.Router().ServeHTTP(w, req)
			if env := decodeEnvelope(t, w); w.Code != http.StatusForbidden || env.Code != tc.wantCode {
				t.Fatalf("status=%d code=%q, want 403 %q", w.Code, env.Code, tc.wantCode)
			}
			if len(mail.requests) != 0 {
				t.Fatal("a refused suggestion request reached the mail service")
			}
		})
	}
}

func TestMailRecipientSuggestionsRequireUnlockForTheRequestedAccount(t *testing.T) {
	addr := os.Getenv("GATEWAY_TEST_REDIS")
	if addr == "" {
		t.Skip("set GATEWAY_TEST_REDIS to a reachable Redis")
	}

	const tenantID, employeeID = 8821, 8822
	ctx := context.Background()
	store := NewUnlockStore(addr, time.Minute)
	t.Cleanup(func() { _ = store.rdb.Close() })

	mint := func(tenant, employee, account int64) string {
		t.Helper()
		token, _, err := store.Grant(ctx, tenant, employee, account)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { store.Revoke(ctx, tenant, employee, token) })
		return token
	}
	matching := mint(tenantID, employeeID, 12)
	otherAccount := mint(tenantID, employeeID, 11)
	otherEmployee := mint(tenantID, employeeID+1, 12)
	otherTenant := mint(tenantID+1, employeeID, 12)
	allAccounts := mint(tenantID, employeeID, accountAll)
	revoked := mint(tenantID, employeeID, 12)
	store.Revoke(ctx, tenantID, employeeID, revoked)

	mail := &recipientHistoryMailStub{}
	book := &recipientHistoryBookStub{}
	const secret = "recipient-suggestions-scope-test"
	session, err := authtoken.Issue(secret, time.Hour, tenantID, employeeID, "Fixture", "fixture@example.test")
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{
		JWTSecret: secret, Unlock: store, Emails: mail, Customers: book,
		Access: homeAccessStub{allowed: map[string]bool{"mail:email:read": true, "mail:email:write": true}},
	}
	router := s.Router()
	execute := func(query, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/api/mail-recipient-suggestions?"+query, nil)
		req.Header.Set("Authorization", "Bearer "+session)
		req.Header.Set(mailUnlockHeader, token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	for _, tc := range []struct {
		name    string
		account string
		token   string
	}{
		{name: "missing mailbox", token: matching},
		{name: "malformed mailbox", account: "foo", token: matching},
		{name: "zero mailbox", account: "0", token: matching},
		{name: "wrong mailbox", account: "11", token: matching},
		{name: "other mailbox proof", account: "12", token: otherAccount},
		{name: "other employee proof", account: "12", token: otherEmployee},
		{name: "other tenant proof", account: "12", token: otherTenant},
		{name: "account-all proof", account: "12", token: allAccounts},
		{name: "revoked proof", account: "12", token: revoked},
		{name: "missing proof", account: "12"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := execute("account_id="+tc.account+"&keyword=contact", tc.token)
			if env := decodeEnvelope(t, w); w.Code != http.StatusForbidden || env.Code != "MAIL_HISTORY_LOCKED" {
				t.Fatalf("status=%d code=%q, want 403 MAIL_HISTORY_LOCKED", w.Code, env.Code)
			}
		})
	}
	if len(mail.requests) != 0 || book.request != nil {
		t.Fatal("a refused suggestion request reached a downstream service")
	}

	empty := execute("account_id=12&keyword=%20", matching)
	if empty.Code != http.StatusOK || string(decodeEnvelope(t, empty).Data) != `{"contacts":[]}` || len(mail.requests) != 0 {
		t.Fatalf("empty search should make no history lookup, got %d %s", empty.Code, empty.Body.String())
	}
	w := execute("account_id=12&keyword=%20con%25_%20", matching)
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("status=%d headers=%v body=%s", w.Code, w.Header(), w.Body.String())
	}
	if len(mail.requests) != 1 || mail.requests[0].GetAccountId() != 12 || mail.requests[0].GetKeyword() != "con%_" {
		t.Fatalf("history requests %#v, want the verified mailbox and literal trimmed keyword", mail.requests)
	}
	if want := []string{"contact@example.test", "shared@example.test"}; !reflect.DeepEqual(book.request.GetEmails(), want) {
		t.Fatalf("book lookup emails %v, want %v", book.request.GetEmails(), want)
	}
	if !book.request.GetSuggest() || book.request.GetKeyword() != "" {
		t.Fatal("old masterdata must see a blank suggestion query during rollout")
	}
	var result struct {
		Contacts []mailRecipientSuggestion
	}
	if err := json.Unmarshal(decodeEnvelope(t, w).Data, &result); err != nil {
		t.Fatal(err)
	}
	want := []mailRecipientSuggestion{
		{Email: "contact@example.test", Name: "Canonical Name", LastContactAt: 1780041600, ContactID: "51", CustomerID: "71", CustomerName: "Example Metals"},
		{Email: "shared@example.test", Name: "Shared Correspondence", LastContactAt: 1780041560},
	}
	if !reflect.DeepEqual(result.Contacts, want) {
		t.Fatalf("contacts %+v, want %+v", result.Contacts, want)
	}
}

func TestMailRecipientSuggestionsKeepHistoryWhenBookIsUnavailable(t *testing.T) {
	s := &Server{Customers: &recipientHistoryBookStub{err: errors.New("book unavailable")}}
	want := mailRecipientSuggestion{Email: "contact@example.test", Name: "Mail Name", LastContactAt: 1780041600}
	contacts := []mailRecipientSuggestion{want}
	s.enrichMailRecipientSuggestions(context.Background(), contacts)
	if contacts[0] != want {
		t.Fatalf("history changed when the address book was unavailable: %+v", contacts)
	}
}
