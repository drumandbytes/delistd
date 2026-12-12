// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

func TestRequestLangNormalisesTags(t *testing.T) {
	for header, want := range map[string]string{
		"nb-NO":       "no",
		"nn":          "no",
		"pt-BR":       "pt-br",
		"es-MX":       "es-419",
		"de;q=0.5,fr": "fr",
	} {
		req := loopbackRequest(http.MethodGet, "/", nil)
		req.Header.Set("Accept-Language", header)
		if got := requestLang(req); got != want {
			t.Errorf("Accept-Language %q -> %q, want %q", header, got, want)
		}
	}
}

func TestSetLangRedirectsAndSetsCookie(t *testing.T) {
	s := smokeServer(t)
	rec := post(t, s, "/api/lang", url.Values{"lang": {"fr"}})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Errorf("default redirect: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if c := rec.Result().Cookies(); len(c) != 1 || c[0].Value != "fr" {
		t.Errorf("cookie = %v", c)
	}
	rec = post(t, s, "/api/lang", url.Values{"lang": {"xx-bogus"}, "redirect": {"/settings"}})
	if rec.Header().Get("Location") != "/settings" || len(rec.Result().Cookies()) != 0 {
		t.Errorf("unsupported lang: %q cookies=%v", rec.Header().Get("Location"), rec.Result().Cookies())
	}
}

func TestTranslatingWriterPassThrough(t *testing.T) {
	rec := httptest.NewRecorder()
	tw := &translatingWriter{ResponseWriter: rec, lang: "fr"}
	tw.Header().Set("Content-Type", "application/json")
	tw.WriteHeader(http.StatusTeapot)
	tw.Flush()
	if rec.Code != http.StatusTeapot || !rec.Flushed || tw.Unwrap() != http.ResponseWriter(rec) {
		t.Errorf("code=%d flushed=%v", rec.Code, rec.Flushed)
	}
	// HTML is held back until finish, so Flush must not leak it early.
	rec = httptest.NewRecorder()
	tw = &translatingWriter{ResponseWriter: rec, lang: "fr"}
	tw.Header().Set("Content-Type", "text/html")
	tw.WriteHeader(http.StatusAccepted)
	tw.Flush()
	if rec.Flushed || rec.Body.Len() != 0 || tw.status != http.StatusAccepted {
		t.Errorf("html leaked: flushed=%v body=%q status=%d", rec.Flushed, rec.Body.String(), tw.status)
	}
}

func TestAckNoticeValidationAndRedirect(t *testing.T) {
	s := smokeServer(t)
	if rec := post(t, s, "/api/notices/ack", url.Values{"id": {"law-nope"}}); rec.Code != http.StatusBadRequest {
		t.Errorf("unknown law: %d", rec.Code)
	}
	var id string
	for k := range lawNames {
		id = "law-" + k
		break
	}
	if rec := post(t, s, "/api/notices/ack", url.Values{"id": {id[len("law-"):]}}); rec.Code != http.StatusBadRequest {
		t.Errorf("missing law- prefix: %d", rec.Code)
	}
	rec := post(t, s, "/api/notices/ack", url.Values{"id": {id}, "keep_gdpr": {"1"}})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Fatalf("ack: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if o := s.getConfig().Options; !o.NoLocalLaw || len(o.NoticesSeen) != 1 || o.NoticesSeen[0] != id {
		t.Errorf("options = %+v", o)
	}
	post(t, s, "/api/notices/ack", url.Values{"id": {id}})
	if n := len(s.getConfig().Options.NoticesSeen); n != 1 {
		t.Errorf("notice recorded twice: %d", n)
	}
	if lawNoticeFor(nil, config.NamedProfile{}) != nil {
		t.Error("nil config must give no notice")
	}
}

func TestHostAllowedEdgeCases(t *testing.T) {
	cases := []struct {
		host    string
		allowed []string
		want    bool
	}{
		{"127.0.0.2:8080", nil, true},
		{"[::1]:8080", nil, true},
		{"tower", []string{" ", "local"}, true},
		{"1.2.3.4", []string{"local"}, false},
		{"unraid.lan:9000", []string{"unraid.lan:80"}, true},
		{"10.1.2.3", []string{"private"}, true},
		{"8.8.8.8", []string{"private"}, false},
		{"example.com", []string{""}, false},
	}
	for _, c := range cases {
		if got := isHostAllowed(c.host, c.allowed); got != c.want {
			t.Errorf("isHostAllowed(%q, %q) = %v", c.host, c.allowed, got)
		}
	}
	if isPrivateOrLocalIP(nil) || isLocalName("") || isLocalName("1.2.3.4") {
		t.Error("nil/empty/IP inputs must not count as local")
	}
}

func TestDictAndIconErrors(t *testing.T) {
	if _, err := dict("a"); err == nil {
		t.Error("odd args accepted")
	}
	if _, err := dict(1, "v"); err == nil {
		t.Error("non-string key accepted")
	}
	if m, err := dict("a", 1); err != nil || m["a"] != 1 {
		t.Errorf("dict = %v %v", m, err)
	}
	if icon("no-such-icon", "x") != "" {
		t.Error("unknown icon rendered")
	}
}

func TestMailFormValidate(t *testing.T) {
	if e := (mailForm{}).validate("smtp", true); e["mail_address"] != "Email address is required" || e["mail_password"] == "" || e["smtp_host"] == "" {
		t.Errorf("empty form: %v", e)
	}
	if e := (mailForm{Address: "nope", Password: "p", SMTPHost: "h", SMTPPort: 587}).validate("smtp", true); len(e) != 1 || e["mail_address"] != "Please enter a valid email address" {
		t.Errorf("bad address: %v", e)
	}
	if e := (mailForm{Address: "a@b.example", OAuth: true}).validate("smtp", true); e["oauth"] == "" {
		t.Errorf("oauth without client id: %v", e)
	}
	if e := (mailForm{Address: "a@b.example", Password: "p"}).validate("imap", true); e["imap_host"] == "" || e["smtp_host"] != "" {
		t.Errorf("imap mode: %v", e)
	}
}

func TestTaskScreenshotNotFound(t *testing.T) {
	if rec := do(t, smokeServer(t), http.MethodGet, "/tasks/abc/screenshot", false); rec.Code != http.StatusNotFound {
		t.Errorf("bad id: %d", rec.Code)
	}
	if rec := do(t, nilStoreServer(t), http.MethodGet, "/tasks/1/screenshot", false); rec.Code != http.StatusNotFound {
		t.Errorf("no db: %d", rec.Code)
	}
}

func TestAutomationNilStore(t *testing.T) {
	if rec := do(t, nilStoreServer(t), http.MethodGet, "/automation", false); rec.Code != http.StatusInternalServerError {
		t.Errorf("GET without a db: %d", rec.Code)
	}
	if rec := post(t, nilStoreServer(t), "/automation/approve", url.Values{"id": {"1"}}); rec.Code != http.StatusInternalServerError {
		t.Errorf("approve without a db: %d", rec.Code)
	}
}

func TestJobCancelIgnoresFinishedJob(t *testing.T) {
	job := NewJobManager().Create(1, "p")
	job.Cancel()
	if job.GetStatus() != JobStatusCancelled {
		t.Fatalf("status = %v", job.GetStatus())
	}
	job.Cancel()
	if job.GetStatus() != JobStatusCancelled {
		t.Errorf("second cancel changed status: %v", job.GetStatus())
	}
}
