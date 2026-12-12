// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestOAuthStartRateLimited(t *testing.T) {
	s := smokeServer(t)
	s.rateLimiter = NewRateLimiter(0, time.Minute)
	rec := post(t, s, "/oauth/start", url.Values{"mail_address": {"me@outlook.com"}})
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), "Too many sign-in attempts") {
		t.Errorf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestSignInCheckErrorWrapsCause(t *testing.T) {
	cause := errors.New("boom")
	e := signInCheckError{"sending", cause}
	if e.Error() != "sending: boom" || !errors.Is(e, cause) {
		t.Errorf("Error() = %q, Is = %v", e.Error(), errors.Is(e, cause))
	}
}

func TestSendAllRateLimited(t *testing.T) {
	s := smokeServer(t)
	s.rateLimiter = NewRateLimiter(0, time.Minute)
	if rec := post(t, s, "/api/send-all", nil); rec.Code != http.StatusTooManyRequests {
		t.Errorf("send-all: %d", rec.Code)
	}
}
