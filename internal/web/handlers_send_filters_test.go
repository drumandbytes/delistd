// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/history"
)

func TestGetBrokersWithStatusRecipientFilters(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.brokers().Brokers = []broker.Broker{
		{ID: "alpha", Name: "Alpha", Email: "privacy@alpha.example", Region: "us", Category: "marketing"},
		{ID: "beta", Name: "Beta", Email: "privacy@beta.example", Region: "eu", Category: "people-search"},
		{ID: "noemail", Name: "No Email", Region: "eu", Category: "people-search"},
	}

	got := s.listBrokers("default", brokerQuery{Search: "alpha", Category: "marketing", Region: "us", Status: "all", Only: []string{"alpha", "beta"}, Skip: []string{"beta"}})
	if len(got) != 1 || got[0].ID != "alpha" {
		t.Fatalf("filtered brokers = %+v, want alpha", got)
	}
}

func TestHandleAPISendAllRejectsUnknownBrokerID(t *testing.T) {
	cfg := testConfig()
	cfg.Email.SMTP.Host = "smtp.example.com"
	s := newTestServer(t, cfg)
	s.brokers().Brokers = []broker.Broker{{ID: "alpha", Name: "Alpha", Email: "privacy@alpha.example", Region: "us"}}

	form := url.Values{"broker_ids": {"missing"}}
	req := httptest.NewRequest(http.MethodPost, "/api/send-all", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.handleAPISendAll(rec, req)

	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Unknown broker IDs: missing") {
		t.Fatalf("response = %d %q", rec.Code, rec.Body.String())
	}
}

func TestListBrokersEligibleIsPipelineAware(t *testing.T) {
	s := newTestServer(t, testConfig())
	st, err := history.NewStore(t.TempDir() + "/history.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	s.historyStore = st
	s.brokers().Brokers = []broker.Broker{
		{ID: "confirmed", Name: "Confirmed", Email: "a@x.example"},
		{ID: "waiting", Name: "Waiting", Email: "b@x.example"},
	}
	at := time.Now().Add(-40 * 24 * time.Hour)
	for _, id := range []string{"confirmed", "waiting"} {
		if err := st.Add(&history.Record{BrokerID: id, BrokerName: id, Email: id + "@x.example", Template: "gdpr", Status: history.StatusSent, SentAt: at}); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.UpdatePipelineStatus("", "confirmed", history.PipelineConfirmed); err != nil {
		t.Fatal(err)
	}
	got := s.listBrokers("default", brokerQuery{Status: "eligible"})
	if len(got) != 1 || got[0].ID != "waiting" {
		t.Fatalf("eligible = %+v, want only waiting (confirmed is inside its 180-day re-check)", got)
	}
	cfg := *s.getConfig()
	cfg.Options.ResendAfterDays = 30
	s.config.Store(&cfg)
	if got := s.listBrokers("default", brokerQuery{Status: "eligible"}); len(got) != 2 {
		t.Fatalf("with resend_after_days=30: %+v, want both", got)
	}
}
