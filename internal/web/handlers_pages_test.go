// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"github.com/drumandbytes/delistd/internal/history"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

// "Scan Inbox" must show for a profile with only its own mail.inbox override.
func TestPipelineShowsScanButtonForProfileMailOverride(t *testing.T) {
	s := newTestServer(t, &config.Config{
		Profiles: []config.NamedProfile{{
			ID:      "spouse",
			Profile: config.Profile{FirstName: "Spouse", LastName: "User", Email: "spouse@example.com"},
			Mail: &config.MailConfig{
				Inbox: &config.InboxConfig{Enabled: true, Provider: "gmail", Email: "spouse@gmail.com", Password: "app-password"},
			},
		}},
		// No shared inbox: block at all - the button must come from the
		// profile's own override, not a shared default.
	})

	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	s.historyStore = store
	req := httptest.NewRequest(http.MethodGet, "/pipeline", nil)
	req.AddCookie(&http.Cookie{Name: activeProfileCookie, Value: "spouse"}) //nolint:gosec // test client cookie
	w := httptest.NewRecorder()
	s.handlePipeline(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `id="scan-inbox-btn"`) {
		t.Error("expected the Scan Inbox button to render for a profile with its own configured mail.inbox override")
	}
}

func TestSettingsShowsOwnAccountBadgeForProfileMailOverride(t *testing.T) {
	s := newTestServer(t, &config.Config{
		Profiles: []config.NamedProfile{
			{ID: "default", Profile: config.Profile{FirstName: "Test", LastName: "User", Email: "test@example.com"}},
			{
				ID:      "spouse",
				Profile: config.Profile{FirstName: "Spouse", LastName: "User", Email: "spouse@example.com"},
				Mail: &config.MailConfig{
					Email: &config.EmailConfig{From: "spouse@gmail.com"},
				},
			},
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/settings", nil)
	w := httptest.NewRecorder()
	s.handleSettings(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if strings.Count(body, "Own account") != 1 {
		t.Errorf("expected exactly one 'Own account' badge (only spouse has a mail override), got: %s", body)
	}
	// the number inputs' bounds reach the page as attributes, not ZgotmplZ
	if !strings.Contains(body, `min="0"`) || !strings.Contains(body, `min="1"`) || strings.Contains(body, "ZgotmplZ") {
		t.Error("option fields lost their min attributes")
	}
}

func TestSettingsPointsCaliforniaToDROP(t *testing.T) {
	s := newTestServer(t, &config.Config{Profiles: []config.NamedProfile{{ID: "default", Profile: config.Profile{FirstName: "Test", LastName: "User", Email: "test@example.com"}}}})
	w := httptest.NewRecorder()
	s.handleSettings(w, httptest.NewRequest(http.MethodGet, "/settings", nil))
	body := w.Body.String()
	for _, want := range []string{"In California, use DROP first (privacy.ca.gov/drop)", "Delistd covers what DROP does not"} {
		if !strings.Contains(body, want) {
			t.Errorf("settings page lacks %q", want)
		}
	}
}
