// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestBrokerNewValidationMessages(t *testing.T) {
	s := smokeServer(t)
	cases := []struct {
		name string
		form url.Values
		want string
	}{
		{"bad email", url.Values{"name": {"Zed Corp"}, "email": {"not-an-email"}, "region": {"eu"}}, "doesn&#39;t look like an email"},
		{"bad opt-out url", url.Values{"name": {"Zed Corp"}, "opt_out_url": {"ftp://x"}, "region": {"eu"}}, "Use a full http(s)://"},
		{"bad website", url.Values{"name": {"Zed Corp"}, "email": {"a@zed.example"}, "website": {"javascript:1"}, "region": {"eu"}}, "Use a full http(s)://"},
		{"bad region", url.Values{"name": {"Zed Corp"}, "email": {"a@zed.example"}, "region": {"mars"}}, "Pick a region"},
		{"no contact", url.Values{"name": {"Zed Corp"}, "region": {"eu"}}, "Give a privacy email or an opt-out form URL"},
		{"duplicate", url.Values{"name": {"Spokeo"}, "email": {"a@zed.example"}, "region": {"us"}}, "already in the list"},
		{"no name", url.Values{"name": {" "}, "email": {"a@zed.example"}, "region": {"us"}}, "Company name is required"},
	}
	for _, c := range cases {
		rec := post(t, s, "/brokers/new", c.form)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), c.want) {
			t.Errorf("%s: %d, want %q in body", c.name, rec.Code, c.want)
		}
	}
	if s.brokers().FindByName("Zed Corp") != nil {
		t.Error("invalid broker was added")
	}
}

func TestBrokerEmailRenderFailure(t *testing.T) {
	s := smokeServer(t)
	cfg := *s.getConfig()
	cfg.Options.Template = "no-such-template"
	s.config.Store(&cfg)
	rec := do(t, s, http.MethodGet, "/brokers/spokeo/email", false)
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "Failed to render email") {
		t.Errorf("%d %s", rec.Code, rec.Body.String())
	}
}
