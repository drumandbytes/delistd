// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/imaptest"
)

func postForm(t *testing.T, s *Server, path string, v url.Values) string {
	t.Helper()
	req := loopbackRequest(http.MethodPost, path, strings.NewReader(v.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	s.setupRouter().ServeHTTP(rec, req)
	return rec.Body.String()
}

func TestUnmatchedListAndAttach(t *testing.T) {
	imap := imaptest.StartWith(t, imaptest.Options{Move: false})
	imap.Deliver(t, "INBOX", "noreply@m.onetrust.com", "Your request", "We have deleted your personal data from our systems.")
	imap.Deliver(t, "INBOX", "friend@gmail.com", "Lunch?", "Are you free?")

	s := inboxServer(t)
	cfg := *s.getConfig()
	cfg.Inbox = imap.Inbox
	s.config.Store(&cfg)
	s.brokers().Brokers = []broker.Broker{{ID: "acme", Name: "Acme Data", Email: "privacy@acme.example", Region: "us"}}
	if err := s.historyStore.Add(&history.Record{ProfileID: "default", BrokerID: "acme", BrokerName: "Acme Data", Email: "privacy@acme.example",
		Template: "gdpr", Status: history.StatusSent, SentAt: time.Now()}); err != nil {
		t.Fatal(err)
	}

	body := do(t, s, http.MethodPost, "/api/inbox/unmatched", true).Body.String()
	if !strings.Contains(body, "1 unmatched reply(ies)") || !strings.Contains(body, "noreply@m.onetrust.com") || !strings.Contains(body, `value="acme"`) {
		t.Fatalf("list:\n%s", body)
	}
	if strings.Contains(body, "Lunch?") {
		t.Error("listed unrelated mail")
	}
	m := regexp.MustCompile(`name="message_id" value="([^"]+)"`).FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("no message id:\n%s", body)
	}
	id := strings.NewReplacer("&lt;", "<", "&gt;", ">", "&amp;", "&", "&#34;", `"`).Replace(m[1])

	if out := postForm(t, s, "/api/inbox/unmatched/attach", url.Values{"message_id": {id}}); !strings.Contains(out, "Pick a broker") {
		t.Errorf("no broker: %s", out)
	}
	if out := postForm(t, s, "/api/inbox/unmatched/attach", url.Values{"message_id": {id}, "broker": {"nope"}}); !strings.Contains(out, "unknown broker") {
		t.Errorf("unknown broker: %s", out)
	}
	if out := postForm(t, s, "/api/inbox/unmatched/attach", url.Values{"message_id": {"<nope@x>"}, "broker": {"acme"}}); !strings.Contains(out, "no longer in the unmatched list") {
		t.Errorf("unknown message: %s", out)
	}
	if out := postForm(t, s, "/api/inbox/unmatched/attach", url.Values{"message_id": {id}, "broker": {"acme"}}); !strings.Contains(out, "Filed under acme") {
		t.Fatalf("attach: %s", out)
	}
	if body := do(t, s, http.MethodPost, "/api/inbox/unmatched", true).Body.String(); !strings.Contains(body, "No unmatched replies found") {
		t.Errorf("filed reply still listed:\n%s", body)
	}
}

func TestUnmatchedEndpointsGuard(t *testing.T) {
	if out := do(t, smokeServer(t), http.MethodPost, "/api/inbox/unmatched", true).Body.String(); !strings.Contains(out, "not configured") {
		t.Errorf("unconfigured: %s", out)
	}
	s := inboxServer(t)
	s.historyStore = nil
	if out := do(t, s, http.MethodPost, "/api/inbox/unmatched", true).Body.String(); !strings.Contains(out, "Database not available") {
		t.Errorf("no db: %s", out)
	}
	if out := do(t, inboxServer(t), http.MethodPost, "/api/inbox/unmatched", true).Body.String(); !strings.Contains(out, "Failed to connect") {
		t.Errorf("unreachable: %s", out)
	}
}
