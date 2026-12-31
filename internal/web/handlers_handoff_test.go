// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/browser"
)

func TestHandoffShowsOnlyWaitingPages(t *testing.T) {
	s, _ := snapshotServer(t)
	s.dataDir = t.TempDir()
	router := s.setupRouter()
	const waiting, other = "0123456789ABCDEF0123456789ABCDEF", "FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF"
	do := func(method, path, site string) *httptest.ResponseRecorder {
		r := loopbackRequest(method, path, strings.NewReader(`{"type":"key","key":"a"}`))
		if site != "script" {
			r.Header.Set("X-Handoff", "1")
			r.Header.Set("Sec-Fetch-Site", site)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, r)
		return rec
	}
	if body := do(http.MethodGet, "/handoff", "").Body.String(); !strings.Contains(body, "No form is waiting for you.") {
		t.Error("the empty page doesn't say so")
	}

	dir := browser.HandoffDir(s.dataDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	note := `{"host":"acme.example","since":"` + time.Now().Format(time.RFC3339) + `"}`
	if err := os.WriteFile(filepath.Join(dir, waiting+".json"), []byte(note), 0o600); err != nil {
		t.Fatal(err)
	}
	if body := do(http.MethodGet, "/handoff", "").Body.String(); !strings.Contains(body, `data-id="`+waiting+`"`) || !strings.Contains(body, "acme.example") {
		t.Error("the waiting page isn't shown")
	}

	t.Setenv("DELISTD_CHROME_URL", "http://127.0.0.1:1") // nothing listens
	for _, c := range []struct {
		method, path, site string
		want               int
	}{
		{http.MethodGet, "/handoff/" + waiting + "/frame", "script", http.StatusForbidden},
		{http.MethodPost, "/handoff/" + waiting + "/input", "script", http.StatusForbidden},
		{http.MethodPost, "/handoff/" + waiting + "/file", "cross-site", http.StatusForbidden},
		{http.MethodPost, "/handoff/" + other + "/file", "same-origin", http.StatusGone},
		{http.MethodGet, "/handoff/" + waiting + "/frame", "", http.StatusBadGateway}, /* plain HTTP on a LAN */
		{http.MethodPost, "/handoff/" + waiting + "/input", "cross-site", http.StatusForbidden},
		{http.MethodGet, "/handoff/" + other + "/frame", "same-origin", http.StatusGone}, // a tab Delistd isn't waiting on
		{http.MethodPost, "/handoff/" + other + "/input", "same-origin", http.StatusGone},
		{http.MethodGet, "/handoff/" + waiting + "/frame", "same-origin", http.StatusBadGateway},
	} {
		if got := do(c.method, c.path, c.site).Code; got != c.want {
			t.Errorf("%s %s (%q) = %d, want %d", c.method, c.path, c.site, got, c.want)
		}
	}
}

// A timer or a failed attach that belongs to an old entry must leave the new one.
func TestHandoffViewsDropOnlyTheirOwnEntry(t *testing.T) {
	newEntry := func() *handoffView { return &handoffView{idle: time.NewTimer(time.Hour)} }
	old, current := newEntry(), newEntry()
	v := handoffViews{open: map[string]*handoffView{"A": current}}
	v.dropEntry("A", old)
	if v.open["A"] != current {
		t.Error("the old entry took the new one with it")
	}
	v.closeAll()
	if len(v.open) != 0 {
		t.Errorf("%d entries left after closeAll", len(v.open))
	}
	if current.idle.Stop() {
		t.Error("the idle timer still runs after closeAll")
	}
}

func TestRememberAddress(t *testing.T) {
	s, _ := snapshotServer(t)
	s.dataDir = t.TempDir()
	router := s.setupRouter()
	visit := func(accept, proto string) string {
		r := loopbackRequest(http.MethodGet, "/handoff", nil)
		r.Host = "localhost:18080"
		r.Header.Set("Accept", accept)
		r.Header.Set("X-Forwarded-Proto", proto)
		router.ServeHTTP(httptest.NewRecorder(), r)
		return browser.WebAddress(s.dataDir)
	}
	const fallback = "http://localhost:8080"
	if got := visit("text/html", ""); got != fallback {
		t.Errorf("without a remote Chrome: %q, want nothing saved", got)
	}
	t.Setenv("DELISTD_CHROME_URL", "http://127.0.0.1:1")
	for _, c := range []struct{ accept, proto, want string }{
		{"*/*", "", fallback}, // a health check
		{"text/html,*/*", "", "http://localhost:18080"},
		{"text/html,*/*", "https", "https://localhost:18080"},
	} {
		if got := visit(c.accept, c.proto); got != c.want {
			t.Errorf("Accept %q, proto %q: %q, want %q", c.accept, c.proto, got, c.want)
		}
	}
}
