// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// Turning TLS off means a relay without login: the username and password are
// dropped, the config says use_tls: false, and a post from a page without the
// checkbox leaves the saved setting alone.
func TestMailFormNoTLS(t *testing.T) {
	post := func(v url.Values) mailForm {
		r := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(v.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return readMailForm(r)
	}
	base := url.Values{"mail_address": {"me@example.org"}, "mail_password": {"pw"}, "smtp_host": {"127.0.0.1"}, "smtp_port": {"25"}}

	on := url.Values{"mail_address": {"me@example.org"}, "mail_password": {"pw"}, "smtp_host": {"127.0.0.1"}, "smtp_port": {"25"}}
	on.Set("smtp_tls_seen", "1")
	on.Set("smtp_tls", "1")
	if e := post(on).emailConfig(); e.SMTP.UseTLS != nil || e.SMTP.Username == "" || e.SMTP.Password != "pw" {
		t.Errorf("checked: %+v", e.SMTP)
	}

	off := url.Values{"mail_address": {"me@example.org"}, "mail_password": {"pw"}, "smtp_host": {"127.0.0.1"}, "smtp_port": {"25"}, "smtp_tls_seen": {"1"}}
	f := post(off)
	e := f.emailConfig()
	if e.SMTP.TLS() || e.SMTP.Username != "" || e.SMTP.Password != "" {
		t.Errorf("unchecked: %+v", e.SMTP)
	}
	if errs := f.validate("smtp", true); len(errs) != 0 {
		t.Errorf("a relay without login should validate: %v", errs)
	}

	if f := post(base); f.tlsSeen || f.NoTLS {
		t.Error("a post without the checkbox must not switch TLS off")
	}
}
