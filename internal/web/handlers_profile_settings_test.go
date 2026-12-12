// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestProfileFormValidationMessages(t *testing.T) {
	s := smokeServer(t)
	before := len(s.getConfig().GetProfiles())
	rec := post(t, s, "/settings/profiles/new", url.Values{"first_name": {""}, "last_name": {"Doe"}, "email": {"nope"}})
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "First name is required") || !strings.Contains(body, "Please enter a valid email address") {
		t.Errorf("%d %s", rec.Code, body)
	}
	rec = post(t, s, "/settings/profiles/new", url.Values{"first_name": {"A"}, "last_name": {"B"}, "email": {"a@b.example"}, "mail_password": {"secret"}})
	if !strings.Contains(rec.Body.String(), "Enter the address this password belongs to") {
		t.Errorf("password without address accepted: %d", rec.Code)
	}
	if got := len(s.getConfig().GetProfiles()); got != before {
		t.Errorf("profiles %d -> %d after failed submits", before, got)
	}
}

func TestProfileEditMailErrorsMerge(t *testing.T) {
	s := smokeServer(t)
	rec := post(t, s, "/settings/profiles/spouse/edit", url.Values{"first_name": {""}, "last_name": {"B"}, "email": {"a@b.example"}, "mail_password": {"secret"}})
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "First name is required") || !strings.Contains(body, "Enter the address this password belongs to") {
		t.Errorf("%d %s", rec.Code, body)
	}
}

func TestProfileRoutesWithoutConfig(t *testing.T) {
	for _, target := range []string{"/settings/profiles/default/edit", "/settings/profiles/default/delete"} {
		s := smokeServer(t)
		s.config.Store(nil)
		rec := post(t, s, target, url.Values{})
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/settings" {
			t.Errorf("%s: %d %q", target, rec.Code, rec.Header().Get("Location"))
		}
	}
}

func TestProfileDeleteUnknownID(t *testing.T) {
	s := smokeServer(t)
	rec := post(t, s, "/settings/profiles/ghost/delete", url.Values{})
	if rec.Code != http.StatusNotFound || len(s.getConfig().GetProfiles()) != 2 {
		t.Errorf("%d, profiles=%d", rec.Code, len(s.getConfig().GetProfiles()))
	}
}

func TestSettingsInboxValidationAndNoConfig(t *testing.T) {
	s := smokeServer(t)
	s.config.Store(nil)
	rec := post(t, s, "/settings/inbox", url.Values{})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Please fix the highlighted fields") {
		t.Errorf("%d", rec.Code)
	}
}

func TestSettingsAutomationWithoutConfig(t *testing.T) {
	for action, want := range map[string]string{
		"enable":  "Finish setup before turning on automation.",
		"install": "Finish setup before scheduling.",
	} {
		s := smokeServer(t)
		s.config.Store(nil)
		if body := post(t, s, "/settings/automation", url.Values{"action": {action}}).Body.String(); !strings.Contains(body, want) {
			t.Errorf("%s: %s", action, body)
		}
	}
}
