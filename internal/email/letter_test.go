// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package email

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
)

func TestChooseLetter(t *testing.T) {
	now := time.Date(2026, 6, 20, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	b := broker.Broker{ID: "acme", Name: "Acme", Language: "de"}
	send := func(t *testing.T, s *history.Store, tmpl string, age time.Duration) {
		t.Helper()
		if err := s.Add(&history.Record{ProfileID: "p", BrokerID: "acme", BrokerName: "Acme", Template: tmpl, Status: history.StatusSent, SentAt: now.Add(-age)}); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name     string
		tmpl     string
		followUp bool
		setup    func(t *testing.T, s *history.Store)
		want     string
		orig     time.Duration // age of the request a follow-up refers to
	}{
		{"never contacted", "gdpr", true, func(t *testing.T, s *history.Store) {}, "gdpr", 0},
		{"before the deadline (day 20)", "gdpr", true, func(t *testing.T, s *history.Store) { send(t, s, "gdpr.de", 20*day) }, "gdpr", 0},
		{"on the deadline day", "gdpr", true, func(t *testing.T, s *history.Store) {
			send(t, s, "gdpr", now.Sub(time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)))
		}, "gdpr", 0},
		{"after the deadline (day 40)", "gdpr", true, func(t *testing.T, s *history.Store) { send(t, s, "gdpr.de", 40*day) }, "gdpr-followup", 40 * day},
		{"option off", "gdpr", false, func(t *testing.T, s *history.Store) { send(t, s, "gdpr", 40*day) }, "gdpr", 0},
		{"replied", "gdpr", true, func(t *testing.T, s *history.Store) {
			send(t, s, "gdpr", 40*day)
			if err := s.AddBrokerResponse(&history.BrokerResponse{ProfileID: "p", BrokerID: "acme", BrokerName: "Acme", ResponseType: "other", ReceivedAt: now.Add(-30 * day)}); err != nil {
				t.Fatal(err)
			}
		}, "gdpr", 0},
		{"already followed up", "gdpr", true, func(t *testing.T, s *history.Store) {
			send(t, s, "gdpr", 80*day)
			send(t, s, "gdpr-followup.de", 40*day)
		}, "gdpr", 0},
		{"confirmed", "gdpr", true, func(t *testing.T, s *history.Store) {
			send(t, s, "gdpr", 40*day)
			if err := s.UpdatePipelineStatus("p", "acme", history.PipelineConfirmed); err != nil {
				t.Fatal(err)
			}
		}, "gdpr", 0},
		{"ccpa has no follow-up", "ccpa", true, func(t *testing.T, s *history.Store) { send(t, s, "ccpa", 60*day) }, "ccpa", 0},
		{"generic has none", "generic", true, func(t *testing.T, s *history.Store) { send(t, s, "generic", 60*day) }, "generic", 0},
		{"UK letter gets the UK follow-up", "ukgdpr", true, func(t *testing.T, s *history.Store) { send(t, s, "ukgdpr", 33*day) }, "ukgdpr-followup", 33 * day},
		{"Australian letter before day 30", "privacyau", true, func(t *testing.T, s *history.Store) { send(t, s, "privacyau", 29*day) }, "privacyau", 0},
		{"Australian letter gets the Australian follow-up", "privacyau", true, func(t *testing.T, s *history.Store) { send(t, s, "privacyau", 31*day) }, "privacyau-followup", 31 * day},
		{"kvkk follow-up at day 52", "kvkk", true, func(t *testing.T, s *history.Store) { send(t, s, "kvkk", 52*day) }, "kvkk-followup", 52 * day},
		{"kvkk follow-up at day 53", "kvkk", true, func(t *testing.T, s *history.Store) { send(t, s, "kvkk", 53*day) }, "kvkk-followup", 53 * day},
		{"kvkk past day 53 sends a new request", "kvkk", true, func(t *testing.T, s *history.Store) { send(t, s, "kvkk", 54*day) }, "kvkk", 0},
		{"kvkk past day 60 sends a new request", "kvkk", true, func(t *testing.T, s *history.Store) { send(t, s, "kvkk", 61*day) }, "kvkk", 0},
		{"follow-up keys off the original, not the current setting", "ccpa", true, func(t *testing.T, s *history.Store) { send(t, s, "gdpr", 40*day) }, "gdpr-followup", 40 * day},
	}
	for _, c := range cases {
		s, err := history.NewStore(filepath.Join(t.TempDir(), "h.db"))
		if err != nil {
			t.Fatal(err)
		}
		c.setup(t, s)
		got := ChooseLetter(s, c.followUp, c.tmpl, "p", b, now)
		_ = s.Close()
		if got.Template != c.want {
			t.Errorf("%s: template %q, want %q", c.name, got.Template, c.want)
		}
		if c.orig == 0 && !got.Original.IsZero() {
			t.Errorf("%s: Original set on a plain letter", c.name)
		}
		if c.orig != 0 && !got.Original.Equal(now.Add(-c.orig)) {
			t.Errorf("%s: Original %v, want %v", c.name, got.Original, now.Add(-c.orig))
		}
	}
	if got := ChooseLetter(nil, true, "gdpr", "p", b, now); got.Template != "gdpr" {
		t.Errorf("nil store: %q", got.Template)
	}
}

// Batch.Letter must hand ChooseLetter the batch's own settings: the follow-up
// switch, store and profile, so the preview and the send pick the same letter.
func TestBatchLetterUsesItsFollowUpSettings(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	sent := time.Now().Add(-45 * 24 * time.Hour)
	if err := store.Add(&history.Record{ProfileID: "p", BrokerID: "acme", BrokerName: "Acme", Template: "gdpr", Status: history.StatusSent, SentAt: sent}); err != nil {
		t.Fatal(err)
	}
	b := broker.Broker{ID: "acme", Name: "Acme"}
	for _, tc := range []struct {
		name     string
		followUp bool
		profile  string
		want     string
	}{
		{"follow-up on", true, "p", "gdpr-followup"},
		{"follow-up off", false, "p", "gdpr"},
		{"another profile never wrote to the broker", true, "q", "gdpr"},
	} {
		batch := &Batch{Store: store, FollowUp: tc.followUp, Template: "gdpr", Profile: config.NamedProfile{ID: tc.profile}}
		if got := batch.Letter(b).Template; got != tc.want {
			t.Errorf("%s: letter %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestChooseLetterAIProvider(t *testing.T) {
	now := time.Date(2026, 6, 20, 12, 0, 0, 0, time.UTC)
	ai := broker.Broker{ID: "anthropic", Name: "Anthropic", Category: "ai-provider", Language: "de"}
	for _, tmpl := range []string{"gdpr", "ukgdpr", "kvkk", "ccpa", "generic"} {
		if got := ChooseLetter(nil, true, tmpl, "p", ai, now).Template; got != "ai-provider" {
			t.Errorf("configured %q: letter %q, want ai-provider", tmpl, got)
		}
	}
	if got := ChooseLetter(nil, true, "custom", "p", ai, now).Template; got != "custom" {
		t.Errorf("a custom template must win, got %q", got)
	}
	ai.Category = "marketing"
	if got := ChooseLetter(nil, true, "gdpr", "p", ai, now).Template; got != "gdpr" {
		t.Errorf("non-AI broker: %q", got)
	}
}
