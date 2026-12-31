// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

func gatedServer(t *testing.T, relay *smtptest.Relay) *Server {
	t.Helper()
	s := sendServer(t, relay)
	cfg := *s.getConfig()
	cfg.Options.NoticesSeen = nil
	cfg.Profiles = []config.NamedProfile{{ID: config.DefaultProfileID, Profile: config.Profile{FirstName: "Test", LastName: "Person", Email: "test@example.com", Country: "Latvia"}}}
	s.config.Store(&cfg)
	return s
}

func TestFirstSendIsGated(t *testing.T) {
	relay := smtptest.Start(t)
	s := gatedServer(t, relay)

	if rec := post(t, s, "/api/send/spokeo", nil); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), `href="/send"`) {
		t.Errorf("row Send: %d %s", rec.Code, rec.Body.String())
	}
	for _, action := range []string{"enable", "run"} {
		rec := post(t, s, "/settings/automation", url.Values{"action": {action}})
		if !strings.Contains(rec.Body.String(), "before turning on automation") {
			t.Errorf("automation %s was not refused", action)
		}
	}
	if s.getConfig().Schedule.Enabled || len(relay.Recipients()) != 0 {
		t.Fatal("a gated profile sent or scheduled")
	}

	if rec := post(t, s, "/send", url.Values{"scope": {"eu"}}); rec.Code != http.StatusConflict || len(relay.Recipients()) != 0 {
		t.Errorf("a send nobody reviewed: %d", rec.Code)
	}
	waitForJob(t, sentJob(t, s, sendReviewed(t, s, url.Values{"scope": {"eu"}, "minimal_details": {"1"}})))
	opts := s.getConfig().Options
	if !slices.Equal(opts.Regions, []string{"eu"}) || !opts.MinimalDetails || !slices.Contains(opts.NoticesSeen, sendGateID(config.DefaultProfileID)) {
		t.Errorf("options = %+v", opts)
	}
	if s.sendGated(s.getConfig(), config.DefaultProfileID) {
		t.Error("still gated after confirming")
	}
}

func TestSendGateSkipsProfilesThatSent(t *testing.T) {
	s := gatedServer(t, smtptest.Start(t))
	if err := s.historyStore.Add(&history.Record{ProfileID: config.DefaultProfileID, BrokerID: "spokeo", Status: history.StatusSent}); err != nil {
		t.Fatal(err)
	}
	if s.sendGated(s.getConfig(), config.DefaultProfileID) {
		t.Error("a profile with send history is gated")
	}

	manual := *gatedServer(t, smtptest.Start(t)).getConfig()
	manual.Options.SendMode = "manual"
	if s.sendGated(&manual, "other") {
		t.Error("manual mode is gated")
	}
}

func TestOutsideRegionsWarning(t *testing.T) {
	cfg := &config.Config{Options: config.Options{Regions: []string{"eu"}}}
	for country, want := range map[string]bool{"US": true, "Switzerland": true, "Latvia": false, "United Kingdom": false, "IS": false, "": false} {
		if got := outsideRegions(cfg, country); got != want {
			t.Errorf("%q: %v, want %v", country, got, want)
		}
	}
	if outsideRegions(&config.Config{}, "US") {
		t.Error("warned with no region settings")
	}
}

// The choice on the review page has to reach the letters of that first
// send, not only config.yaml.
func TestMinimalDetailsReachTheNextLetter(t *testing.T) {
	relay := smtptest.Start(t)
	s := gatedServer(t, relay)
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	cfg := *s.getConfig()
	cfg.Profiles = slices.Clone(cfg.Profiles)
	cfg.Profiles[0].Address, cfg.Profiles[0].Phone = "Secret Street 1", "+371 5550100"
	if err := s.saveConfig(&cfg); err != nil {
		t.Fatal(err)
	}
	s.config.Store(&cfg)
	letter := func() string {
		t.Helper()
		p, b := s.getConfig().GetProfiles()[0], *s.brokers().FindByID("spokeo")
		m, err := s.letterFor(p, b).Render(s.tmplEngine, p.Profile, b)
		if err != nil {
			t.Fatal(err)
		}
		return m.Body
	}
	leaks := func(body string) bool {
		return strings.Contains(body, "Secret Street") || strings.Contains(body, "5550100")
	}
	if !leaks(letter()) {
		t.Fatal("the full letter should carry the address")
	}
	if rec := sendReviewed(t, s, url.Values{"scope": {"all"}, "minimal_details": {"1"}}); rec.Code != http.StatusSeeOther {
		t.Fatalf("confirm: %d %s", rec.Code, rec.Body.String())
	}
	if body := letter(); leaks(body) {
		t.Errorf("minimal details were chosen, but the letter says:\n%s", body)
	}

	// config.yaml edited outside the web UI
	full := *s.getConfig()
	full.Options.MinimalDetails = false
	if err := config.Save(s.configPath, &full); err != nil {
		t.Fatal(err)
	}
	s.refreshConfig()
	if !leaks(letter()) {
		t.Error("an outside edit of minimal_details did not reach the letter")
	}
}
