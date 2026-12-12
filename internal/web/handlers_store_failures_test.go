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
	"github.com/drumandbytes/delistd/internal/social"
)

func formPost(handler http.HandlerFunc, target, rawBody string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(rawBody))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	handler(rec, req)
	return rec
}

func TestAccountHandlersRejectMalformedForms(t *testing.T) {
	s := parityServer(t)
	// "%zz" is not a valid escape, so ParseForm fails
	if rec := formPost(s.handleSettingsSocial, "/settings/social", "enabled=%zz"); rec.Code != http.StatusBadRequest {
		t.Errorf("settings/social bad form: %d", rec.Code)
	}
	req := withURLParam(httptest.NewRequest(http.MethodPost, "/accounts/facebook/mark", strings.NewReader("status=%zz")), "platformID", "facebook")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.handleAccountMark(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("mark bad form: %d", rec.Code)
	}
	if marks, _ := s.historyStore.AccountMarks("default"); len(marks) != 0 {
		t.Errorf("a rejected form stored marks: %v", marks)
	}
}

func TestAccountMarkReportsStoreFailure(t *testing.T) {
	s := parityServer(t)
	_ = s.historyStore.Close()
	form := url.Values{"status": {"have"}}
	req := withURLParam(httptest.NewRequest(http.MethodPost, "/accounts/facebook/mark", strings.NewReader(form.Encode())), "platformID", "facebook")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.handleAccountMark(rec, req)
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "Failed to save") {
		t.Errorf("closed store: %d %q", rec.Code, rec.Body.String())
	}
}

func TestSettingsSocialAllCategoriesMeansNoLimit(t *testing.T) {
	s := parityServer(t)
	form := url.Values{"enabled": {"1"}, "email": {"1"}, "account_replies": {"read"}, "categories": social.Categories}
	if rec := formPost(s.handleSettingsSocial, "/settings/social", form.Encode()); rec.Code != http.StatusSeeOther && rec.Code != http.StatusOK {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
	cfg := s.getConfig()
	if cfg.Social.Categories != nil {
		t.Errorf("all categories checked stored %v, want nil", cfg.Social.Categories)
	}
	if !cfg.Social.Email || cfg.Inbox.AccountReplies != "read" {
		t.Errorf("email/account_replies not saved: %+v / %q", cfg.Social, cfg.Inbox.AccountReplies)
	}
}

func TestSettingsSocialWithoutConfigRedirects(t *testing.T) {
	s := parityServer(t)
	s.config.Store(nil)
	rec := formPost(s.handleSettingsSocial, "/settings/social", "enabled=1")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/settings" {
		t.Errorf("no config: %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestSettingsSocialReportsSaveFailure(t *testing.T) {
	s := parityServer(t)
	s.configPath = unwritableConfigPath(t)
	rec := formPost(s.handleSettingsSocial, "/settings/social", "enabled=1")
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "Failed to save configuration") {
		t.Errorf("save failure: %d %q", rec.Code, rec.Body.String())
	}
}

// Replies that need the person are listed by platform name.
func TestAccountsPageListsNeedsYouRows(t *testing.T) {
	s := parityServer(t)
	cfg := *s.getConfig()
	on := true
	cfg.Social.Enabled = &on
	cfg.Social.Email = true
	s.config.Store(&cfg)
	for i, id := range []string{"facebook", "instagram"} {
		if _, ok := social.ByID(id); !ok {
			t.Skipf("platform %s missing", id)
		}
		if err := s.historyStore.SetAccountMark("default", id, history.AccountHave); err != nil {
			t.Fatal(err)
		}
		req := &history.AccountRequest{ProfileID: "default", PlatformID: id, To: id + "@example.com", Subject: "s", Body: "b",
			Method: history.AccountMailSMTP, Status: "sent", SentAt: time.Now().Add(-time.Hour)}
		if err := s.historyStore.AddAccountRequest(req); err != nil {
			t.Fatal(err)
		}
		if _, err := s.historyStore.AddAccountReplyIfNew(&history.AccountReply{RequestID: req.ID, MessageID: "<m" + id + ">",
			From: id + "@example.com", Subject: "Re", Body: "please confirm", Type: "confirmation_required", ReceivedAt: time.Now().Add(-time.Duration(i) * time.Minute)}); err != nil {
			t.Fatal(err)
		}
	}
	rec := accountsGet(s, "/accounts")
	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("accounts: %d", rec.Code)
	}
	fb, ig := strings.Index(body, "Facebook"), strings.Index(body, "Instagram")
	if fb < 0 || ig < 0 {
		t.Fatalf("both needs-you platforms should be listed (facebook %d, instagram %d)", fb, ig)
	}
}

func TestHistoryDeleteHandlersReportStoreFailure(t *testing.T) {
	for _, what := range []string{"requests", "accounts"} {
		s := smokeServer(t)
		_ = s.historyStore.Close()
		rec := do(t, s, http.MethodDelete, "/api/history?what="+what, false)
		if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "error") {
			t.Errorf("what=%s on closed store: %d %s", what, rec.Code, rec.Body.String())
		}
	}
}

func TestResponseHandlersReportStoreFailure(t *testing.T) {
	s := smokeServer(t)
	_ = s.historyStore.Close()
	if rec := do(t, s, http.MethodPost, "/api/pipeline/responses/1/reviewed", false); rec.Code != http.StatusInternalServerError {
		t.Errorf("reviewed on closed store: %d %s", rec.Code, rec.Body.String())
	}
	if rec := post(t, s, "/api/pipeline/responses/1/type", url.Values{"type": {"rejected"}}); rec.Code != http.StatusInternalServerError {
		t.Errorf("type on closed store: %d %s", rec.Code, rec.Body.String())
	}
}

func TestExcludeBrokerWithoutConfigStillSaves(t *testing.T) {
	s := smokeServer(t)
	s.config.Store(nil)
	rec := do(t, s, http.MethodPost, "/api/brokers/spokeo/exclude", true)
	if rec.Code >= 500 {
		t.Fatalf("exclude without config: %d %s", rec.Code, rec.Body.String())
	}
	if cfg := s.getConfig(); cfg == nil || len(cfg.Options.ExcludedBrokers) == 0 {
		t.Errorf("exclusion not recorded: %+v", cfg)
	}
}

func TestInboxScanReportsConnectAndFetchFailures(t *testing.T) {
	in := imapServer(t)
	bad := in
	bad.Folder = "NoSuchFolder"
	s := withInbox(t, bad)
	if body := do(t, s, http.MethodPost, "/api/inbox/scan", true).Body.String(); !strings.Contains(body, "Failed to fetch emails") {
		t.Errorf("missing folder: %s", body)
	}
	bad = in
	bad.Password = "wrong-password"
	s = withInbox(t, bad)
	if body := do(t, s, http.MethodPost, "/api/inbox/scan", true).Body.String(); !strings.Contains(body, "Failed to connect to inbox") {
		t.Errorf("bad password: %s", body)
	}
}
