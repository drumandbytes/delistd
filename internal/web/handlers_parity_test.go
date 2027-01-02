// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/drumandbytes/delistd/data"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/testenv"
)

func parityServer(t *testing.T) *Server {
	t.Helper()
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	s.brokerDB.Store(&broker.BrokerDatabase{Brokers: []broker.Broker{
		{ID: "acme", Name: "Acme Data", Email: "privacy@acme.example", Region: "eu"},
	}})
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	s.historyStore = store
	if err := store.Add(&history.Record{ProfileID: "default", BrokerID: "acme", BrokerName: "Acme Data",
		Email: "privacy@acme.example", Template: "gdpr", Status: history.StatusSent, SentAt: time.Now().AddDate(0, -2, 0)}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	return s
}

// The web download is the same report `delistd export` writes.
func TestHandleExportDownloadsActiveProfileReport(t *testing.T) {
	s := parityServer(t)

	rec := httptest.NewRecorder()
	s.handleExport(rec, httptest.NewRequest(http.MethodGet, "/export?format=json", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Disposition"), `attachment; filename="delistd-evidence-default-`) {
		t.Fatalf("got %d, disposition %q", rec.Code, rec.Header().Get("Content-Disposition"))
	}
	var rep struct {
		Brokers []struct {
			BrokerID     string `json:"broker_id"`
			PastDeadline bool   `json:"past_deadline"`
		} `json:"brokers"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil || len(rep.Brokers) != 1 || rep.Brokers[0].BrokerID != "acme" || !rep.Brokers[0].PastDeadline {
		t.Fatalf("report = %+v (%v)", rep, err)
	}

	html := httptest.NewRecorder()
	s.handleExport(html, httptest.NewRequest(http.MethodGet, "/export", nil))
	if html.Code != http.StatusOK || !strings.Contains(html.Body.String(), "Acme Data") {
		t.Fatalf("html export: %d", html.Code)
	}
	for _, q := range []string{"format=xml", "since=last-week"} {
		bad := httptest.NewRecorder()
		s.handleExport(bad, httptest.NewRequest(http.MethodGet, "/export?"+q, nil))
		if bad.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", q, bad.Code)
		}
	}
}

// Same as `delistd bounces mark`: the latest sent record becomes failed.
func TestHandleAPIMarkBounced(t *testing.T) {
	s := parityServer(t)

	req := withURLParam(httptest.NewRequest(http.MethodPost, "/api/brokers/acme/mark-bounced", nil), "brokerID", "acme")
	rec := httptest.NewRecorder()
	s.handleAPIMarkBounced(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Failed") {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	st, err := s.historyStore.GetBrokerStatus("default", "acme")
	if err != nil || st.Status != history.StatusFailed {
		t.Fatalf("status = %+v (%v), want failed", st, err)
	}

	missing := httptest.NewRecorder()
	s.handleAPIMarkBounced(missing, withURLParam(httptest.NewRequest(http.MethodPost, "/", nil), "brokerID", "nope"))
	if missing.Code != http.StatusNotFound {
		t.Errorf("unknown broker: got %d, want 404", missing.Code)
	}
}

// Same as `delistd update`, plus the running server switches to the
// new list without a restart.
func TestHandleSettingsBrokersUpdateReloadsList(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	s := parityServer(t)

	// Close to the embedded list, so the bulk-change safety check passes.
	embedded, err := broker.Validate(data.BrokersYAML, broker.MinSaneBrokerCount)
	if err != nil {
		t.Fatalf("embedded list: %v", err)
	}
	var yaml strings.Builder
	yaml.Write(data.BrokersYAML)
	for i := 0; i < 3; i++ {
		fmt.Fprintf(&yaml, "    - {id: extra%d, name: Extra %d, email: extra%d@example.com, region: eu}\n", i, i, i)
	}
	n := len(embedded.Brokers) + 3
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(yaml.String()))
	}))
	defer srv.Close()
	s.brokerUpdateURL = srv.URL

	rec := httptest.NewRecorder()
	s.handleSettingsBrokersUpdate(rec, httptest.NewRequest(http.MethodPost, "/settings/brokers/update", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Broker list updated") {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if got := len(s.brokers().Brokers); got != n {
		t.Fatalf("server still uses %d brokers, want the downloaded %d", got, n)
	}
}

