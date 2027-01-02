// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
)

func TestFilterBrokersByStatus(t *testing.T) {
	now := time.Date(2026, 9, 12, 12, 0, 0, 0, time.UTC)
	brokers := []broker.Broker{{ID: "never"}, {ID: "failed"}, {ID: "recent"}, {ID: "old"}}
	statuses := map[string]history.BrokerStatus{
		"failed": {Status: history.StatusFailed, LastSent: now.Add(-time.Hour)},
		"recent": {Status: history.StatusSent, LastSent: now.Add(-24 * time.Hour)},
		"old":    {Status: history.StatusSent, LastSent: now.Add(-32 * 24 * time.Hour)},
	}

	cases := []struct {
		status string
		want   []string
	}{
		{"eligible", []string{"never", "failed", "old"}},
		{"never", []string{"never"}},
		{"failed", []string{"failed"}},
		{"all", []string{"never", "failed", "recent", "old"}},
	}
	for _, tc := range cases {
		t.Run(tc.status, func(t *testing.T) {
			got := filterBrokersByStatus(brokers, statuses, tc.status, now, 0)
			if len(got) != len(tc.want) {
				t.Fatalf("got %+v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i].ID != tc.want[i] {
					t.Fatalf("got %+v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestFilterBrokersByStatusPipelineAware(t *testing.T) {
	now := time.Date(2026, 9, 12, 12, 0, 0, 0, time.UTC)
	ago := func(d int) time.Time { return now.Add(-time.Duration(d) * 24 * time.Hour) }
	brokers := []broker.Broker{{ID: "confirmed"}, {ID: "nodata"}, {ID: "waiting"}, {ID: "waiting-old"}, {ID: "bounced"}}
	statuses := map[string]history.BrokerStatus{
		"confirmed":   {Status: history.StatusSent, Pipeline: history.PipelineConfirmed, LastSent: ago(100)},
		"nodata":      {Status: history.StatusSent, Pipeline: history.PipelineNoData, LastSent: ago(200)},
		"waiting":     {Status: history.StatusSent, Pipeline: history.PipelineAwaitingResponse, LastSent: ago(26)},
		"waiting-old": {Status: history.StatusSent, Pipeline: history.PipelineAwaitingResponse, LastSent: ago(32)},
		"bounced":     {Status: history.StatusSent, Pipeline: history.PipelineFailed, LastSent: ago(26)},
	}
	ids := func(bs []broker.Broker) string {
		var out []string
		for _, b := range bs {
			out = append(out, b.ID)
		}
		return strings.Join(out, ",")
	}
	if got := ids(filterBrokersByStatus(brokers, statuses, "eligible", now, 0)); got != "nodata,waiting-old,bounced" {
		t.Errorf("default = %s", got)
	}
	// options.resend_after_days: 90 brings the 100-day confirmed broker back.
	if got := ids(filterBrokersByStatus(brokers, statuses, "eligible", now, 90*24*time.Hour)); got != "confirmed,nodata,waiting-old,bounced" {
		t.Errorf("recheck 90d = %s", got)
	}
	if got := ids(filterBrokersByStatus(brokers, statuses, "all", now, 0)); got != "confirmed,nodata,waiting,waiting-old,bounced" {
		t.Errorf("all = %s", got)
	}
}

// Email-less brokers sort first (never sent) but must not use up budget.
func TestCapSendsIgnoresEmaillessBrokers(t *testing.T) {
	brokers := []broker.Broker{{ID: "n1"}, {ID: "a", Email: "a@x"}, {ID: "n2"}, {ID: "b", Email: "b@x"}, {ID: "c", Email: "c@x"}}
	got := capSends(brokers, 2)
	var ids []string
	for _, b := range got {
		ids = append(ids, b.ID)
	}
	if strings.Join(ids, ",") != "n1,a,n2,b" {
		t.Errorf("capSends = %v, want n1,a,n2,b", ids)
	}
	if n := countWithEmail(brokers); n != 3 {
		t.Errorf("countWithEmail = %d", n)
	}
	if len(capSends(brokers, 5)) != 5 {
		t.Error("budget above the list size trimmed it")
	}
}

// A history database that fails must stop a send, not let it run unchecked
// against the daily cap or the resend cooldown.
func TestSendStepsStopWhenHistoryFails(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	profile := config.NamedProfile{ID: "default"}
	list := []broker.Broker{{ID: "a", Email: "a@example.com"}}

	if _, err := eligibleBrokers(store, profile, list, 0); err == nil {
		t.Error("eligibleBrokers ignored a failing history store")
	}
	cfg := &config.Config{Options: config.Options{DailySendLimit: 10}}
	if _, err := applyDailyCap(store, cfg, profile, list, -1); err == nil {
		t.Error("applyDailyCap ignored a failing history store")
	}
}

func TestDailyCapWithCopiesToSelf(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	cfg := &config.Config{Options: config.Options{DailySendLimit: 4, BCCSelf: true}}
	list := []broker.Broker{{ID: "a", Email: "a@example.com"}, {ID: "b", Email: "b@example.com"}, {ID: "c", Email: "c@example.com"}}
	got, err := applyDailyCap(store, cfg, config.NamedProfile{ID: "default"}, list, -1)
	if err != nil || len(got) != 2 {
		t.Errorf("%d brokers, want 2 (%v)", len(got), err)
	}
}

func TestAutoShare(t *testing.T) {
	separate := config.EmailConfig{SMTP: config.SMTPConfig{Host: "smtp.example.com", Username: "other"}}
	cfg := config.Config{
		Email: config.EmailConfig{SMTP: config.SMTPConfig{Host: "smtp.example.com", Username: "shared"}},
		Profiles: []config.NamedProfile{
			{ID: "alice"},
			{ID: "bob"},
			{ID: "carol", Mail: &config.MailConfig{Email: &separate}},
		},
	}
	for _, tc := range []struct {
		name    string
		profile config.NamedProfile
		limit   int
		want    int
	}{
		{"shared mailbox", cfg.Profiles[0], 50, 25},
		{"limit below profile count", cfg.Profiles[1], 1, 1},
		{"separate mailbox", cfg.Profiles[2], 50, 50},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg.Options.DailySendLimit = tc.limit
			if got := autoShare(&cfg, tc.profile); got != tc.want {
				t.Errorf("autoShare(%s) = %d, want %d", tc.profile.ID, got, tc.want)
			}
		})
	}
}

func TestApplyDailyCapAutoBudget(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	profile := config.NamedProfile{ID: "default"}
	cfg := &config.Config{Options: config.Options{DailySendLimit: 50}}
	brokers := make([]broker.Broker, 30)
	for i := range brokers {
		brokers[i] = broker.Broker{ID: fmt.Sprintf("b%d", i), Email: fmt.Sprintf("b%d@example.com", i)}
	}

	got, err := applyDailyCap(store, cfg, profile, brokers, 25)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 25 {
		t.Fatalf("auto budget returned %d brokers, want 25", len(got))
	}

	for i := 0; i < 40; i++ {
		if err := store.Add(&history.Record{ProfileID: profile.ID, BrokerID: fmt.Sprintf("old%d", i), Status: history.StatusSent, SentAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	got, err = applyDailyCap(store, cfg, profile, brokers, 25)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 10 {
		t.Fatalf("rolling cap returned %d brokers, want 10", len(got))
	}

	got, err = applyDailyCap(store, cfg, profile, brokers, -1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 10 {
		t.Fatalf("manual budget returned %d brokers, want 10", len(got))
	}
}

func TestEligibleBrokersRejectsAnUnknownStatus(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	defer func(s string) { statusFilter = s }(statusFilter)
	statusFilter = "sent"
	if _, err := eligibleBrokers(store, config.NamedProfile{ID: "default"}, []broker.Broker{{ID: "a"}}, 0); err == nil || !strings.Contains(err.Error(), "invalid status") {
		t.Errorf("err = %v", err)
	}
}
