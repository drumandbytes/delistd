// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestAccountRoutesNilStore(t *testing.T) {
	form := url.Values{"status": {"have"}, "login": {"x"}, "subject": {"s"}, "body": {"b"}}
	for _, target := range []string{"/accounts/kick/mark", "/accounts/kick/login", "/accounts/kick/email"} {
		if rec := post(t, nilStoreServer(t), target, form); rec.Code != http.StatusInternalServerError {
			t.Errorf("POST %s without a db: %d", target, rec.Code)
		}
	}
	if rec := do(t, nilStoreServer(t), http.MethodGet, "/accounts/kick/email", false); rec.Code != http.StatusInternalServerError {
		t.Errorf("GET email without a db: %d", rec.Code)
	}
}

func TestAccountRoutesUnknownPlatform(t *testing.T) {
	s := smokeServer(t)
	for _, target := range []string{"/accounts/nope/mark", "/accounts/nope/login"} {
		if rec := post(t, s, target, url.Values{"status": {"have"}}); rec.Code != http.StatusNotFound {
			t.Errorf("POST %s: %d", target, rec.Code)
		}
	}
	if rec := do(t, s, http.MethodGet, "/accounts/nope/email", false); rec.Code != http.StatusNotFound {
		t.Errorf("GET email for unknown platform: %d", rec.Code)
	}
}

func TestAccountMarkAndLoginValidation(t *testing.T) {
	s := parityServer(t)
	if rec := post(t, s, "/accounts/kick/mark", url.Values{"status": {"bogus"}}); rec.Code != http.StatusBadRequest {
		t.Errorf("bad status: %d", rec.Code)
	}
	rec := post(t, s, "/accounts/kick/mark", url.Values{"status": {"have"}, "next": {"//evil.example"}})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/accounts" {
		t.Errorf("open redirect not blocked: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if m, _ := s.historyStore.AccountMarks("default"); m["kick"] != "have" {
		t.Errorf("mark not stored: %v", m)
	}
	rec = post(t, s, "/accounts/kick/mark", url.Values{"status": {"clear"}, "next": {"/accounts?view=mine"}})
	if rec.Header().Get("Location") != "/accounts?view=mine" {
		t.Errorf("next ignored: %q", rec.Header().Get("Location"))
	}
	if m, _ := s.historyStore.AccountMarks("default"); m["kick"] != "" {
		t.Errorf("mark not cleared: %v", m)
	}
	rec = post(t, s, "/accounts/kick/login", url.Values{"login": {"a\nb"}})
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "line break") {
		t.Errorf("multi-line login: %d %s", rec.Code, rec.Body.String())
	}
}

func TestAccountEmailSendRefusedWhenUnmarked(t *testing.T) {
	s := parityServer(t)
	cfg := *s.getConfig()
	cfg.Social.Email = true
	s.config.Store(&cfg)
	rec := post(t, s, "/accounts/kick/email", url.Values{"action": {"send"}, "subject": {"s"}, "body": {"b"}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "mark Kick as an account you have") {
		t.Errorf("unmarked send: %d %s", rec.Code, rec.Body.String())
	}
}

func TestResponseAPIErrors(t *testing.T) {
	s := smokeServer(t)
	for _, target := range []string{"/api/pipeline/responses/abc/type", "/api/pipeline/responses/abc/reviewed"} {
		if rec := post(t, s, target, nil); rec.Code != http.StatusNotFound {
			t.Errorf("%s bad id: %d", target, rec.Code)
		}
		if rec := post(t, nilStoreServer(t), strings.Replace(target, "abc", "1", 1), nil); rec.Code != http.StatusInternalServerError {
			t.Errorf("%s without a db: %d", target, rec.Code)
		}
		if rec := post(t, s, strings.Replace(target, "abc", "999", 1), url.Values{"type": {"success"}}); rec.Code != http.StatusNotFound {
			t.Errorf("%s unknown response: %d", target, rec.Code)
		}
	}
	if rec := do(t, nilStoreServer(t), http.MethodGet, "/api/pipeline/responses", false); rec.Code != http.StatusInternalServerError {
		t.Errorf("list without a db: %d", rec.Code)
	}
}
