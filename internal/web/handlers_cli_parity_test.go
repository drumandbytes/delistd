// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

func jsonBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("not JSON (%d): %q", rec.Code, rec.Body.String())
	}
	return m
}

func get(t *testing.T, s *Server, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	s.setupRouter().ServeHTTP(rec, loopbackRequest(http.MethodGet, target, nil))
	return rec
}

// A broker named by a click is sent to even outside the profile's countries,
// while Send to all keeps skipping it.
func TestSendOneNamedBrokerOutsideCountry(t *testing.T) {
	relay := smtptest.Start(t)
	s := sendServer(t, relay)
	s.brokers().FindByID("spokeo").Countries = []string{"DE"}
	s.getConfig().Profiles[0].Country = "FR"

	if rec := post(t, s, "/api/send-all", url.Values{"search": {"spokeo"}}); rec.Code != http.StatusBadRequest {
		t.Fatalf("send-all picked an out-of-country broker: %d %s", rec.Code, rec.Body.String())
	}
	if len(relay.Recipients()) != 0 {
		t.Fatalf("send-all mailed %v", relay.Recipients())
	}
	rec := post(t, s, "/api/send/spokeo", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Sent") {
		t.Fatalf("single send = %d %q", rec.Code, rec.Body.String())
	}
	if got := relay.Recipients(); len(got) != 1 || got[0] != "privacy@spokeo.com" {
		t.Fatalf("recipients = %v", got)
	}
}

func TestBrokerListAllCountries(t *testing.T) {
	s := smokeServer(t)
	s.brokers().FindByID("spokeo").Countries = []string{"DE"}
	s.getConfig().Profiles[0].Country = "FR"

	if got := s.listBrokers("default", brokerQuery{}); len(got) != 2 {
		t.Fatalf("default list = %d, want 2", len(got))
	}
	if got := s.listBrokers("default", brokerQuery{AllCountries: true}); len(got) != 3 {
		t.Fatalf("all countries = %d, want 3", len(got))
	}
	body := get(t, s, "/api/brokers?all_countries=true").Body.String()
	if !strings.Contains(body, "Spokeo") || strings.Contains(body, "hidden - they only handle") {
		t.Errorf("all_countries list should show Spokeo and drop the hidden note")
	}
	if body := get(t, s, "/api/brokers").Body.String(); strings.Contains(body, "Spokeo") || !strings.Contains(body, "hidden - they only handle") {
		t.Errorf("default list should hide Spokeo and keep the note")
	}
}

func TestMarkSentManyPreviewThenRecord(t *testing.T) {
	s := smokeServer(t)
	count := func() int {
		recs, err := s.historyStore.GetAllRequests("default")
		if err != nil {
			t.Fatal(err)
		}
		return len(recs)
	}

	rec := post(t, s, "/api/mark-sent", url.Values{"region": {"us"}, "preview": {"true"}})
	if m := jsonBody(t, rec); rec.Code != http.StatusOK || m["total"] != float64(2) || count() != 0 {
		t.Fatalf("preview = %d %v, history rows %d (want 2 brokers, nothing written)", rec.Code, m, count())
	}

	rec = post(t, s, "/api/mark-sent", url.Values{"region": {"us"}})
	if m := jsonBody(t, rec); rec.Code != http.StatusOK || m["recorded"] != float64(2) {
		t.Fatalf("record = %d %v", rec.Code, m)
	}
	recs, _ := s.historyStore.GetAllRequests("default")
	if len(recs) != 2 {
		t.Fatalf("history rows = %d, want 2", len(recs))
	}
	for _, r := range recs {
		if r.SentMethod != "manual" || r.Status != history.StatusSent {
			t.Errorf("record = %+v", r)
		}
	}

	// named ids, with an exclusion
	rec = post(t, s, "/api/mark-sent", url.Values{"broker_ids": {"spokeo, acme-eu"}, "exclude_ids": {"spokeo"}, "status": {"all"}})
	if m := jsonBody(t, rec); m["recorded"] != float64(1) {
		t.Fatalf("named record = %v", m)
	}
	if rec := post(t, s, "/api/mark-sent", url.Values{"broker_ids": {"nope"}}); rec.Code != http.StatusBadRequest {
		t.Errorf("unknown id = %d", rec.Code)
	}
	if rec := post(t, s, "/api/mark-sent", url.Values{"search": {"zzz-no-match"}}); rec.Code != http.StatusBadRequest {
		t.Errorf("no match = %d", rec.Code)
	}
}

