// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

// With an inbox configured the To do page offers the mailbox tools, each
// posting to its endpoint and pointing at a busy indicator that exists.
func TestPipelineMailboxButtons(t *testing.T) {
	s := smokeServer(t)
	cfg := s.getConfig()
	cfg.Inbox = config.InboxConfig{Enabled: true, Server: "127.0.0.1", Port: 1, Email: "test@example.com", Password: "x"}
	s.config.Store(cfg)

	rec := httptest.NewRecorder()
	s.setupRouter().ServeHTTP(rec, loopbackRequest(http.MethodGet, "/todo", nil))
	body := rec.Body.String()
	for _, want := range []string{
		`hx-post="/api/inbox/scan"`, `hx-post="/api/inbox/reclassify"`, `hx-post="/api/inbox/bounces"`, `hx-post="/api/inbox/unmatched"`,
		`hx-indicator="#scan-inbox-spinner"`, `id="scan-inbox-spinner"`, `hx-indicator="#reclassify-spinner"`, `id="reclassify-spinner"`,
		"Scan Inbox", "Reclassify", "Check bounces", `a &#34;Delistd&#34; folder`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("To do page lacks %q", want)
		}
	}
	if strings.Contains(body, `an &#34;Delistd&#34;`) {
		t.Error("the old 'an \"Delistd\"' wording is back")
	}
}
