// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A send that cannot be journaled must say so: the caller stops the run
// rather than repeat the email next time.
func TestJournalFailsLoudlyWhenTheFileCannotBeOpened(t *testing.T) {
	s := newTestStore(t)
	if err := os.MkdirAll(s.journalPath, 0o700); err != nil { // a directory where the file should be
		t.Fatal(err)
	}
	if err := s.JournalUnrecordedSend(rec("acme", "<1@x>", time.Now())); err == nil {
		t.Error("journaling into an unopenable path must return an error")
	}
	if _, ok := s.UnrecordedSendSince("broker", "alice", "acme"); ok {
		t.Error("nothing was journaled, yet a send was reported")
	}
}

func TestJournalFailsWhenTheLockCannotBeTaken(t *testing.T) {
	s := newTestStore(t)
	s.journalPath = filepath.Join(t.TempDir(), "missing-dir", "journal.jsonl")
	if err := s.JournalUnrecordedSend(rec("acme", "<1@x>", time.Now())); err == nil {
		t.Error("an unreachable journal directory must return an error")
	}
	if n := s.unrecordedSentSince([]string{"alice"}, time.Now().Add(-time.Hour)); n != 0 {
		t.Errorf("counted %d sends from a journal that cannot be read", n)
	}
	if _, ok := s.UnrecordedSendSince("broker", "alice", "acme"); ok {
		t.Error("reported a send from an unreadable journal")
	}
}
