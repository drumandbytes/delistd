// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import "testing"

func TestMailFormValidateBranches(t *testing.T) {
	ok := mailForm{Address: "me@example.org", Password: "pw", SMTPHost: "smtp.example.org", SMTPPort: 587, IMAPHost: "imap.example.org", IMAPPort: 993}
	with := func(edit func(*mailForm)) mailForm { f := ok; edit(&f); return f }
	for _, tc := range []struct {
		name    string
		form    mailForm
		mode    string
		needPw  bool
		wantKey string // "" = no errors
	}{
		{"valid smtp", ok, "smtp", true, ""},
		{"no address", with(func(f *mailForm) { f.Address = "" }), "smtp", true, "mail_address"},
		{"bad address", with(func(f *mailForm) { f.Address = "not-an-address" }), "smtp", true, "mail_address"},
		{"no password when required", with(func(f *mailForm) { f.Password = "" }), "smtp", true, "mail_password"},
		{"no password needed on edit", with(func(f *mailForm) { f.Password = "" }), "smtp", false, ""},
		{"relay without TLS needs no login", with(func(f *mailForm) { f.Password = ""; f.NoTLS = true }), "smtp", true, ""},
		{"relay without TLS cannot use Microsoft sign-in", with(func(f *mailForm) { f.NoTLS, f.OAuth = true, true }), "smtp", true, "smtp_tls"},
		{"oauth not signed in", with(func(f *mailForm) { f.OAuth, f.Password = true, "" }), "smtp", true, "oauth"},
		{"oauth signed in", with(func(f *mailForm) { f.OAuth = true }), "smtp", true, ""},
		{"no smtp host", with(func(f *mailForm) { f.SMTPHost = "" }), "smtp", true, "smtp_host"},
		{"bad smtp port", with(func(f *mailForm) { f.SMTPPort = 0 }), "smtp", true, "smtp_host"},
		{"imap mode ignores smtp", with(func(f *mailForm) { f.SMTPHost, f.SMTPPort = "", 0 }), "imap", true, ""},
		{"imap mode needs imap host", with(func(f *mailForm) { f.IMAPHost = "" }), "imap", true, "imap_host"},
		{"imap mode needs imap port", with(func(f *mailForm) { f.IMAPPort = -1 }), "imap", true, "imap_host"},
	} {
		got := tc.form.validate(tc.mode, tc.needPw)
		if tc.wantKey == "" {
			if len(got) != 0 {
				t.Errorf("%s: unexpected errors %v", tc.name, got)
			}
			continue
		}
		if got[tc.wantKey] == "" || len(got) != 1 {
			t.Errorf("%s: want only %q, got %v", tc.name, tc.wantKey, got)
		}
	}
}

func TestConfiguredTemplateWithoutConfigIsGDPR(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.config.Store(nil)
	if got := s.configuredTemplate("DE"); got != "gdpr" {
		t.Errorf("got %q", got)
	}
}
