// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/imaptest"
)

// unverifiedBounceServer holds one bounce for spokeo with no passing
// DMARC/DKIM and no quote of a message we sent.
func unverifiedBounceServer(t *testing.T) *Server {
	t.Helper()
	srv := imaptest.StartWith(t, imaptest.Options{Move: false})
	from, subject, body := ndr("privacy@spokeo.com")
	srv.Deliver(t, "INBOX", from, subject, body)

	s := inboxServer(t)
	cfg := *s.getConfig()
	cfg.Inbox = srv.Inbox
	s.config.Store(&cfg)
	s.BrokerOverride = s.configPath + ".brokers.yaml"
	s.brokers().Brokers = []broker.Broker{{ID: "spokeo", Name: "Spokeo", Email: "privacy@spokeo.com", Region: "us"}}
	if err := s.brokers().Save(s.BrokerOverride); err != nil {
		t.Fatal(err)
	}
	if err := s.historyStore.Add(&history.Record{ProfileID: "default", BrokerID: "spokeo", BrokerName: "Spokeo", Email: "privacy@spokeo.com",
		Template: "gdpr", Status: history.StatusSent, SentAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	return s
}

// An unverified bounce is offered with its own unticked checkbox and is
// cleared only when that exact address is posted back as confirmed.
func TestBounceUnverifiedNeedsPerItemConfirm(t *testing.T) {
	s := unverifiedBounceServer(t)

	body := do(t, s, http.MethodPost, "/api/inbox/bounces", true).Body.String()
	if !strings.Contains(body, `name="confirm" value="privacy@spokeo.com"`) || strings.Contains(body, "checked") ||
		!strings.Contains(body, "I confirm this bounce is genuine, clear it.") {
		t.Fatalf("unverified item not offered with an unchecked box:\n%s", body)
	}

	for _, target := range []string{
		"/api/inbox/bounces/clear",
		"/api/inbox/bounces/clear?confirm=someone-else@spokeo.com",
	} {
		if got := do(t, s, http.MethodPost, target, true).Body.String(); !strings.Contains(got, "No broker email addresses need to be cleared") {
			t.Errorf("%s: %s", target, got)
		}
		if s.brokers().FindByID("spokeo").Email == "" {
			t.Fatalf("%s cleared an unconfirmed address", target)
		}
	}

	got := do(t, s, http.MethodPost, "/api/inbox/bounces/clear?confirm=Privacy@Spokeo.com", true).Body.String()
	if !strings.Contains(got, "Cleared 1 broker email address(es)") || s.brokers().FindByID("spokeo").Email != "" {
		t.Errorf("confirmed address not cleared: %s", got)
	}
}

func TestScanDaysValidation(t *testing.T) {
	s := inboxServer(t)
	for _, target := range []string{"/api/inbox/scan", "/api/inbox/rescan", "/api/inbox/bounces", "/api/inbox/bounces/clear"} {
		for _, bad := range []string{"0", "366", "-3", "abc"} {
			if got := do(t, s, http.MethodPost, target+"?days="+bad, true).Body.String(); !strings.Contains(got, "Days must be a whole number from 1 to 365") {
				t.Errorf("%s days=%s: %s", target, bad, got)
			}
		}
		// A valid value gets past validation (then fails to reach the dead inbox).
		if got := do(t, s, http.MethodPost, target+"?days=365", true).Body.String(); strings.Contains(got, "Days must be") {
			t.Errorf("%s days=365 refused: %s", target, got)
		}
	}
}

// One days field serves every inbox tool, and the bounces answer reuses it.
func TestInboxToolsShareOneDaysField(t *testing.T) {
	body := do(t, inboxServer(t), http.MethodGet, "/todo", false).Body.String()
	if strings.Count(body, `name="days"`) != 1 || strings.Count(body, `hx-include="#inbox-days"`) != len(inboxTools) {
		t.Error("the tools do not share the days field")
	}
}

func TestBouncedNote(t *testing.T) {
	const base = "bounced - manually confirmed"
	for in, want := range map[string]string{
		"":                       base,
		"  \n\t ":                base,
		"mailbox full":           base + ": mailbox full",
		"a\x00b\r\nc\x1b[1":      base + ": abc[1",
		strings.Repeat("é", 300): base + ": " + strings.Repeat("é", 200),
	} {
		if got := bouncedNote(in); got != want {
			t.Errorf("bouncedNote(%q) = %q, want %q", in, got, want)
		}
	}
}
