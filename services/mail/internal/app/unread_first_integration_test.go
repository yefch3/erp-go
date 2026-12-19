package app

import (
	"reflect"
	"testing"

	"github.com/sgao19/erp-go/pkg/apierr"
	"github.com/sgao19/erp-go/services/mail/internal/store"
)

func TestUnreadFirstMatchesGeneralSorter(t *testing.T) {
	s, tenant, owner, ctx := listModeFixture(t)
	// Tied timestamps in both groups force pagination by ID. A second
	// account must never contribute to the page, even for a newer message.
	_, err := s.pool.Exec(ctx, `INSERT INTO email_inbound
		(tenant_id, owner_id, account_id, folder, imap_uid, message_id, thread_key, subject, is_read, received_at)
		SELECT $1, $2, CASE WHEN i=10 THEN 2 ELSE 1 END, 'INBOX', i+10, 'tie'||i||'@test',
		       'tie'||i, 'subject'||i, i%2=1, '2026-10-01 12:34:56.123456+00'
		FROM generate_series(1,10) i`, tenant, owner)
	if err != nil {
		t.Fatal(err)
	}
	account := int64(1)
	for _, only := range []bool{false, true} {
		p := store.ListThreadsByViewSortedParams{TenantID: tenant, OwnerID: owner, AccountID: &account,
			View: "INBOX", SortBy: "date", SortDir: "desc", UnreadFirst: true, UnreadOnly: only, RowLimit: 2}
		seen := map[int64]bool{}
		for {
			want, err := s.q.ListThreadsByViewSorted(ctx, p)
			if err != nil {
				t.Fatal(err)
			}
			got, err := s.sortedThreads(ctx, p)
			if err != nil || len(got) != len(want) {
				t.Fatalf("unreadOnly=%t: %d vs %d: %v", only, len(got), len(want), err)
			}
			if len(got) == 0 {
				break
			}
			for i, row := range got {
				if !reflect.DeepEqual(row, want[i]) || seen[row.ID] || row.Subject == "subject10" {
					t.Fatalf("unreadOnly=%t: unexpected row %+v, want %+v", only, row, want[i])
				}
				seen[row.ID] = true
			}
			last := want[len(want)-1]
			p.CursorKey, p.CursorID = &last.SortKey, last.ID
		}
		if len(seen) == 0 {
			t.Fatal("empty fixture")
		}
	}
	for _, bad := range []string{"", "220261001123456123456", "120261301123456123456"} {
		_, err := s.sortedThreads(ctx, store.ListThreadsByViewSortedParams{AccountID: &account, SortBy: "date", SortDir: "desc", UnreadFirst: true, CursorKey: &bad})
		if apierr.CodeFromError(err) != apierr.CodeFromError(errBadCursor()) {
			t.Fatalf("cursor %q: %v", bad, err)
		}
	}
}
