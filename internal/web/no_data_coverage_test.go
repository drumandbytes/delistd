// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
)

func TestReclassifyCountsEveryOutcome(t *testing.T) {
	s := withInbox(t, imapServer(t))
	for _, r := range []history.BrokerResponse{
		{BrokerID: "nodata", BrokerName: "No data", EmailSubject: "Re: request", EmailBody: "We do not have any records of you in our database."},
		{BrokerID: "refused", BrokerName: "Refused", EmailSubject: "Request denied", EmailBody: "We cannot process your request."},
		{BrokerID: "pending", BrokerName: "Pending", EmailSubject: "Re: request", EmailBody: "We have received your request and will get back to you."},
		{BrokerID: "form", BrokerName: "Form", EmailSubject: "Re: request", EmailBody: "Please use our web form at https://example.com/optout to submit your request."},
	} {
		r.ProfileID = "default"
		r.ResponseType = "unknown"
		if err := s.historyStore.AddBrokerResponse(&r); err != nil {
			t.Fatal(err)
		}
	}
	body := do(t, s, http.MethodPost, "/api/inbox/reclassify", true).Body.String()
	if !strings.Contains(body, "Reclassification complete") {
		t.Fatalf("reclassify: %s", body)
	}
	for _, id := range []string{"nodata", "refused", "pending", "form"} {
		resp := history.BrokerResponse{}
		all, _, err := s.historyStore.QueryBrokerResponses("default", history.ResponseQuery{Search: id, Limit: 10})
		if err != nil || len(all) != 1 {
			t.Fatalf("%s: rows=%d err=%v", id, len(all), err)
		}
		resp = all[0]
		if resp.ResponseType == "unknown" {
			t.Errorf("%s stayed unknown", id)
		}
	}
}

func TestDashboardListsRecentRequestsWithDates(t *testing.T) {
	s := smokeServer(t)
	sent := time.Date(2026, time.March, 5, 14, 0, 0, 0, time.UTC)
	if err := s.historyStore.Add(&history.Record{ProfileID: "default", BrokerID: "acme", BrokerName: "Acme Data", Email: "privacy@acme.example", Template: "gdpr", Status: history.StatusSent, SentAt: sent}); err != nil {
		t.Fatal(err)
	}
	rec := do(t, s, http.MethodGet, "/", false)
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, "Acme Data") || !strings.Contains(body, "Mar 5, 2026") {
		t.Fatalf("dashboard: status %d, recent request or its date missing", rec.Code)
	}
}
