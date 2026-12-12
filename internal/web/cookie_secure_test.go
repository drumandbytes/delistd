// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestSecureCookie(t *testing.T) {
	plain := httptest.NewRequest(http.MethodGet, "/", nil)
	if secureCookie(plain) {
		t.Error("plain HTTP on loopback must not get a Secure cookie: the browser would never send it back")
	}
	viaTLS := httptest.NewRequest(http.MethodGet, "/", nil)
	viaTLS.TLS = &tls.ConnectionState{}
	if !secureCookie(viaTLS) {
		t.Error("a request served over TLS should get a Secure cookie")
	}
	viaProxy := httptest.NewRequest(http.MethodGet, "/", nil)
	viaProxy.Header.Set("X-Forwarded-Proto", "HTTPS")
	if !secureCookie(viaProxy) {
		t.Error("a TLS-terminating proxy should get a Secure cookie")
	}
}

func TestLanguageCookieIsSecureOnlyOverTLS(t *testing.T) {
	s := newTestServer(t, testConfig())
	post := func(tlsOn bool) string {
		form := url.Values{"lang": {"es"}}
		req := httptest.NewRequest(http.MethodPost, "/api/lang", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if tlsOn {
			req.TLS = &tls.ConnectionState{}
		}
		rec := httptest.NewRecorder()
		s.handleAPISetLang(rec, req)
		return rec.Header().Get("Set-Cookie")
	}
	if c := post(false); strings.Contains(c, "Secure") {
		t.Errorf("plain HTTP: %q", c)
	}
	if c := post(true); !strings.Contains(c, "Secure") {
		t.Errorf("TLS: %q", c)
	}
}
