package inbox

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
)

func TestAccountMatcher(t *testing.T) {
	sent := time.Now().Add(-time.Hour)
	m := newAccountMatcher([]history.AccountRequest{
		{ID: 1, PlatformID: "kick", To: "support@kick.com", MessageID: "<abc@delistd>", SentAt: sent},
		{ID: 2, PlatformID: "gmailer", To: "privacy@gmail.com", SentAt: sent},
	})
	now := time.Now()
	cases := []struct {
		name string
		e    Email
		want int64
	}{
		{"thread", Email{InReplyTo: "<ABC@delistd>", From: "tickets@zendesk.example", FromDomain: "zendesk.example", ReceivedAt: now}, 1},
		{"older thread via References", Email{References: []string{"<x@y>", "<abc@delistd>"}, From: "tickets@zendesk.example", FromDomain: "zendesk.example", ReceivedAt: now}, 1},
		{"address", Email{From: "support@kick.com", FromDomain: "kick.com", ReceivedAt: now}, 1},
		{"domain", Email{From: "legal@kick.com", FromDomain: "kick.com", ReceivedAt: now}, 1},
		{"free-mail address", Email{From: "privacy@gmail.com", FromDomain: "gmail.com", ReceivedAt: now}, 2},
		{"free-mail neighbour", Email{From: "someone@gmail.com", FromDomain: "gmail.com", ReceivedAt: now}, 0},
		{"older than the request", Email{From: "support@kick.com", FromDomain: "kick.com", ReceivedAt: sent.Add(-time.Hour)}, 0},
		{"stranger", Email{From: "x@other.example", FromDomain: "other.example", ReceivedAt: now}, 0},
	}
	for _, c := range cases {
		r, ok := m.match(c.e)
		if (c.want != 0) != ok || (ok && r.ID != c.want) {
			t.Errorf("%s: got %d %v, want %d", c.name, r.ID, ok, c.want)
		}
	}
}

// Mail from the service's domain but not from the address we wrote to is
// neither stored (when it says nothing about a request) nor moved: a newsletter.
func TestScanAccountRepliesLeavesDomainGuessesInPlace(t *testing.T) {
	f := newIMAPFixture(t, true)
	f.Deliver(t, "INBOX", "news@kick.com", "Our weekly update", "Big news this week")
	before := f.Count(t, "INBOX")
	m := f.connect(t)
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	_ = store.AddAccountRequest(&history.AccountRequest{ProfileID: "jane", PlatformID: "kick", To: "support@kick.com", Subject: "s", Body: "b",
		Method: history.AccountMailSMTP, Status: "sent", SentAt: time.Now().Add(-time.Hour)})
	if n, err := m.ScanAccountReplies(context.Background(), store, 7); err != nil || n != 0 {
		t.Fatalf("scan: %d, %v", n, err)
	}
	if f.Count(t, "INBOX") != before || f.Count(t, "Delistd") != 0 {
		t.Errorf("moved a domain-only match: INBOX %d (was %d), Delistd %d", f.Count(t, "INBOX"), before, f.Count(t, "Delistd"))
	}
}

func TestScanAccountReplies(t *testing.T) {
	for _, mode := range []string{"", config.AccountRepliesLeave, config.AccountRepliesRead, config.AccountRepliesLabel} {
		t.Run("mode="+mode, func(t *testing.T) {
			f := newIMAPFixture(t, true)
			f.cfg.AccountReplies = mode
			f.Deliver(t, "INBOX", "support@kick.com", "Re: Account deletion request", "Your account has been deleted.")
			f.Deliver(t, "INBOX", "friend@other.example", "Lunch?", "Noon?")
			before := f.Count(t, "INBOX")
			m := f.connect(t)

			store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = store.Close() }()

			if n, err := m.ScanAccountReplies(context.Background(), store, 7); err != nil || n != 0 {
				t.Fatalf("with nothing sent: %d, %v", n, err)
			}
			if f.Count(t, "INBOX") != before {
				t.Fatal("touched the inbox with no request waiting")
			}

			req := &history.AccountRequest{ProfileID: "jane", PlatformID: "kick", To: "support@kick.com", Subject: "s", Body: "b",
				Method: history.AccountMailSMTP, Status: "sent", SentAt: time.Now().Add(-time.Hour)}
			if err := store.AddAccountRequest(req); err != nil {
				t.Fatal(err)
			}
			n, err := m.ScanAccountReplies(context.Background(), store, 7)
			if err != nil || n != 1 {
				t.Fatalf("scan: %d, %v", n, err)
			}
			got, _ := store.AccountRequests("jane")
			if got["kick"].ReplyType == "" {
				t.Errorf("reply not recorded: %+v", got["kick"])
			}
			wantInbox := before
			if mode == "" {
				wantInbox = before - 1
				if f.Count(t, "Delistd") != 1 {
					t.Errorf("Delistd has %d, want the reply moved there", f.Count(t, "Delistd"))
				}
			}
			if f.Count(t, "INBOX") != wantInbox {
				t.Errorf("INBOX %d, want %d", f.Count(t, "INBOX"), wantInbox)
			}
			if n, _ := m.ScanAccountReplies(context.Background(), store, 7); n != 0 {
				t.Errorf("rescan stored %d replies again", n)
			}
		})
	}
}
