// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

func accountMailReq(s *Server, h http.HandlerFunc, method, id string, form url.Values) *httptest.ResponseRecorder {
	req := withURLParam(httptest.NewRequest(method, "/accounts/"+id+"/email", strings.NewReader(form.Encode())), "platformID", id)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}

func TestAccountEmailComposeAndSend(t *testing.T) {
	s := parityServer(t)
	relay := smtptest.Start(t)
	cfg := *s.getConfig()
	cfg.Email = relay.Email("jane@example.com")
	cfg.Social.Email = true
	s.config.Store(&cfg)
	get := func() *httptest.ResponseRecorder {
		return accountMailReq(s, s.handleAccountEmail, http.MethodGet, "kick", nil)
	}

	if !strings.Contains(get().Body.String(), "mark Kick as an account you have") {
		t.Fatal("composer opened for an account that isn't marked")
	}
	_ = s.historyStore.SetAccountMark("default", "kick", "have")
	body := get().Body.String()
	if !strings.Contains(body, "support@kick.com") || !strings.Contains(body, `value="send"`) {
		t.Fatalf("composer missing address or send button:\n%s", body)
	}
	if !strings.Contains(accountsGet(s, "/accounts?view=mine").Body.String(), "Write the deletion email") {
		t.Error("row has no link to the composer")
	}

	login := accountMailReq(s, s.handleAccountLogin, http.MethodPost, "kick", url.Values{"login": {"jane99"}})
	if login.Code != http.StatusSeeOther || !strings.Contains(get().Body.String(), "Username: jane99") {
		t.Fatalf("login not in the draft: %d", login.Code)
	}

	if rec := accountMailReq(s, s.handleAccountEmailSend, http.MethodPost, "kick", url.Values{"action": {"send"}, "subject": {"Hi"}, "body": {""}}); !strings.Contains(rec.Body.String(), "be empty") {
		t.Error("empty message accepted")
	}
	rec := accountMailReq(s, s.handleAccountEmailSend, http.MethodPost, "kick", url.Values{"action": {"send"}, "subject": {"Delete me"}, "body": {"Please delete jane99"}, "to": {"attacker@evil.example"}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("send: %d %s", rec.Code, rec.Body.String())
	}
	if got := relay.Recipients(); len(got) != 1 || got[0] != "support@kick.com" {
		t.Fatalf("recipients = %v; the address must come from the checklist, not the form", got)
	}
	if !strings.Contains(get().Body.String(), "waiting for a reply") {
		t.Error("composer doesn't show the sent request")
	}
	if rec := accountMailReq(s, s.handleAccountEmailSend, http.MethodPost, "kick", url.Values{"action": {"send"}, "subject": {"Again"}, "body": {"x"}}); len(relay.Recipients()) != 1 {
		t.Errorf("second send went out inside the cooldown (%d)", rec.Code)
	}
}

func TestAccountEmailShowsFailedSend(t *testing.T) {
	s := parityServer(t)
	cfg := *s.getConfig()
	cfg.Social.Email = true
	s.config.Store(&cfg)
	_ = s.historyStore.SetAccountMark("default", "kick", "have")
	_ = s.historyStore.AddAccountRequest(&history.AccountRequest{ProfileID: "default", PlatformID: "kick", To: "support@kick.com", Subject: "s", Body: "b",
		Method: history.AccountMailSMTP, Status: "failed", Error: "550 relay denied", SentAt: time.Now()})
	body := accountMailReq(s, s.handleAccountEmail, http.MethodGet, "kick", nil).Body.String()
	if !strings.Contains(body, "could not be sent") || !strings.Contains(body, "550 relay denied") || strings.Contains(body, "waiting for a reply") {
		t.Errorf("failed send not shown as failed:\n%s", body)
	}
}

func TestAccountEmailOffByDefault(t *testing.T) {
	s := parityServer(t)
	_ = s.historyStore.SetAccountMark("default", "kick", "have")
	if !strings.Contains(accountMailReq(s, s.handleAccountEmail, http.MethodGet, "kick", nil).Body.String(), "turned off") {
		t.Error("composer available while social.email is off")
	}
	if strings.Contains(accountsGet(s, "/accounts?view=mine").Body.String(), "deletion email") {
		t.Error("row offers the composer while social.email is off")
	}
}

func TestAccountsPageListsRepliesThatNeedYou(t *testing.T) {
	s := parityServer(t)
	cfg := *s.getConfig()
	cfg.Social.Email = true
	s.config.Store(&cfg)
	_ = s.historyStore.SetAccountMark("default", "kick", "have")
	req := &history.AccountRequest{ProfileID: "default", PlatformID: "kick", To: "support@kick.com", Subject: "s", Body: "b", Method: history.AccountMailSMTP, Status: "sent", SentAt: time.Now().Add(-time.Hour)}
	_ = s.historyStore.AddAccountRequest(req)
	if strings.Contains(accountsGet(s, "/accounts?view=mine").Body.String(), "Replies that need you") {
		t.Fatal("banner shown while only waiting")
	}
	_, _ = s.historyStore.AddAccountReplyIfNew(&history.AccountReply{RequestID: req.ID, MessageID: "<r>", From: "support@kick.com", Subject: "Confirm", Body: "click", Type: "confirmation_required", ReceivedAt: time.Now()})
	body := accountsGet(s, "/accounts?view=mine").Body.String()
	if !strings.Contains(body, "Replies that need you") || !strings.Contains(body, "/accounts/kick/email") {
		t.Errorf("banner missing:\n%s", body)
	}
}
