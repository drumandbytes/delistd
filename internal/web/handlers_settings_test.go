// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
)

// Saving inbox settings must set server/port: the form stores straight into
// the live config, and zero values broke the next scan with "dial tcp :0".
// Without JS the server fields post empty, so the preset fills them.
func TestHandleSettingsInboxFillsServerFromPreset(t *testing.T) {
	for _, tc := range []struct {
		provider, server string
		port             int
	}{
		{"gmail", "imap.gmail.com", 993},
		{"proton", "127.0.0.1", 1143},
	} {
		s := newTestServer(t, testConfig())
		s.configPath = filepath.Join(t.TempDir(), "config.yaml")

		form := url.Values{
			"mail_provider": {tc.provider},
			"mail_address":  {"user@example.org"},
			"mail_password": {"app-password"},
		}
		req := httptest.NewRequest(http.MethodPost, "/settings/inbox", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()

		s.handleSettingsInbox(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d: %s", tc.provider, w.Code, w.Body.String())
		}
		cfg := s.getConfig()
		if cfg.Inbox.Server != tc.server || cfg.Inbox.Port != tc.port {
			t.Errorf("%s: inbox = %s:%d, want %s:%d", tc.provider, cfg.Inbox.Server, cfg.Inbox.Port, tc.server, tc.port)
		}
		if cfg.Inbox.Email != "user@example.org" || cfg.Inbox.Password != "app-password" || !cfg.Inbox.Enabled {
			t.Errorf("%s: expected submitted account to be saved and enabled, got email=%q password set=%v", tc.provider, cfg.Inbox.Email, cfg.Inbox.Password != "")
		}
	}
}

func postInbox(t *testing.T, s *Server, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/settings/inbox", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	s.handleSettingsInbox(w, req)
	return w
}

// The inbox form edits the scan folder and the archive settings; a post from
// a page without those fields keeps the saved ones.
func TestHandleSettingsInboxFolders(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	account := url.Values{"mail_provider": {"gmail"}, "mail_address": {"user@example.org"}, "mail_password": {"pw"}}

	form := url.Values{"folder": {" Brokers "}, "archive_folder": {"Done"}, "auto_archive": {"1"}}
	for k, v := range account {
		form[k] = v
	}
	if w := postInbox(t, s, form); w.Code != http.StatusOK {
		t.Fatalf("got %d: %s", w.Code, w.Body.String())
	}
	in := s.getConfig().Inbox
	if in.Folder != "Brokers" || in.ArchiveFolder != "Done" || !in.AutoArchive {
		t.Fatalf("folders not saved: %+v", in)
	}

	// Unchecked box with the fields present turns archiving off.
	form.Del("auto_archive")
	postInbox(t, s, form)
	if s.getConfig().Inbox.AutoArchive {
		t.Error("an unchecked auto_archive stayed on")
	}

	// No folder fields at all (an older page): saved values survive.
	form.Set("auto_archive", "1")
	postInbox(t, s, form)
	postInbox(t, s, account)
	in = s.getConfig().Inbox
	if in.Folder != "Brokers" || in.ArchiveFolder != "Done" || !in.AutoArchive {
		t.Errorf("a post without folder fields changed them: %+v", in)
	}

	// Line breaks in a folder name are refused.
	bad := url.Values{"folder": {"INBOX\r\nA1 DELETE"}}
	for k, v := range account {
		bad[k] = v
	}
	w := postInbox(t, s, bad)
	if !strings.Contains(w.Body.String(), "can&#39;t contain line breaks") || s.getConfig().Inbox.Folder != "Brokers" {
		t.Errorf("line break accepted: folder=%q", s.getConfig().Inbox.Folder)
	}
}

// A send-only preset (SES) has no IMAP: the form must refuse, not save :0.
func TestHandleSettingsInboxRejectsSendOnlyPreset(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	form := url.Values{"mail_provider": {"ses"}, "mail_address": {"user@example.org"}, "mail_password": {"pw"}}
	req := httptest.NewRequest(http.MethodPost, "/settings/inbox", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	s.handleSettingsInbox(httptest.NewRecorder(), req)
	if s.getConfig().Inbox.Enabled {
		t.Error("send-only preset enabled an inbox with no server")
	}
}

func postOptions(t *testing.T, s *Server, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/settings/options", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	s.handleSettingsOptions(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	return w
}

func validOptions() url.Values {
	return url.Values{
		"template":            {"ccpa"},
		"rate_limit_ms":       {"1500"},
		"daily_send_limit":    {"100"},
		"broker_list":         {"verified"},
		"regions":             {"eu", "global"},
		"excluded_categories": {" Requires-ID, ,foo "},
	}
}

func TestHandleSettingsOptionsSaves(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	w := postOptions(t, s, validOptions())
	if !strings.Contains(w.Body.String(), "Request options saved.") {
		t.Fatalf("no success message: %s", w.Body.String())
	}
	o := s.getConfig().Options
	if o.Template != "ccpa" || o.RateLimitMs != 1500 || o.DailySendLimit != 100 || o.BrokerList != "verified" {
		t.Errorf("options not applied: %+v", o)
	}
	if strings.Join(o.Regions, ",") != "eu,global" || strings.Join(o.ExcludedCategories, ",") != "requires-id,foo" {
		t.Errorf("regions/categories wrong: %v %v", o.Regions, o.ExcludedCategories)
	}
}

func TestHandleSettingsOptionsManualSend(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	form := validOptions()
	form.Set("manual_send", "1")
	postOptions(t, s, form)
	if !s.getConfig().IsManualSend() {
		t.Fatal("manual send not saved")
	}

	// Turning it off with no email account must be refused.
	cfg := *s.getConfig()
	cfg.Email = config.EmailConfig{}
	s.config.Store(&cfg)
	w := postOptions(t, s, validOptions())
	if strings.Contains(w.Body.String(), "Request options saved.") || !s.getConfig().IsManualSend() {
		t.Error("left manual mode without an email account")
	}

	// With an account it switches back to SMTP.
	cfg.Email.SMTP.Host = "smtp.example.org"
	s.config.Store(&cfg)
	postOptions(t, s, validOptions())
	if s.getConfig().IsManualSend() {
		t.Error("still manual after unchecking with an account")
	}
}

func TestHandleSettingsOptionsRejectsBadInput(t *testing.T) {
	for name, mutate := range map[string]func(url.Values){
		"template":       func(f url.Values) { f.Set("template", "nope") },
		"negative rate":  func(f url.Values) { f.Set("rate_limit_ms", "-1") },
		"rate not int":   func(f url.Values) { f.Set("rate_limit_ms", "x") },
		"zero daily":     func(f url.Values) { f.Set("daily_send_limit", "0") },
		"broker list":    func(f url.Values) { f.Set("broker_list", "huge") },
		"region":         func(f url.Values) { f.Set("regions", "mars") },
		"custom empty":   func(f url.Values) { f.Set("template", "custom") },
		"custom syntax":  func(f url.Values) { f.Set("custom_template", "Hi {{.FullName") },
		"custom unknown": func(f url.Values) { f.Set("custom_template", "Hi {{.Nope}}") },
	} {
		s := newTestServer(t, testConfig())
		s.configPath = filepath.Join(t.TempDir(), "config.yaml")
		before := s.getConfig().Options
		form := validOptions()
		mutate(form)
		w := postOptions(t, s, form)
		if strings.Contains(w.Body.String(), "Request options saved.") {
			t.Errorf("%s: accepted", name)
		}
		if got := s.getConfig().Options; got.Template != before.Template || got.RateLimitMs != before.RateLimitMs {
			t.Errorf("%s: config changed despite error", name)
		}
	}
}

func TestHandleSettingsOptionsCustomTemplate(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	form := validOptions()
	form.Set("template", "custom")
	form.Set("custom_template", "Subject: Please erase me\r\n\r\nDear {{.BrokerName}}, from {{.FullName}}")
	postOptions(t, s, form)

	if s.getConfig().Options.Template != "custom" {
		t.Fatal("custom template not selected")
	}
	b := s.brokers().Brokers[0]
	mail, err := s.tmplEngine.Render("custom", s.getConfig().GetProfiles()[0].Profile, b)
	if err != nil {
		t.Fatal(err)
	}
	if mail.Subject != "Please erase me" || !strings.Contains(mail.Body, "Dear "+b.Name+",") {
		t.Errorf("unexpected render: %q / %q", mail.Subject, mail.Body)
	}
}

func TestHandleSettingsOptionsFullListAndSaveFailure(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	form := validOptions()
	postOptions(t, s, form) // verified
	form.Set("broker_list", "full")
	postOptions(t, s, form)
	if got := s.getConfig().Options.BrokerList; got != "" {
		t.Errorf("full list stored as %q, want empty", got)
	}

	// A config path under a regular file can't be written.
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s.configPath = filepath.Join(blocker, "config.yaml")
	form.Set("rate_limit_ms", "42")
	w := postOptions(t, s, form)
	if !strings.Contains(w.Body.String(), "Failed to save configuration") {
		t.Error("save failure not reported")
	}
}

func TestHandleSettingsOptionsNoConfig(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.config.Store(nil)
	w := postOptions(t, s, validOptions())
	if strings.Contains(w.Body.String(), "Request options saved.") {
		t.Error("saved without a config")
	}
}

func TestHandleSettingsOptionsBadFormAndBrokerReloadFailure(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")

	req := httptest.NewRequest(http.MethodPost, "/settings/options?%zz", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	s.handleSettingsOptions(w, req)
	if !strings.Contains(w.Body.String(), "Failed to parse form") {
		t.Error("bad form not reported")
	}

	s.BrokerOverride = filepath.Join(t.TempDir(), "missing.yaml")
	w = postOptions(t, s, validOptions()) // switches to the verified list
	if !strings.Contains(w.Body.String(), "reloading the broker list failed") {
		t.Error("reload failure not reported")
	}
}

func TestHandleSettingsOptionsCPATemplate(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	form := validOptions()
	form.Set("template", "cpa")
	w := postOptions(t, s, form)
	body := w.Body.String()
	if !strings.Contains(body, "Request options saved.") {
		t.Fatalf("CPA template not saved: %s", body)
	}
	if s.getConfig().Options.Template != "cpa" {
		t.Errorf("Template = %q, want %q", s.getConfig().Options.Template, "cpa")
	}
}

func TestHandleSettingsOptionsDryRunBrokerFileExcluded(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	own := filepath.Join(t.TempDir(), "mine.yaml")
	if err := os.WriteFile(own, []byte("brokers:\n  - id: mine\n    name: Mine\n    email: a@b.example\n    region: eu\n    category: marketing\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	form := validOptions()
	form.Set("dry_run", "1")
	form.Set("broker_file", own)
	form.Set("excluded_brokers", " acme, Globex ,")
	postOptions(t, s, form)
	o := s.getConfig().Options
	if !o.DryRun || o.BrokerFile != own || strings.Join(o.ExcludedBrokers, "|") != "acme|Globex" {
		t.Errorf("options not applied: %+v", o)
	}

	// an older page posts none of the new text fields: they are kept
	postOptions(t, s, validOptions())
	o = s.getConfig().Options
	if o.BrokerFile != own || len(o.ExcludedBrokers) != 2 || o.DryRun {
		t.Errorf("a post without the new fields changed them (dry run is a checkbox, so off): %+v", o)
	}

	form.Set("broker_file", filepath.Join(t.TempDir(), "missing.yaml"))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/settings/options", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	s.handleSettingsOptions(rec, req)
	if !strings.Contains(rec.Body.String(), "Can&#39;t read the broker list file") || s.getConfig().Options.BrokerFile != own {
		t.Error("a missing broker file was accepted")
	}
}

func TestHandleSettingsOptionsMinimalDetails(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	form := validOptions()
	form.Set("minimal_details", "1")
	postOptions(t, s, form)
	if !s.getConfig().Options.MinimalDetails {
		t.Fatal("minimal_details not saved")
	}
	postOptions(t, s, validOptions())
	if s.getConfig().Options.MinimalDetails {
		t.Error("unticking did not clear minimal_details")
	}
}

func TestHandleSettingsOptionsBCCSelf(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	form := validOptions()
	form.Set("bcc_self", "1")
	postOptions(t, s, form)
	o := s.getConfig().Options
	if !o.BCCSelf {
		t.Fatal("bcc_self not saved")
	}
	if want := form.Get("daily_send_limit"); strconv.Itoa(o.DailySendLimit) != want {
		t.Errorf("the saved limit changed to %d, want %s", o.DailySendLimit, want)
	}
	postOptions(t, s, validOptions())
	if s.getConfig().Options.BCCSelf {
		t.Error("unticking did not clear bcc_self")
	}
}

func TestHandleSettingsOptionsFollowUp(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	if s.getConfig().Options.FollowUp {
		t.Fatal("followup must default to off")
	}
	form := validOptions()
	form.Set("followup", "1")
	postOptions(t, s, form)
	if !s.getConfig().Options.FollowUp {
		t.Fatal("followup not saved")
	}
	postOptions(t, s, validOptions())
	if s.getConfig().Options.FollowUp {
		t.Error("unticking did not clear followup")
	}
}

func TestHandleSettingsOptionsAIProviders(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	if s.getConfig().Options.AIProviders {
		t.Fatal("ai_providers must default to off")
	}
	form := validOptions()
	form.Set("ai_providers", "1")
	postOptions(t, s, form)
	if !s.getConfig().Options.AIProviders {
		t.Fatal("ai_providers not saved")
	}
	postOptions(t, s, validOptions())
	if s.getConfig().Options.AIProviders {
		t.Error("unticking did not clear ai_providers")
	}
}

func TestHandleSettingsPipeline(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	post := func(form url.Values) string {
		req := httptest.NewRequest(http.MethodPost, "/settings/pipeline", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		s.handleSettingsPipeline(w, req)
		return w.Body.String()
	}
	if body := post(url.Values{"browser_headless": {"false"}, "browser_timeout_sec": {"45"}}); !strings.Contains(body, "Browser settings saved.") {
		t.Fatalf("not saved: %s", body)
	}
	p := s.getConfig().Pipeline
	if p.Headless() || p.BrowserTimeoutSec != 45 {
		t.Errorf("pipeline = %+v", p)
	}
	for _, bad := range []string{"0", "abc", "99999"} {
		if body := post(url.Values{"browser_headless": {"true"}, "browser_timeout_sec": {bad}}); !strings.Contains(body, "Browser timeout must be") {
			t.Errorf("timeout %q accepted", bad)
		}
	}
	if s.getConfig().Pipeline.BrowserTimeoutSec != 45 {
		t.Error("a rejected post changed the timeout")
	}
}

func TestHandleSettingsInboxCanBeTurnedOff(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	postInbox(t, s, url.Values{"mail_provider": {"gmail"}, "mail_address": {"user@example.org"}, "mail_password": {"pw"}})
	if !s.getConfig().Inbox.Enabled {
		t.Fatal("inbox not enabled")
	}
	postInbox(t, s, url.Values{"disable": {"1"}})
	in := s.getConfig().Inbox
	if in.Enabled || in.Email != "user@example.org" || in.Password != "pw" {
		t.Errorf("turning off should keep the account: %+v", in)
	}
}

func TestSettingsRegionNote(t *testing.T) {
	page := func(country string, regions []string) string {
		cfg := testConfig()
		cfg.Profiles[0].Country = country
		cfg.Options.Regions = regions
		s := newTestServer(t, cfg)
		s.brokerDB.Store(&broker.BrokerDatabase{Brokers: []broker.Broker{{ID: "a", Region: "us"}, {ID: "b", Region: "eu"}}})
		return do(t, s, http.MethodGet, "/settings", false).Body.String()
	}
	if b := page("GB", nil); !strings.Contains(b, "For United Kingdom:") || !strings.Contains(b, "in the whole list") {
		t.Error("non-US profile with no regions should get the note")
	}
	if strings.Contains(page("US", nil), "in the whole list") {
		t.Error("US profile should not get the note")
	}
	if strings.Contains(page("GB", []string{"eu"}), "in the whole list") {
		t.Error("note should vanish once regions are set")
	}
}

func TestHandleSettingsOptionsEnglishCopy(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	post := func(kinds ...string) {
		form := validOptions()
		form.Set("english_copy_form", "1")
		for _, k := range kinds {
			form.Set("english_copy_"+k, "1")
		}
		postOptions(t, s, form)
	}
	if len(s.getConfig().Options.EnglishCopy) != 0 {
		t.Fatal("english_copy must default to off")
	}
	post("removal", "complaint")
	o := s.getConfig().Options
	if !o.EnglishCopyFor("removal") || o.EnglishCopyFor("followup") || !o.EnglishCopyFor("complaint") {
		t.Errorf("selection not saved: %#v", o.EnglishCopy)
	}
	post()
	o = s.getConfig().Options
	if len(o.EnglishCopy) != 0 {
		t.Errorf("unticking everything must switch it off: %#v", o.EnglishCopy)
	}
	// a post from a page without the boxes leaves the setting alone
	post("followup")
	postOptions(t, s, validOptions())
	if !s.getConfig().Options.EnglishCopyFor("followup") {
		t.Error("a form without english_copy_form changed the setting")
	}
}

func TestSettingsEnglishCopyDrivesTheDraftPreview(t *testing.T) {
	s := smokeServer(t)
	s.getConfig().Profiles[0].Country = "FR"
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	draft := func() string {
		for i := range s.brokers().Brokers { // saving settings may reload the list
			s.brokers().Brokers[i].Language = "de"
		}
		rec := httptest.NewRecorder()
		s.setupRouter().ServeHTTP(rec, loopbackRequest(http.MethodGet, "/export/drafts.zip", nil))
		zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range zr.File {
			if f.Name == "spokeo.eml" {
				rc, _ := f.Open()
				b, _ := io.ReadAll(rc)
				_ = rc.Close()
				return string(b)
			}
		}
		names := []string{}
		for _, f := range zr.File {
			names = append(names, f.Name)
		}
		t.Fatalf("no spokeo.eml in the zip (%d %v)", rec.Code, names)
		return ""
	}
	if strings.Contains(draft(), "English version") {
		t.Fatal("copy on before it was switched on")
	}
	form := validOptions()
	form.Del("regions") // Spokeo is a US broker
	form.Set("template", "gdpr")
	form.Set("broker_list", "full")
	form.Set("english_copy_form", "1")
	form.Set("english_copy_removal", "1")
	postOptions(t, s, form)
	if got := draft(); !strings.Contains(got, "English version") || !strings.Contains(got, "Dear Spokeo privacy team") {
		t.Errorf("combined letter missing from the draft:\n%s", got)
	}
}

func TestScopeChoicesReadGlobalLikeInRegions(t *testing.T) {
	for _, tc := range []struct {
		regions []string
		checked string
		custom  bool
	}{
		{nil, "", false},
		{[]string{"eu"}, "eu", false},
		{[]string{"EU", "global"}, "eu", false},
		{[]string{"global", "us"}, "us", false},
		{[]string{"us", "global", "eu"}, "eu,us", true},
		{[]string{"global"}, "global", true},
	} {
		cfg := testConfig()
		cfg.Options.Regions = tc.regions
		for _, c := range scopeChoices(cfg) {
			if c.Checked && (c.Value != tc.checked || (c.Custom != "") != tc.custom) {
				t.Errorf("%v checks %+v, want %q", tc.regions, c, tc.checked)
			}
		}
	}
}
