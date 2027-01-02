// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
)

func getPage(t *testing.T, s *Server, target string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := loopbackRequest(http.MethodGet, target, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := serve(s, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: status %d", target, rec.Code)
	}
	return rec
}

// The page only offers brokers for a complaint; it must not rebuild every
// letter ever sent, which was most of its cost.
func TestHistoryPageRendersNoLetters(t *testing.T) {
	s := smokeServer(t)
	for i := range 40 {
		if err := s.historyStore.Add(&history.Record{ProfileID: "default", BrokerID: "spokeo", BrokerName: "Spokeo", Email: "p@s.example",
			Template: "gdpr", Status: history.StatusSent, SentAt: time.Now().AddDate(0, -3, -i)}); err != nil {
			t.Fatal(err)
		}
	}
	s.tmplEngine = nil // rendering a letter would crash
	if body := getPage(t, s, "/brokers/history").Body.String(); !strings.Contains(body, `name="broker" value="spokeo" checked`) {
		t.Error("an overdue broker is not ticked in the complaint form")
	}
}

// The report is a document for an authority: it downloads in English whatever
// the UI language is, the same as `delistd export`.
func TestExportIsNotTranslated(t *testing.T) {
	s := smokeServer(t)
	pinned := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	old := exportNow
	exportNow = func() time.Time { return pinned }
	t.Cleanup(func() { exportNow = old })
	want := getPage(t, s, "/export").Body.String()
	got := getPage(t, s, "/export", &http.Cookie{Name: langCookie, Value: "de"}) //nolint:gosec // test client cookie
	if got.Body.String() != want || !strings.Contains(want, "evidence report") {
		t.Error("the German UI changes the exported report")
	}
}

// A report cut short must reach the browser as a failed download.
func TestExportAbortsWhenWritingFails(t *testing.T) {
	s := smokeServer(t)
	defer func() {
		if r := recover(); r != http.ErrAbortHandler {
			t.Errorf("recovered %v, want ErrAbortHandler", r)
		}
	}()
	s.handleExport(brokenWriter{httptest.NewRecorder()}, loopbackRequest(http.MethodGet, "/export", nil))
	t.Error("the export returned as if it had finished")
}

type brokenWriter struct{ *httptest.ResponseRecorder }

func (brokenWriter) Write([]byte) (int, error) { return 0, fmt.Errorf("connection closed") }