// Same as `delistd brokers add`: saved to the user's own brokers file and live
// in the running server's list straight away.
func TestHandleBrokerNew(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	s := parityServer(t)

	post := func(form url.Values) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/brokers/new", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		s.handleBrokerNew(rec, req)
		return rec
	}

	for name, form := range map[string]url.Values{
		"no contact":      {"name": {"Corner Shop"}, "region": {"eu"}},
		"bad email":       {"name": {"Corner Shop"}, "email": {"not-an-email"}, "region": {"eu"}},
		"bad url":         {"name": {"Corner Shop"}, "opt_out_url": {"example.com/optout"}, "region": {"eu"}},
		"no name":         {"email": {"privacy@corner.example"}, "region": {"eu"}},
		"already in list": {"name": {"Acme Data"}, "email": {"x@acme.example"}, "region": {"eu"}},
	} {
		if rec := post(form); rec.Code != http.StatusOK {
			t.Errorf("%s: got %d, want the form re-rendered with an error", name, rec.Code)
		}
	}

	rec := post(url.Values{"name": {"Corner Shop"}, "email": {"privacy@corner.example"}, "region": {"eu"}, "category": {"Marketing"}})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/brokers?search=corner-shop" {
		t.Fatalf("got %d -> %q: %s", rec.Code, rec.Header().Get("Location"), rec.Body.String())
	}
	if b := s.brokers().FindByID("corner-shop"); b == nil || b.Category != "marketing" {
		t.Fatalf("not in the live list: %+v", b)
	}
	local, err := broker.LoadLocal()
	if err != nil || local.FindByID("corner-shop") == nil {
		t.Fatalf("not saved to %s (%v)", broker.LocalPath(), err)
	}
}

