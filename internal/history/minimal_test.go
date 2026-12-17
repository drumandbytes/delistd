// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func TestMinimalRoundTrip(t *testing.T) {
	s := newTestStore(t)
	for _, m := range []bool{false, true} {
		if err := s.Add(&Record{BrokerID: "b", BrokerName: "B", Email: "b@example.com", Template: "gdpr", Status: StatusSent, SentAt: time.Now(), Minimal: m}); err != nil {
			t.Fatal(err)
		}
	}
	all, err := s.GetAllRequests(DefaultProfileID)
	if err != nil || len(all) != 2 {
		t.Fatalf("got %d, %v", len(all), err)
	}
	if all[0].Minimal || !all[1].Minimal {
		t.Errorf("minimal flags = %v, %v; want false, true", all[0].Minimal, all[1].Minimal)
	}
}

func TestMinimalColumnMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TABLE removal_requests (id INTEGER PRIMARY KEY AUTOINCREMENT, broker_id TEXT NOT NULL, broker_name TEXT NOT NULL,
			email TEXT NOT NULL, template TEXT NOT NULL, status TEXT NOT NULL, message_id TEXT, error TEXT, sent_at DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP)`,
		`INSERT INTO removal_requests (broker_id, broker_name, email, template, status, sent_at)
			VALUES ('acme', 'Acme', 'p@acme.example', 'gdpr', 'sent', '2026-03-01T12:00:00Z')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	_ = db.Close()
	s, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	all, err := s.GetAllRequests(DefaultProfileID)
	if err != nil || len(all) != 1 || all[0].Minimal {
		t.Fatalf("old row must read as full: %+v, %v", all, err)
	}
}

func TestMinimalSurvivesJournalReplay(t *testing.T) {
	s := newTestStore(t)
	rec := &Record{BrokerID: "b", BrokerName: "B", Email: "b@example.com", Template: "gdpr", Status: StatusSent, SentAt: time.Now(), Minimal: true}
	if err := s.JournalUnrecordedSend(rec); err != nil {
		t.Fatal(err)
	}
	s.replayUnrecorded()
	all, _ := s.GetAllRequests(DefaultProfileID)
	if len(all) != 1 || !all[0].Minimal {
		t.Errorf("replayed row lost the flag: %+v", all)
	}
}
