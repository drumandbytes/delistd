// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/schedule"
)

func TestSettingsAutomationIntervalIsSavedAndUsed(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")

	body := post(t, s, "/settings/automation", url.Values{"action": {"interval"}, "interval_hours": {"4"}}).Body.String()
	if !strings.Contains(body, "every 4 hours") {
		t.Errorf("no confirmation: %s", body)
	}
	if got := s.getConfig().Schedule.IntervalHours; got != 4 {
		t.Fatalf("saved interval = %d, want 4", got)
	}
	if v := s.automationView(); v.Hours != 4 || v.Every != "every 4 hours" {
		t.Errorf("view = %d %q", v.Hours, v.Every)
	}

	// the in-app scheduler runs when the last cycle is older than the new interval
	cfg := *s.getConfig()
	cfg.Schedule.Enabled = true
	s.config.Store(&cfg)
	if err := schedule.SaveState(s.dataDir, schedule.State{LastRun: time.Now().Add(-5 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if !s.cycleDue() {
		t.Error("a cycle 5h ago was not due on a 4-hour interval")
	}
	if err := schedule.SaveState(s.dataDir, schedule.State{LastRun: time.Now().Add(-3 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if s.cycleDue() {
		t.Error("a cycle 3h ago was due on a 4-hour interval")
	}
}

func TestSettingsAutomationIntervalRefusesOtherValues(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	for _, v := range []string{"5", "0", "-6", "abc", "48", ""} {
		body := post(t, s, "/settings/automation", url.Values{"action": {"interval"}, "interval_hours": {v}}).Body.String()
		if !strings.Contains(body, "Pick one of the listed intervals") {
			t.Errorf("%q: %s", v, body)
		}
		if got := s.getConfig().Schedule.IntervalHours; got != 0 {
			t.Errorf("%q changed the interval to %d", v, got)
		}
	}
}
