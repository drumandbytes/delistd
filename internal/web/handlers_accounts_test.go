// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
)

func accountsGet(s *Server, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	s.handleAccounts(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestAccountsPage(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")

	home := accountsGet(s, "/accounts")
	if home.Code != http.StatusOK || !strings.Contains(home.Body.String(), "Facebook") {
		t.Fatalf("popular view: %d", home.Code)
	}
	if strings.Contains(accountsGet(s, "/accounts?q=zzzznothing").Body.String(), "Facebook") {
		t.Error("search should only list matches")
	}
	if !strings.Contains(accountsGet(s, "/accounts?q=facebook").Body.String(), "Facebook") {
		t.Error("search finds Facebook")
	}
	if rec := accountsGet(s, "/accounts?category=shopping"); rec.Code != http.StatusOK {
		t.Errorf("category view: %d", rec.Code)
	}
}

func TestSettingsSocialSavesAndHidesTab(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")

	post := func(form url.Values) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/settings/social", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		s.handleSettingsSocial(rec, req)
		return rec
	}

	if rec := post(url.Values{"from": {"dialog"}, "enabled": {"1"}}); rec.Header().Get("Location") != "/accounts" {
		t.Fatalf("yes -> %q", rec.Header().Get("Location"))
	}
	if p := s.getConfig().Social; !p.Asked() || !p.On() {
		t.Fatalf("prefs after yes: %+v", p)
	}

	post(url.Values{"enabled": {"1"}, "categories": {"social", "bogus", "social", "messaging"}})
	if got := s.getConfig().Social.Categories; len(got) != 2 || got[0] != "social" || got[1] != "messaging" {
		t.Fatalf("categories = %v", got)
	}

	if rec := post(url.Values{"from": {"dialog"}, "enabled": {"0"}}); rec.Header().Get("Location") != "/" {
		t.Fatalf("no -> %q", rec.Header().Get("Location"))
	}
	if s.getConfig().Social.On() {
		t.Fatal("still on after no")
	}
	if rec := accountsGet(s, "/accounts"); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/settings#social" {
		t.Errorf("disabled /accounts: %d %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestAccountMarkRoundTrip(t *testing.T) {
	s := parityServer(t)

	mark := func(id, status, next string) *httptest.ResponseRecorder {
		form := url.Values{"status": {status}, "next": {next}}
		req := withURLParam(httptest.NewRequest(http.MethodPost, "/accounts/"+id+"/mark", strings.NewReader(form.Encode())), "platformID", id)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		s.handleAccountMark(rec, req)
		return rec
	}

	if rec := mark("facebook", "have", "/accounts?q=face"); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/accounts?q=face" {
		t.Fatalf("got %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := mark("facebook", "have", "//evil.example"); rec.Header().Get("Location") != "/accounts" {
		t.Errorf("open redirect: %q", rec.Header().Get("Location"))
	}
	if rec := mark("nope", "have", ""); rec.Code != http.StatusNotFound {
		t.Errorf("unknown platform: %d", rec.Code)
	}
	if rec := mark("facebook", "bogus", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("bad status: %d", rec.Code)
	}

	mine := accountsGet(s, "/accounts?view=mine").Body.String()
	if !strings.Contains(mine, "Facebook") || !strings.Contains(mine, "I have an account") {
		t.Fatalf("my accounts view misses the mark")
	}
	mark("facebook", "clear", "")
	if strings.Contains(accountsGet(s, "/accounts?view=mine").Body.String(), "Facebook") {
		t.Error("cleared account still listed")
	}
}

func TestClearHistoryChoosesWhatToDelete(t *testing.T) {
	s := parityServer(t)
	if err := s.historyStore.SetAccountMark("default", "facebook", "have"); err != nil {
		t.Fatal(err)
	}
	del := func(q string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		s.handleAPIDeleteAllHistory(rec, httptest.NewRequest(http.MethodDelete, "/api/history"+q, nil))
		return rec
	}
	marks := func() int { m, _ := s.historyStore.AccountMarks("default"); return len(m) }
	requests := func() int { r, _ := s.historyStore.GetAllRequests("default"); return len(r) }

	if rec := del("?what=bogus"); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad choice: %d", rec.Code)
	}
	if rec := del("?what=requests"); rec.Code != http.StatusOK || requests() != 0 || marks() != 1 {
		t.Fatalf("requests only: %d, %d requests, %d marks", rec.Code, requests(), marks())
	}
	_ = s.historyStore.AddAccountRequest(&history.AccountRequest{ProfileID: "default", PlatformID: "kick", To: "support@kick.com", Subject: "s", Body: "b",
		Method: history.AccountMailSMTP, Status: "sent", SentAt: time.Now()})
	if rec := del("?what=accounts"); rec.Code != http.StatusOK || marks() != 0 || !strings.Contains(rec.Body.String(), "1 account mark(s)") {
		t.Fatalf("accounts: %d, %d marks, %s", rec.Code, marks(), rec.Body.String())
	}
	if reqs, _ := s.historyStore.AccountRequests("default"); len(reqs) != 1 {
		t.Error("clearing marks dropped the sent request and its cooldown")
	}
	if rec := del(""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "history record") {
		t.Errorf("default should clear requests: %s", rec.Body.String())
	}
}

// Entries tied to another country come after the ones for the profile's
// country, not instead of them.
func TestAccountsShowsOtherCountriesAfterwards(t *testing.T) {
	cfg := testConfig()
	cfg.Profiles[0].Country = "LV"
	s := newTestServer(t, cfg)
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")

	body := accountsGet(s, "/accounts?q=kleinanzeigen").Body.String()
	if !strings.Contains(body, "Kleinanzeigen") || !strings.Contains(body, "other countries") || !strings.Contains(body, "DE") {
		t.Fatalf("a German service should appear under 'the rest' for a Latvian profile:\n%.600s", body)
	}
	if strings.Contains(accountsGet(s, "/accounts").Body.String(), "Kleinanzeigen") {
		t.Error("the popular view should stay on the profile's country")
	}
	if strings.Contains(accountsGet(s, "/accounts?q=facebook").Body.String(), "The rest:") {
		t.Error("a global service has no 'rest' section")
	}
}