func TestHandleComplaintsZip(t *testing.T) {
	s := parityServer(t)
	s.getConfig().Profiles[0].Country = "DE"
	rec := httptest.NewRecorder()
	s.handleComplaintsZip(rec, httptest.NewRequest(http.MethodGet, "/export/complaints.zip?lang=en", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil || len(zr.File) != 1 || !strings.Contains(zr.File[0].Name, "acme") {
		t.Fatalf("zip = %v, %v", zr, err)
	}
}

func TestHandleComplaintsZipWarnsWithoutAddress(t *testing.T) {
	s := parityServer(t)
	s.getConfig().Profiles[0].Country = "RO"
	s.getConfig().Profiles[0].Address = ""
	rec := httptest.NewRecorder()
	s.handleComplaintsZip(rec, httptest.NewRequest(http.MethodGet, "/export/complaints.zip", nil))
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil || rec.Code != http.StatusOK {
		t.Fatalf("%d, %v", rec.Code, err)
	}
	found := false
	for _, f := range zr.File {
		found = found || f.Name == "READ-ME-FIRST.txt"
	}
	if !found {
		t.Errorf("no READ-ME-FIRST.txt in %d files", len(zr.File))
	}
}

func TestHandleComplaintsZipNeedsGDPRAuthority(t *testing.T) {
	s := parityServer(t)
	s.getConfig().Profiles[0].Country = "US"
	rec := httptest.NewRecorder()
	s.handleComplaintsZip(rec, httptest.NewRequest(http.MethodGet, "/export/complaints.zip", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestUILanguage(t *testing.T) {
	s := parityServer(t)
	router := s.setupRouter()
	get := func(accept, cookie string) string {
		req := loopbackRequest(http.MethodGet, "/brokers/history", nil)
		if accept != "" {
			req.Header.Set("Accept-Language", accept)
		}
		if cookie != "" {
			req.AddCookie(&http.Cookie{Name: langCookie, Value: cookie}) //nolint:gosec // test client cookie
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Body.String()
	}
	en := get("", "")
	if !strings.Contains(en, "Request History") || !strings.Contains(en, `<html lang="en">`) {
		t.Fatal("default page is not English")
	}
	de := get("de-DE,de;q=0.9,en;q=0.5", "")
	if !strings.Contains(de, "Anfrageverlauf") && strings.Contains(de, "Request History") {
		t.Error("Accept-Language de did not translate")
	}
	if !strings.Contains(de, `<html lang="de">`) {
		t.Error("html lang not set")
	}
	// the cookie beats the header; an unsupported language falls back to English
	if fr := get("de", "fr"); !strings.Contains(fr, `<html lang="fr">`) {
		t.Error("cookie should win")
	}
	if x := get("xx-YY", ""); !strings.Contains(x, "Request History") {
		t.Error("unsupported language should stay English")
	}

	rec := httptest.NewRecorder()
	form := url.Values{"lang": {"es"}, "redirect": {"/brokers/history"}}
	req := loopbackRequest(http.MethodPost, "/api/lang", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Set-Cookie"), langCookie+"=es") {
		t.Fatalf("set lang: %d %v", rec.Code, rec.Header())
	}
	// JSON and downloads are never rewritten
	jreq := loopbackRequest(http.MethodGet, "/api/job/active", nil)
	jreq.Header.Set("Accept-Language", "de")
	jrec := httptest.NewRecorder()
	router.ServeHTTP(jrec, jreq)
	if strings.Contains(jrec.Header().Get("Content-Type"), "html") {
		t.Error("expected a non-HTML response")
	}
}

func TestLawNoticeBanner(t *testing.T) {
	s := parityServer(t)
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	s.getConfig().Profiles[0].Country = "BR"
	router := s.setupRouter()
	page := func() string {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, loopbackRequest(http.MethodGet, "/brokers/history", nil))
		return rec.Body.String()
	}
	ack := func(extra url.Values) {
		form := url.Values{"id": {"law-lgpd"}, "redirect": {"/brokers/history"}}
		for k, v := range extra {
			form[k] = v
		}
		req := loopbackRequest(http.MethodPost, "/api/notices/ack", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("ack: %d %s", rec.Code, rec.Body.String())
		}
	}
	if !strings.Contains(page(), "instead of the GDPR one") {
		t.Fatal("banner missing for a Brazilian profile")
	}
	ack(url.Values{"keep_gdpr": {"1"}})
	if strings.Contains(page(), "instead of the GDPR one") {
		t.Error("banner still shown after dismissing")
	}
	if cfg := s.getConfig(); !cfg.Options.NoLocalLaw || cfg.RequestTemplate("BR") != "gdpr" {
		t.Errorf("keep_gdpr not applied: %+v", cfg.Options)
	}

	s.getConfig().Profiles[0].Country = "DE"
	if strings.Contains(page(), "instead of the GDPR one") {
		t.Error("banner shown outside a local-law country")
	}
}

func TestHandleComplaintsZipEnglishCopy(t *testing.T) {
	s := parityServer(t)
	s.getConfig().Profiles[0].Country = "DE"
	text := func() string {
		rec := httptest.NewRecorder()
		s.handleComplaintsZip(rec, httptest.NewRequest(http.MethodGet, "/export/complaints.zip", nil))
		zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
		if err != nil || len(zr.File) != 1 {
			t.Fatalf("zip: %v %d", err, rec.Code)
		}
		rc, _ := zr.File[0].Open()
		defer func() { _ = rc.Close() }()
		b, _ := io.ReadAll(rc)
		return string(b)
	}
	if strings.Contains(text(), "English version") {
		t.Error("complaint copy is off by default")
	}
	s.getConfig().Options.EnglishCopy = []string{"complaint"}
	if !strings.Contains(text(), "English version") {
		t.Error("complaint copy not added when switched on")
	}
}

// complaintReadMe downloads the zip for a profile in country; localLaw, when
// set, is the template of a newer request, which switches the letter to that law.
func complaintReadMe(t *testing.T, country, address, localLaw, cookie string) string {
	t.Helper()
	s := parityServer(t)
	if localLaw != "" {
		if err := s.historyStore.Add(&history.Record{ProfileID: "default", BrokerID: "acme", BrokerName: "Acme Data",
			Email: "privacy@acme.example", Template: localLaw, Status: history.StatusSent, SentAt: time.Now().AddDate(0, -1, 0)}); err != nil {
			t.Fatal(err)
		}
	}
	s.getConfig().Profiles[0].Country = country
	s.getConfig().Profiles[0].Address = address
	req := httptest.NewRequest(http.MethodGet, "/export/complaints.zip", nil)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: langCookie, Value: cookie}) //nolint:gosec // test client cookie
	}
	rec := httptest.NewRecorder()
	s.handleComplaintsZip(rec, req)
	zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
	if err != nil || rec.Code != http.StatusOK {
		t.Fatalf("%d, %v: %s", rec.Code, err, rec.Body.String())
	}
	for _, f := range zr.File {
		if f.Name == "READ-ME-FIRST.txt" {
			rc, _ := f.Open()
			b, _ := io.ReadAll(rc)
			_ = rc.Close()
			return string(b)
		}
	}
	t.Fatal("no READ-ME-FIRST.txt")
	return ""
}

func TestComplaintsZipWarningTranslated(t *testing.T) {
	en := complaintReadMe(t, "RO", "", "", "")
	if !strings.Contains(en, "does not take a complaint without your postal address") {
		t.Fatalf("English changed: %q", en)
	}
	de := complaintReadMe(t, "RO", "", "", "de")
	if strings.Contains(de, "does not take") || !strings.Contains(de, "Autoritatea") || !strings.Contains(de, "Sie") {
		t.Errorf("not German: %q", de)
	}
}

func TestComplaintsZipWarningJoinedTranslated(t *testing.T) {
	tr := complaintReadMe(t, "TR", "", "kvkk", "de")
	if strings.Contains(tr, "takes a complaint") || strings.Contains(tr, "postal address") || !strings.Contains(tr, "Postanschrift") {
		t.Errorf("untranslated part: %q", tr)
	}
	if !strings.Contains(tr, "\n\n") || !strings.Contains(tr, "KVKK") || !strings.Contains(tr, "31") || !strings.Contains(tr, "60") {
		t.Errorf("joined/numbers wrong: %q", tr)
	}
}

func TestComplaintsZipWarningAustraliaTranslated(t *testing.T) {
	au := complaintReadMe(t, "AU", "", "privacyau", "de")
	if strings.Contains(au, "generally requires") || !strings.Contains(au, "OAIC") || !strings.Contains(au, "30 Tage") {
		t.Errorf("Australia warning: %q", au)
	}
}

func TestComplaintsZipWarningJapanTranslated(t *testing.T) {
	ja := complaintReadMe(t, "JP", "", "appi", "fr")
	if strings.Contains(ja, "telephone only") || !strings.Contains(ja, "03-6457-9849") || !strings.Contains(ja, "9:30 à 17:30") {
		t.Errorf("Japan warning: %q", ja)
	}
}
