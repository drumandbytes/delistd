// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestSettingsOptionsResendAfterDays(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")

	form := validOptions()
	form.Set("resend_after_days", " 45 ")
	postOptions(t, s, form)
	if got := s.getConfig().Options.ResendAfterDays; got != 45 {
		t.Fatalf("resend_after_days = %d, want 45", got)
	}

	// a post from an older page that lacks the field leaves it alone
	postOptions(t, s, validOptions())
	if got := s.getConfig().Options.ResendAfterDays; got != 45 {
		t.Errorf("a post without the field reset it to %d", got)
	}

	for _, bad := range []string{"-1", "abc", ""} {
		form := validOptions()
		form.Set("resend_after_days", bad)
		body := postOptions(t, s, form).Body.String()
		if !strings.Contains(body, "Re-check interval must be a non-negative number of days") {
			t.Errorf("%q accepted: %s", bad, body)
		}
		if got := s.getConfig().Options.ResendAfterDays; got != 45 {
			t.Errorf("rejected %q changed the saved value to %d", bad, got)
		}
	}

	form = validOptions()
	form.Set("resend_after_days", "0")
	postOptions(t, s, form)
	if got := s.getConfig().Options.ResendAfterDays; got != 0 {
		t.Errorf("0 (the default) not saved: %d", got)
	}
}

func TestSettingsOptionsLocalLawCheckboxOnlyForCountriesWithALaw(t *testing.T) {
	for _, tc := range []struct {
		name, country string
		tick          bool
		wantNoLocal   bool
	}{
		{"Turkey ticked keeps the local letter", "TR", true, false},
		{"Turkey unticked falls back to GDPR", "TR", false, true},
		{"Germany has no local law: checkbox ignored", "DE", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := testConfig()
			cfg.Profiles[0].Country = tc.country
			s := newTestServer(t, cfg)
			s.configPath = filepath.Join(t.TempDir(), "config.yaml")
			form := validOptions()
			if tc.tick {
				form.Set("local_law", "1")
			}
			postOptions(t, s, form)
			if got := s.getConfig().Options.NoLocalLaw; got != tc.wantNoLocal {
				t.Errorf("NoLocalLaw = %v, want %v", got, tc.wantNoLocal)
			}
		})
	}
}

func TestSettingsOptionsRejectsBadInput(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(url.Values)
		want string
	}{
		{"unknown template", func(v url.Values) { v.Set("template", "nope") }, "Unknown template"},
		{"empty custom", func(v url.Values) { v.Set("template", "custom") }, "Write the custom template text first"},
		{"negative rate", func(v url.Values) { v.Set("rate_limit_ms", "-5") }, "Rate limit must be a non-negative number"},
		{"zero daily limit", func(v url.Values) { v.Set("daily_send_limit", "0") }, "Daily send limit must be a positive number"},
		{"bad list", func(v url.Values) { v.Set("broker_list", "some") }, "Broker list must be full or verified"},
		{"unknown region", func(v url.Values) { v["regions"] = []string{"atlantis"} }, "Unknown region"},
		{"missing broker file", func(v url.Values) { v.Set("broker_file", "/nonexistent/brokers.yaml") }, "read the broker list file"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newTestServer(t, testConfig())
			s.configPath = filepath.Join(t.TempDir(), "config.yaml")
			before := s.getConfig().Options
			form := validOptions()
			tc.edit(form)
			if body := postOptions(t, s, form).Body.String(); !strings.Contains(body, tc.want) {
				t.Errorf("message %q not in response", tc.want)
			}
			if got := s.getConfig().Options; got.Template != before.Template || got.DailySendLimit != before.DailySendLimit || got.BrokerList != before.BrokerList {
				t.Errorf("a rejected post changed the options: %+v", got)
			}
		})
	}
}
