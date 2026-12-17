// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"testing"
	"time"
)

func TestFollowUpOriginal(t *testing.T) {
	now := time.Now()
	day := 24 * time.Hour
	cases := []struct {
		name  string
		setup func(t *testing.T, s *Store)
		want  bool
	}{
		{"never contacted", func(t *testing.T, s *Store) {}, false},
		{"sent, no reply", func(t *testing.T, s *Store) { addRecord(t, s, "acme", StatusSent, now.Add(-40*day)) }, true},
		{"send failed", func(t *testing.T, s *Store) { addRecord(t, s, "acme", StatusFailed, now.Add(-40*day)) }, false},
		{"already a follow-up", func(t *testing.T, s *Store) {
			addRecord(t, s, "acme", StatusSent, now.Add(-70*day))
			if err := s.Add(&Record{BrokerID: "acme", BrokerName: "acme", Template: "gdpr-followup.de", Status: StatusSent, SentAt: now.Add(-38 * day)}); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"resent after a follow-up counts as a new original", func(t *testing.T, s *Store) {
			if err := s.Add(&Record{BrokerID: "acme", BrokerName: "acme", Template: "gdpr-followup", Status: StatusSent, SentAt: now.Add(-200 * day)}); err != nil {
				t.Fatal(err)
			}
			addRecord(t, s, "acme", StatusSent, now.Add(-40*day))
		}, true},
		{"confirmed", func(t *testing.T, s *Store) {
			addRecord(t, s, "acme", StatusSent, now.Add(-40*day))
			if err := s.UpdatePipelineStatus("", "acme", PipelineConfirmed); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"awaiting response stage", func(t *testing.T, s *Store) {
			addRecord(t, s, "acme", StatusSent, now.Add(-40*day))
			if err := s.UpdatePipelineStatus("", "acme", PipelineAwaitingResponse); err != nil {
				t.Fatal(err)
			}
		}, true},
		{"any reply, even an unclassified one", func(t *testing.T, s *Store) {
			addRecord(t, s, "acme", StatusSent, now.Add(-40*day))
			if err := s.AddBrokerResponse(&BrokerResponse{BrokerID: "acme", BrokerName: "acme", ResponseType: "unknown", ReceivedAt: now.Add(-35 * day)}); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"a reply from before the latest send does not count", func(t *testing.T, s *Store) {
			if err := s.AddBrokerResponse(&BrokerResponse{BrokerID: "acme", BrokerName: "acme", ResponseType: "rejected", ReceivedAt: now.Add(-100 * day)}); err != nil {
				t.Fatal(err)
			}
			addRecord(t, s, "acme", StatusSent, now.Add(-40*day))
		}, true},
	}
	for _, c := range cases {
		s := newTestStore(t)
		c.setup(t, s)
		got, err := s.FollowUpOriginal("", "acme")
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if (got != nil) != c.want {
			t.Errorf("%s: FollowUpOriginal = %v, want a result: %v", c.name, got, c.want)
		}
	}
}

func TestFollowedUpWait(t *testing.T) {
	now := time.Now()
	day := 24 * time.Hour
	s := newTestStore(t)
	addRecord(t, s, "acme", StatusSent, now.Add(-70*day))
	if err := s.Add(&Record{BrokerID: "acme", BrokerName: "acme", Template: "gdpr-followup", Status: StatusSent, SentAt: now.Add(-40 * day)}); err != nil {
		t.Fatal(err)
	}
	st, err := s.GetBrokerStatus("", "acme")
	if err != nil {
		t.Fatal(err)
	}
	if !st.FollowedUp {
		t.Fatal("FollowedUp not set after a follow-up")
	}
	all, _ := s.GetAllBrokerStatuses("")
	if !all["acme"].FollowedUp {
		t.Error("GetAllBrokerStatuses lost FollowedUp")
	}
	// silent 40 days after the follow-up: still waiting, unlike a plain request
	if MatchesFilter("eligible", &st, now, 0) {
		t.Error("a broker silent after a follow-up must wait the re-check interval, not 31 days")
	}
	if !MatchesFilter("eligible", &st, now.Add(150*day), 0) {
		t.Error("eligible again after 180 days")
	}
	if !MatchesFilter("eligible", &st, now.Add(40*day), 30*day) {
		t.Error("resend_after_days shortens the wait")
	}
	// a bounce after the follow-up is retried on the short cooldown
	st.Pipeline = PipelineFailed
	if !MatchesFilter("eligible", &st, now, 0) {
		t.Error("a bounced follow-up should be retried")
	}
}

func TestIsFollowUp(t *testing.T) {
	for name, want := range map[string]bool{"gdpr": false, "gdpr.de": false, "gdpr-followup": true, "gdpr-followup.fr": true, "ukgdpr-followup": true, "custom": false} {
		if IsFollowUp(name) != want {
			t.Errorf("IsFollowUp(%q) = %v", name, !want)
		}
	}
}
