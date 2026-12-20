// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestResendRecheck(t *testing.T) {
	for _, tc := range []struct {
		days int
		want time.Duration
	}{{0, 0}, {1, 24 * time.Hour}, {31, 31 * 24 * time.Hour}} {
		if got := (Options{ResendAfterDays: tc.days}).ResendRecheck(); got != tc.want {
			t.Errorf("%d days: got %v, want %v", tc.days, got, tc.want)
		}
	}
}

func TestScheduleHoursFallsBackToDefault(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{0, DefaultIntervalHours}, {5, DefaultIntervalHours}, {-1, DefaultIntervalHours}, {25, DefaultIntervalHours},
		{1, 1}, {4, 4}, {12, 12}, {24, 24},
	} {
		if got := (Schedule{IntervalHours: tc.in}).Hours(); got != tc.want {
			t.Errorf("interval %d: got %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestIntervalChoicesDivideADay(t *testing.T) {
	for _, h := range IntervalChoices {
		if 24%h != 0 {
			t.Errorf("%d does not fit evenly into a day", h)
		}
	}
}

func TestLookupLaw(t *testing.T) {
	for _, l := range LocalLaws {
		got, ok := LookupLaw(l.ID)
		if !ok || got.ID != l.ID || got.Country != l.Country {
			t.Errorf("LookupLaw(%q) = %+v, %v", l.ID, got, ok)
		}
	}
	if l, ok := LookupLaw("nope"); ok || l.ID != "" {
		t.Errorf("unknown id found: %+v", l)
	}
	if _, ok := LookupLaw(""); ok {
		t.Error("empty id must not match")
	}
}

func TestLookupKeyAndExemptKeys(t *testing.T) {
	k, ok := LookupKey("schedule.interval_hours")
	if !ok || k.Name != "schedule.interval_hours" {
		t.Fatalf("known key not found: %+v %v", k, ok)
	}
	if _, ok := LookupKey("no.such.key"); ok {
		t.Error("unknown key found")
	}
	ex := ExemptKeys()
	if !slices.Contains(ex, "profiles") {
		t.Errorf("profiles missing from exempt keys: %v", ex)
	}
	ex[0] = "mutated"
	if ExemptKeys()[0] == "mutated" {
		t.Error("ExemptKeys must return a copy")
	}
	for _, name := range ex {
		if _, ok := LookupKey(name); ok {
			t.Errorf("%q is both exempt and registered", name)
		}
	}
}

func TestIntervalAndCategoryKeysRejectBadValues(t *testing.T) {
	cfg := &Config{}
	interval, _ := LookupKey("schedule.interval_hours")
	for _, tc := range []struct {
		in      string
		wantErr bool
	}{{"6", false}, {" 12 ", false}, {"0", false}, {"5", true}, {"abc", true}, {"-3", true}, {"", true}} {
		prev := cfg.Schedule.IntervalHours
		err := interval.Set(cfg, tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("Set(%q) err = %v", tc.in, err)
		}
		if tc.wantErr && cfg.Schedule.IntervalHours != prev {
			t.Errorf("rejected Set(%q) still changed the interval to %d", tc.in, cfg.Schedule.IntervalHours)
		}
	}
	if cfg.Schedule.IntervalHours != 0 {
		t.Errorf("last valid value was 0, got %d", cfg.Schedule.IntervalHours)
	}
	cats, _ := LookupKey("social.categories")
	if err := cats.Set(cfg, "not-a-category"); err == nil {
		t.Error("an unknown social category must be rejected")
	}
}

func TestUpdateKeepsFileWhenCallbackFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := Save(path, &Config{Profiles: []NamedProfile{{ID: "default"}}}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	err = Update(path, func(c *Config) error {
		c.Profiles = append(c.GetProfiles(), NamedProfile{ID: "extra"})
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Error("a failed update must not rewrite the config")
	}
}

func TestUpdateReportsMissingAndCorruptConfig(t *testing.T) {
	dir := t.TempDir()
	called := false
	fn := func(*Config) error { called = true; return nil }
	if err := Update(filepath.Join(dir, "missing.yaml"), fn); err == nil {
		t.Error("a missing config must be an error")
	}
	bad := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(bad, []byte("profiles: [unclosed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Update(bad, fn); err == nil {
		t.Error("a corrupt config must be an error")
	}
	if called {
		t.Error("the callback must not run when the config can't be read")
	}
}

func TestLockCreatesMissingDirectoryAndReleases(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "deeper", "config.yaml")
	release, err := Lock(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Dir(path)); err != nil {
		t.Errorf("config directory not created: %v", err)
	}
	release()
	release2, err := Lock(path)
	if err != nil {
		t.Fatalf("lock not released: %v", err)
	}
	release2()
}
