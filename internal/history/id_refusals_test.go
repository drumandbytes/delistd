// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"errors"
	"testing"
	"time"
)

func TestIDRefusalClaimsOncePerRequest(t *testing.T) {
	s := newTestStore(t)
	r := IDRefusal{ProfileID: "jane", BrokerID: "acme", RequestID: 7, SentTo: "dpo@acme.example"}
	sent := func(r IDRefusal) bool {
		t.Helper()
		ok, err := s.IDRefusalSent(r)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if sent(r) {
		t.Fatal("sent before any claim")
	}
	if err := s.ClaimIDRefusal(r); err != nil {
		t.Fatal(err)
	}
	if err := s.ClaimIDRefusal(r); !errors.Is(err, ErrIDRefusalSent) {
		t.Errorf("second claim: %v", err)
	}
	for _, o := range []IDRefusal{{ProfileID: "kid", BrokerID: "acme", RequestID: 7}, {ProfileID: "jane", BrokerID: "globex", RequestID: 7}, {ProfileID: "jane", BrokerID: "acme", RequestID: 8}} {
		if err := s.ClaimIDRefusal(o); err != nil {
			t.Errorf("%+v blocked: %v", o, err)
		}
	}
	if err := s.FinishIDRefusal(r, "<m@x>"); err != nil || !sent(r) {
		t.Errorf("finish: %v", err)
	}
	if err := s.ReleaseIDRefusal(r); err != nil || sent(r) {
		t.Errorf("release: %v", err)
	}
}

func TestRequestAnsweredBy(t *testing.T) {
	s := newTestStore(t)
	day := func(n int) time.Time { return time.Date(2026, 1, n, 12, 0, 0, 0, time.UTC) }
	for _, r := range []Record{
		{ProfileID: "jane", BrokerID: "acme", Template: "gdpr", Status: StatusSent, SentAt: day(1)},
		{ProfileID: "jane", BrokerID: "acme", Template: "gdpr-followup", Status: StatusSent, SentAt: day(5)},
		{ProfileID: "jane", BrokerID: "acme", Template: "gdpr", Status: StatusFailed, SentAt: day(6)},
		{ProfileID: "jane", BrokerID: "acme", Template: "ukgdpr", Status: StatusSent, SentAt: day(20)},
		{ProfileID: "kid", BrokerID: "acme", Template: "ccpa", Status: StatusSent, SentAt: day(9)},
	} {
		if err := s.Add(&r); err != nil {
			t.Fatal(err)
		}
	}
	for name, c := range map[string]struct {
		at   time.Time
		want string
	}{
		"between":             {day(10), "gdpr"},
		"after both":          {day(21), "ukgdpr"},
		"broker's clock slow": {day(20).Add(-10 * time.Minute), "ukgdpr"},
		"no reply date":       {time.Time{}, "ukgdpr"},
		"before any":          {day(1).Add(-48 * time.Hour), ""},
	} {
		got, err := s.RequestAnsweredBy("jane", "acme", c.at)
		if err != nil {
			t.Fatal(err)
		}
		if got == nil && c.want != "" || got != nil && got.Template != c.want {
			t.Errorf("%s: %+v, want %q", name, got, c.want)
		}
	}
}
