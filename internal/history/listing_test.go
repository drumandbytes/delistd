// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestListingChecksLogAndLatest(t *testing.T) {
	s := newTestStore(t)
	for _, r := range []string{CheckListed, CheckNotFound} {
		if err := s.AddListingCheck("", "acme", r, "n-"+r); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.AddListingCheck("", "other", CheckUnsure, ""); err != nil {
		t.Fatal(err)
	}
	log, err := s.ListingChecks("", "acme")
	if err != nil || len(log) != 2 || log[0].Result != CheckListed || log[1].Result != CheckNotFound || log[1].Note != "n-not_found" {
		t.Fatalf("log = %+v, %v", log, err)
	}
	if log[0].CheckedAt.IsZero() || time.Since(log[0].CheckedAt) > time.Minute {
		t.Errorf("checked_at = %v", log[0].CheckedAt)
	}
	latest, err := s.LatestListingChecks("")
	if err != nil || latest["acme"].Result != CheckNotFound || latest["other"].Result != CheckUnsure {
		t.Fatalf("latest = %+v, %v", latest, err)
	}
}

func TestListingChecksValidation(t *testing.T) {
	s := newTestStore(t)
	if err := s.AddListingCheck("", "acme", "gone", ""); err == nil {
		t.Error("unknown result accepted")
	}
	if err := s.AddListingCheck("", "acme", CheckListed, strings.Repeat("é", MaxCheckNote+1)); err == nil {
		t.Error("over-long note accepted")
	}
	if err := s.AddListingCheck("", "acme", CheckListed, strings.Repeat("é", MaxCheckNote)); err != nil {
		t.Errorf("note of exactly %d characters: %v", MaxCheckNote, err)
	}
}

func TestListingCheckNoteSanitized(t *testing.T) {
	s := newTestStore(t)
	if err := s.AddListingCheck("", "acme", CheckListed, " a\nb\x1b[31mc\t "); err != nil {
		t.Fatal(err)
	}
	if err := s.AddListingCheck("", "acme", CheckListed, strings.Repeat("x", MaxCheckNote)+"\n"); err != nil {
		t.Errorf("control characters must not count toward the limit: %v", err)
	}
	if err := s.AddListingCheck("", "acme", CheckListed, strings.Repeat("x", MaxCheckNote+1)); !errors.Is(err, ErrNoteTooLong) {
		t.Errorf("over-long note: got %v, want ErrNoteTooLong", err)
	}
	all, err := s.ListingChecks("", "acme")
	if err != nil || len(all) != 2 || all[0].Note != "ab[31mc" {
		t.Fatalf("stored = %+v, %v", all, err)
	}
	if b, _ := json.Marshal(all[0]); strings.ContainsAny(string(b), "\x1b") || strings.Contains(string(b), `\u001b`) {
		t.Errorf("export JSON carries a control character: %s", b)
	}
}

func TestListingChecksProfileIsolationAndDelete(t *testing.T) {
	s := newTestStore(t)
	_ = s.AddListingCheck("a", "acme", CheckListed, "")
	_ = s.AddListingCheck("b", "acme", CheckNotFound, "")
	if got, _ := s.ListingChecks("a", ""); len(got) != 1 || got[0].Result != CheckListed {
		t.Errorf("profile a sees %+v", got)
	}
	if n, err := s.DeleteListingChecks("a"); err != nil || n != 1 {
		t.Fatalf("delete = %d, %v", n, err)
	}
	if got, _ := s.ListingChecks("a", ""); len(got) != 0 {
		t.Errorf("profile a still has %+v", got)
	}
	if got, _ := s.ListingChecks("b", ""); len(got) != 1 {
		t.Errorf("profile b lost its check: %+v", got)
	}
}

func TestBrokerStatusCarriesLatestCheck(t *testing.T) {
	s := newTestStore(t)
	addRecordForProfile(t, s, "a", "acme", StatusSent, time.Now().Add(-40*24*time.Hour))
	_ = s.AddListingCheck("a", "acme", CheckListed, "")
	_ = s.AddListingCheck("b", "acme", CheckNotFound, "")
	all, err := s.GetAllBrokerStatuses("a")
	if err != nil || all["acme"].LastCheck != CheckListed || all["acme"].LastCheckAt.IsZero() {
		t.Fatalf("all = %+v, %v", all["acme"], err)
	}
	one, err := s.GetBrokerStatus("a", "acme")
	if err != nil || one.LastCheck != CheckListed {
		t.Fatalf("one = %+v, %v", one, err)
	}
	none, _ := s.GetBrokerStatus("a", "unchecked")
	if none.LastCheck != "" {
		t.Errorf("unchecked broker has %q", none.LastCheck)
	}
}

// A listed mark makes a confirmed broker eligible after 31 days instead of 180,
// but only while the mark is newer than the last send; other results change nothing.
func TestListedShortensResendWait(t *testing.T) {
	now := time.Now()
	day := 24 * time.Hour
	st := func(p PipelineStatus, age time.Duration, check string, checkAge time.Duration) *BrokerStatus {
		return &BrokerStatus{Status: StatusSent, Pipeline: p, LastSent: now.Add(-age), LastCheck: check, LastCheckAt: now.Add(-checkAge)}
	}
	cases := []struct {
		name string
		st   *BrokerStatus
		want bool
	}{
		{"confirmed 40d, no check", st(PipelineConfirmed, 40*day, "", 0), false},
		{"confirmed 40d, listed", st(PipelineConfirmed, 40*day, CheckListed, day), true},
		{"no_data 40d, listed", st(PipelineNoData, 40*day, CheckListed, day), true},
		{"confirmed 20d, listed", st(PipelineConfirmed, 20*day, CheckListed, day), false},
		{"confirmed 40d, listed before the last send", st(PipelineConfirmed, 40*day, CheckListed, 50*day), false},
		{"confirmed 40d, not_found", st(PipelineConfirmed, 40*day, CheckNotFound, day), false},
		{"confirmed 40d, unsure", st(PipelineConfirmed, 40*day, CheckUnsure, day), false},
		{"followed up 40d, listed", func() *BrokerStatus {
			b := st(PipelineAwaitingResponse, 40*day, CheckListed, day)
			b.FollowedUp = true
			return b
		}(), true},
		{"failed 20d, listed keeps the bounce wait", st(PipelineFailed, 20*day, CheckListed, day), false},
	}
	for _, c := range cases {
		if got := MatchesFilter("eligible", c.st, now, 0); got != c.want {
			t.Errorf("%s: eligible = %v, want %v", c.name, got, c.want)
		}
	}
	// pipeline status itself is untouched by a mark
	b := st(PipelineConfirmed, 40*day, CheckListed, day)
	if b.Pipeline != PipelineConfirmed {
		t.Error("pipeline changed")
	}
}
