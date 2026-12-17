// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"testing"
	"time"
)

func TestMatchesFilter(t *testing.T) {
	now := time.Now()
	sentRecent := &BrokerStatus{Status: StatusSent, LastSent: now.Add(-time.Hour)}
	sentOld := &BrokerStatus{Status: StatusSent, LastSent: now.Add(-AwaitingWait - time.Hour)}
	failed := &BrokerStatus{Status: StatusFailed, LastSent: now}
	cases := []struct {
		filter string
		st     *BrokerStatus
		want   bool
	}{
		{"all", nil, true}, {"all", sentRecent, true}, {"bogus", failed, true},
		{"never", nil, true}, {"never", sentRecent, false}, {"pending", nil, true}, {"pending", failed, false},
		{"sent", sentRecent, true}, {"sent", failed, false}, {"sent", nil, false},
		{"failed", failed, true}, {"failed", sentRecent, false}, {"failed", nil, false},
		{"eligible", nil, true}, {"eligible", failed, true}, {"eligible", sentOld, true}, {"eligible", sentRecent, false},
	}
	for _, c := range cases {
		if got := MatchesFilter(c.filter, c.st, now, 0); got != c.want {
			t.Errorf("MatchesFilter(%q, %v) = %v, want %v", c.filter, c.st, got, c.want)
		}
	}
}

func TestEligiblePipelineAware(t *testing.T) {
	now := time.Now()
	day := 24 * time.Hour
	sent := func(p PipelineStatus, age time.Duration) *BrokerStatus {
		return &BrokerStatus{Status: StatusSent, Pipeline: p, LastSent: now.Add(-age)}
	}
	cases := []struct {
		name    string
		st      *BrokerStatus
		recheck time.Duration
		want    bool
	}{
		{"awaiting day 25", sent(PipelineAwaitingResponse, 25*day), 0, false},
		{"awaiting day 32", sent(PipelineAwaitingResponse, 32*day), 0, true},
		{"legacy empty pipeline day 26", sent("", 26*day), 0, false},
		{"email_sent day 32", sent(PipelineEmailSent, 32*day), 0, true},
		{"rejected waits like awaiting, day 26", sent(PipelineRejected, 26*day), 0, false},
		{"rejected day 32", sent(PipelineRejected, 32*day), 0, true},
		{"confirmed day 60", sent(PipelineConfirmed, 60*day), 0, false},
		{"confirmed day 179", sent(PipelineConfirmed, 179*day), 0, false},
		{"confirmed day 181", sent(PipelineConfirmed, 181*day), 0, true},
		{"no_data day 100", sent(PipelineNoData, 100*day), 0, false},
		{"no_data day 181", sent(PipelineNoData, 181*day), 0, true},
		{"confirmed custom 30d, day 31", sent(PipelineConfirmed, 31*day), 30 * day, true},
		{"confirmed custom 30d, day 29", sent(PipelineConfirmed, 29*day), 30 * day, false},
		{"custom recheck leaves awaiting alone", sent(PipelineAwaitingResponse, 29*day), 7 * day, false},
		{"bounce stays on the short wait, day 26", sent(PipelineFailed, 26*day), 0, true},
		{"bounce day 20", sent(PipelineFailed, 20*day), 0, false},
		{"send failure always eligible", &BrokerStatus{Status: StatusFailed, LastSent: now}, 0, true},
	}
	for _, c := range cases {
		if got := MatchesFilter("eligible", c.st, now, c.recheck); got != c.want {
			t.Errorf("%s: eligible = %v, want %v", c.name, got, c.want)
		}
	}
	// --status all (what --resend selects) bypasses every wait.
	if !MatchesFilter("all", sent(PipelineConfirmed, day), now, 0) {
		t.Error("all must keep a confirmed broker")
	}
}

func TestIsSendFilter(t *testing.T) {
	for _, ok := range []string{"eligible", "never", "failed", "all"} {
		if !IsSendFilter(ok) {
			t.Errorf("%q rejected", ok)
		}
	}
	for _, bad := range []string{"", "sent", "pending", "ALL"} {
		if IsSendFilter(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
}