func TestSendPreviewSendsAndWritesNothing(t *testing.T) {
	relay := smtptest.Start(t)
	s := sendServer(t, relay)
	c := *s.getConfig()
	c.Options.DailySendLimit = 1
	s.config.Store(&c)

	rec := post(t, s, "/api/send-preview", nil)
	m := jsonBody(t, rec)
	if rec.Code != http.StatusOK || m["total"] != float64(2) || m["send_now"] != float64(1) || m["daily_limit"] != float64(1) {
		t.Fatalf("preview = %d %v", rec.Code, m)
	}
	rows := m["brokers"].([]any)
	if len(rows) != 1 || rows[0].(map[string]any)["subject"] == "" || rows[0].(map[string]any)["email"] == "" {
		t.Fatalf("rows = %v", rows)
	}

	m = jsonBody(t, post(t, s, "/api/send-preview", url.Values{"ignore_daily_limit": {"true"}}))
	if m["send_now"] != float64(2) {
		t.Errorf("ignoring the limit: send_now = %v, want 2", m["send_now"])
	}
	if rec := post(t, s, "/api/send-preview", url.Values{"status": {"bogus"}}); rec.Code != http.StatusBadRequest {
		t.Errorf("bad status = %d", rec.Code)
	}
	if got := relay.Recipients(); len(got) != 0 {
		t.Errorf("preview mailed %v", got)
	}
	if recs, _ := s.historyStore.GetAllRequests("default"); len(recs) != 0 {
		t.Errorf("preview wrote history: %v", recs)
	}
}

func TestProcessSendJobIgnoreDailyLimit(t *testing.T) {
	relay := smtptest.Start(t)
	s := sendServer(t, relay)
	c := *s.getConfig()
	c.Options.DailySendLimit = 1
	s.config.Store(&c)
	sender := email.NewSMTPSender(c.Email.SMTP, c.Email.From)

	job := s.jobManager.Create(2, "default")
	s.processSendJob(job, brokersToSend(s, "spokeo", "acme-eu"), sender, func() {})
	if job.GetStatus() != JobStatusPaused || len(relay.Recipients()) != 1 {
		t.Fatalf("with the limit: status %s, mailed %v; want paused after 1", job.GetStatus(), relay.Recipients())
	}

	s = sendServer(t, relay)
	s.config.Store(&c)
	s.historyStore = nil
	job = s.jobManager.Create(2, "default")
	job.ignoreLimit = true
	before := len(relay.Recipients())
	s.processSendJob(job, brokersToSend(s, "spokeo", "acme-eu"), sender, func() {})
	if job.GetStatus() != JobStatusCompleted || len(relay.Recipients())-before != 2 {
		t.Fatalf("ignoring the limit: status %s, mailed %d; want completed with 2", job.GetStatus(), len(relay.Recipients())-before)
	}
}

func draftNames(t *testing.T, rec *httptest.ResponseRecorder) []string {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("drafts = %d %s", rec.Code, rec.Body.String())
	}
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
	}
	return names
}

func TestDraftsZipHonoursFilter(t *testing.T) {
	s := smokeServer(t)
	if got := draftNames(t, get(t, s, "/export/drafts.zip?region=eu")); len(got) != 1 || got[0] != "acme-eu.eml" {
		t.Errorf("region=eu: %v", got)
	}
	if got := draftNames(t, get(t, s, "/export/drafts.zip?broker_ids=spokeo")); len(got) != 1 || got[0] != "spokeo.eml" {
		t.Errorf("broker_ids=spokeo: %v", got)
	}
	if got := draftNames(t, get(t, s, "/export/drafts.zip?exclude_ids=spokeo")); len(got) != 1 || got[0] != "acme-eu.eml" {
		t.Errorf("exclude_ids=spokeo: %v", got)
	}
	if rec := get(t, s, "/export/drafts.zip?broker_ids=nope"); rec.Code != http.StatusBadRequest {
		t.Errorf("unknown id = %d", rec.Code)
	}
	s.getConfig().Profiles[0].Country = "FR"
	s.brokers().FindByID("spokeo").Countries = []string{"DE"}
	if got := draftNames(t, get(t, s, "/export/drafts.zip?broker_ids=spokeo")); len(got) != 1 {
		t.Errorf("a named out-of-country broker should be drafted: %v", got)
	}
}

// In smtp mode a row also offers the by-hand route, and the page has the bulk controls.
func TestBrokersPageOffersHandRouteInSMTPMode(t *testing.T) {
	s := smokeServer(t)
	body := get(t, s, "/brokers").Body.String()
	for _, want := range []string{"Send by hand", "/api/brokers/spokeo/mark-sent", `id="mark-all-btn"`, `id="send-ignore-limit"`, `id="send-preview-btn"`, `name="all_countries"`, "data-drafts-link"} {
		if !strings.Contains(body, want) {
			t.Errorf("brokers page missing %q", want)
		}
	}
}
