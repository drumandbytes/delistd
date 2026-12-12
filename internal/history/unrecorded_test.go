// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func rec(broker, msgID string, at time.Time) *Record {
	return &Record{ProfileID: "alice", BrokerID: broker, BrokerName: broker, Email: broker + "@x.example", Template: "gdpr",
		Status: StatusSent, MessageID: msgID, SentAt: at}
}

func countRows(t *testing.T, s *Store, broker string) int {
	t.Helper()
	var n int
	if err := s.queryRow(`SELECT COUNT(*) FROM removal_requests WHERE broker_id = ?`, broker).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestJournalReplayedOnReopen(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "history.db")
	s, err := NewStore(db)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.JournalUnrecordedSend(rec("acme", "<1@x>", time.Now().Add(-time.Hour))); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.UnrecordedSendSince("broker", "alice", "acme"); !ok {
		t.Fatal("journaled send not visible")
	}
	_ = s.Close()

	s2, err := NewStore(db)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s2.Close() }()
	if n := countRows(t, s2, "acme"); n != 1 {
		t.Errorf("rows after replay = %d, want 1", n)
	}
	if _, err := os.Stat(filepath.Join(dir, unrecordedFile)); !os.IsNotExist(err) {
		t.Errorf("journal file still there: %v", err)
	}
}

func TestJournalTornLineDoesNotSwallowNext(t *testing.T) {
	s := newTestStore(t)
	if err := os.WriteFile(s.journalPath, []byte(`{"kind":"broker","profile":"alice","target":"ghost","at":"2026-`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.JournalUnrecordedSend(rec("acme", "<1@x>", time.Now())); err != nil {
		t.Fatal(err)
	}
	got := s.readUnrecorded()
	if len(got) != 1 || got[0].TargetID != "acme" {
		t.Fatalf("entries = %+v, want only acme", got)
	}
}

func TestReplayFailureKeepsEntry(t *testing.T) {
	s := newTestStore(t)
	if err := s.JournalUnrecordedSend(rec("acme", "<1@x>", time.Now())); err != nil {
		t.Fatal(err)
	}
	_ = s.db.Close() // Add fails now
	s.replayUnrecorded()
	raw, err := os.ReadFile(s.journalPath)
	if err != nil || !strings.Contains(string(raw), `"acme"`) {
		t.Fatalf("entry lost after a failed replay: %q, %v", raw, err)
	}
}

func TestJournalConcurrentAppends(t *testing.T) {
	s := newTestStore(t)
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.JournalUnrecordedSend(rec("acme", "", time.Now())); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if n := len(s.readUnrecorded()); n != 6 {
		t.Errorf("entries = %d, want 6", n)
	}
}

func TestReplayIdempotentAndExpires(t *testing.T) {
	s := newTestStore(t)
	at := time.Now().Add(-time.Hour)
	// already stored (crash between insert and rewrite), same message id; and one without id
	if err := s.Add(rec("acme", "<1@x>", at)); err != nil {
		t.Fatal(err)
	}
	if err := s.Add(rec("globex", "", at)); err != nil {
		t.Fatal(err)
	}
	for _, r := range []*Record{rec("acme", "<1@x>", at), rec("globex", "", at), rec("new", "<2@x>", at),
		rec("old", "<3@x>", time.Now().Add(-ResendCooldown-time.Hour))} {
		if err := s.JournalUnrecordedSend(r); err != nil {
			t.Fatal(err)
		}
	}
	s.replayUnrecorded()
	s.replayUnrecorded()
	for broker, want := range map[string]int{"acme": 1, "globex": 1, "new": 1} {
		if n := countRows(t, s, broker); n != want {
			t.Errorf("%s rows = %d, want %d", broker, n, want)
		}
	}
	if _, err := os.Stat(s.journalPath); !os.IsNotExist(err) {
		t.Errorf("journal should be empty and removed: %v", err)
	}
}

func TestExpiredUnreplayableEntryIsDropped(t *testing.T) {
	s := newTestStore(t)
	_ = s.JournalUnrecordedSend(rec("old", "<3@x>", time.Now().Add(-ResendCooldown-time.Hour)))
	_ = s.JournalUnrecordedSend(rec("fresh", "<4@x>", time.Now()))
	_ = s.db.Close()
	s.replayUnrecorded()
	got := s.readUnrecorded()
	if len(got) != 1 || got[0].TargetID != "fresh" {
		t.Errorf("entries = %+v, want only fresh", got)
	}
}

func TestCountSentSinceProfilesIncludesJournal(t *testing.T) {
	s := newTestStore(t)
	now := time.Now()
	addRecordForProfile(t, s, "alice", "a", StatusSent, now)
	_ = s.JournalUnrecordedSend(rec("b", "<b@x>", now))
	_ = s.JournalUnrecordedSend(rec("c", "<c@x>", now.Add(-48*time.Hour))) // before the window
	n, err := s.CountSentSinceProfiles([]string{"alice"}, now.Add(-time.Hour))
	if err != nil || n != 2 {
		t.Errorf("count = %d, %v; want 2 (one stored, one journaled)", n, err)
	}
	if n, _ := s.CountSentSinceProfiles([]string{"bob"}, now.Add(-time.Hour)); n != 0 {
		t.Errorf("other profile counted %d", n)
	}
}
