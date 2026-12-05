package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/sgao19/erp-go/pkg/pgdb"
)

func TestRecipientHistorySuggestionsIntegration(t *testing.T) {
	dsn := os.Getenv("MAIL_TEST_DSN")
	if dsn == "" {
		t.Skip("MAIL_TEST_DSN not set")
	}
	ctx := context.Background()
	pool, err := pgdb.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	svc := New(pool, Deps{}, slog.Default())
	tenantID := time.Now().UnixNano()
	const ownerID = 301
	defer func() {
		for _, table := range []string{"email_message_recipients", "email_messages", "email_inbound", "mail_folders", "mail_accounts"} {
			_, _ = pool.Exec(ctx, "DELETE FROM "+table+" WHERE tenant_id=$1", tenantID)
		}
	}()
	mailbox := func(owner int64, address string) int64 {
		t.Helper()
		var id int64
		err := pool.QueryRow(ctx, `INSERT INTO mail_accounts (tenant_id,employee_id,email,secret_enc)
			VALUES ($1,$2,$3,''::bytea) RETURNING id`, tenantID, owner, address).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	accountID := mailbox(ownerID, "me@example.com")
	otherBox := mailbox(ownerID, "alternate@example.com")
	otherOwnerBox := mailbox(ownerID+1, "coworker@example.com")
	var uid int64
	inbound := func(account, owner int64, folder, name, address, to, cc string, at time.Time, bounce, deleted bool) {
		t.Helper()
		uid++
		_, err := pool.Exec(ctx, `INSERT INTO email_inbound
			(tenant_id,account_id,owner_id,folder,imap_uid,from_name,from_email,to_all,cc,received_at,is_bounce,deleted_at,body_text)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,CASE WHEN $12::bool THEN now() END,'bodyonly@example.com')`,
			tenantID, account, owner, folder, uid, name, address, to, cc, at, bounce, deleted)
		if err != nil {
			t.Fatal(err)
		}
	}
	old := time.Date(2018, 10, 1, 12, 0, 0, 0, time.UTC)
	newer := old.AddDate(7, 0, 0)
	inbound(accountID, ownerID, "INBOX", "Alana", "Alana@example.com", "", "", old, false, false)
	inbound(accountID, ownerID, "ARCHIVE", "Alana", "alana@example.com", "", "", newer, false, false)
	inbound(accountID, ownerID, "SENT", "", "me@example.com",
		`"Diaz, Alana" <sent@example.com>, Unrelated <other@example.com>`, `Alana Freight <cc@example.com>`,
		old, false, false)
	inbound(accountID, ownerID, "JUNK", "Alana", "junk@example.com", "", "", newer, false, false)
	inbound(accountID, ownerID, "TRASH", "Alana", "trash@example.com", "", "", newer, false, false)
	inbound(accountID, ownerID, "INBOX", "Alana", "deleted@example.com", "", "", newer, false, true)
	inbound(accountID, ownerID, "INBOX", "Alana", "bounce@example.com", "", "", newer, true, false)
	inbound(accountID, ownerID, "草稿箱", "Alana", "draft@example.com", "", "", newer, false, false)
	inbound(accountID, ownerID, "INBOX", "Alana", "me@example.com", "", "", newer, false, false)
	inbound(otherBox, ownerID, "INBOX", "Alana", "other-box@example.com", "", "", newer, false, false)
	inbound(otherOwnerBox, ownerID+1, "INBOX", "Alana", "other-owner@example.com", "", "", newer, false, false)
	if _, err := pool.Exec(ctx, `INSERT INTO mail_folders (tenant_id, account_id, name, host_name, created_by, role)
		VALUES ($1,$2,'草稿箱','草稿箱',$3,'DRAFTS')`, tenantID, accountID, ownerID); err != nil {
		t.Fatal(err)
	}
	var sentID int64
	err = pool.QueryRow(ctx, `INSERT INTO email_messages
		(tenant_id,account_id,sender_id,message_key,to_email,to_name,subject,body,status,sent_at,send_mode)
		VALUES ($1,$2,$3,gen_random_uuid(),'rejected@example.com','Alana','', '', 'ACCEPTED',$4,'MERGED') RETURNING id`,
		tenantID, accountID, ownerID, newer).Scan(&sentID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO email_message_recipients (tenant_id,message_id,kind,email,name,status) VALUES
		($1,$2,'TO','rejected@example.com','Alana','REJECTED'),
		($1,$2,'TO','erp@example.com','Alana Buyer','ACCEPTED'),
		($1,$2,'BCC','bcc@example.com','Alana Records','ACCEPTED')`, tenantID, sentID); err != nil {
		t.Fatal(err)
	}
	search := func(tenant, owner, account int64, keyword string) []RecipientHistorySuggestion {
		t.Helper()
		rows, err := svc.RecipientHistorySuggestions(ctx, tenant, owner, account, keyword)
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	got := search(tenantID, ownerID, accountID, " ALANA ")
	var emails []string
	for _, row := range got {
		emails = append(emails, row.Email)
	}
	want := []string{"alana@example.com", "bcc@example.com", "erp@example.com", "cc@example.com", "sent@example.com"}
	if !slices.Equal(emails, want) || !got[0].LastContactAt.Equal(newer) || got[4].Name != "Diaz, Alana" {
		t.Fatalf("unexpected ranked results: %#v", got)
	}
	for _, keyword := range []string{"bodyonly", "%", "", "other-box", "other-owner"} {
		if rows := search(tenantID, ownerID, accountID, keyword); len(rows) != 0 {
			t.Fatalf("unexpected results for %q: %#v", keyword, rows)
		}
	}
	for _, scope := range [][3]int64{{tenantID + 1, ownerID, accountID}, {tenantID, ownerID, otherOwnerBox}, {tenantID, ownerID, 0}} {
		if rows := search(scope[0], scope[1], scope[2], "Alana"); len(rows) != 0 {
			t.Fatalf("recipient suggestions escaped scope %v: %#v", scope, rows)
		}
	}
	for i := range recipientHistoryLimit + 2 {
		inbound(accountID, ownerID, "INBOX", "Bulk", fmt.Sprintf("bulk%d@example.com", i), "", "",
			newer.Add(time.Duration(i)*time.Second), false, false)
	}
	if rows := search(tenantID, ownerID, accountID, "bulk"); len(rows) != recipientHistoryLimit ||
		rows[0].Email != fmt.Sprintf("bulk%d@example.com", recipientHistoryLimit+1) {
		t.Fatalf("expected newest 12 unique matches: %#v", rows)
	}
	if _, err := pool.Exec(ctx, "UPDATE mail_accounts SET unbound_at=now() WHERE tenant_id=$1 AND id=$2", tenantID, accountID); err != nil {
		t.Fatal(err)
	}
	if rows := search(tenantID, ownerID, accountID, "Alana"); len(rows) != 0 {
		t.Fatalf("unbound mailbox returned suggestions: %#v", rows)
	}
}
