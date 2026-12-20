// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/testenv"
)

// A first-generation database (no profile_id, pipeline, actor, body or review
// columns) is upgraded in place, keeps its rows, and reopens unchanged.
func TestOldSchemaUpgradesAllTablesAndIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TABLE removal_requests (id INTEGER PRIMARY KEY AUTOINCREMENT, broker_id TEXT NOT NULL, broker_name TEXT NOT NULL,
			email TEXT NOT NULL, template TEXT NOT NULL, status TEXT NOT NULL, message_id TEXT, error TEXT, sent_at DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE broker_responses (id INTEGER PRIMARY KEY AUTOINCREMENT, broker_id TEXT NOT NULL, broker_name TEXT NOT NULL,
			response_type TEXT NOT NULL, email_from TEXT, email_subject TEXT, form_url TEXT, confirm_url TEXT, confidence REAL,
			needs_review INTEGER DEFAULT 0, received_at DATETIME, processed_at DATETIME, created_at DATETIME DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE pending_tasks (id INTEGER PRIMARY KEY AUTOINCREMENT, broker_id TEXT NOT NULL, broker_name TEXT NOT NULL,
			task_type TEXT NOT NULL, form_url TEXT, screenshot_path TEXT, browser_state TEXT, notes TEXT, status TEXT DEFAULT 'pending',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP, completed_at DATETIME)`,
		`INSERT INTO removal_requests (broker_id, broker_name, email, template, status, sent_at)
			VALUES ('acme', 'Acme', 'p@acme.example', 'gdpr', 'sent', '2026-03-01T12:00:00Z')`,
		`INSERT INTO broker_responses (broker_id, broker_name, response_type, email_from, email_subject, confidence, needs_review, received_at)
			VALUES ('acme', 'Acme', 'confirmation_required', 'p@acme.example', 'Confirm', 0.8, 1, '2026-03-02T12:00:00Z')`,
		`INSERT INTO pending_tasks (broker_id, broker_name, task_type, status) VALUES ('acme', 'Acme', 'manual_form', 'pending')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	_ = db.Close()

	check := func(s *Store) {
		t.Helper()
		reqs, err := s.GetRecentRequests(DefaultProfileID, 10)
		if err != nil || len(reqs) != 1 || reqs[0].BrokerID != "acme" || reqs[0].SentMethod != "smtp" {
			t.Fatalf("requests after upgrade: %+v, %v", reqs, err)
		}
		if want := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC); !reqs[0].SentAt.Equal(want) {
			t.Errorf("sent_at = %v, want %v", reqs[0].SentAt, want)
		}
		resps, err := s.GetAllBrokerResponses()
		if err != nil || len(resps) != 1 || resps[0].ProfileID != DefaultProfileID || !resps[0].NeedsReview || resps[0].Unverified {
			t.Fatalf("responses after upgrade: %+v, %v", resps, err)
		}
		tasks, err := s.GetPendingTasks(DefaultProfileID, "", "pending")
		if err != nil || len(tasks) != 1 || tasks[0].BrokerID != "acme" {
			t.Fatalf("tasks after upgrade: %+v, %v", tasks, err)
		}
	}
	s, err := NewStore(path)
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	check(s)
	// the new tables exist and work
	if err := s.SetAccountMark(DefaultProfileID, "facebook", AccountHave); err != nil {
		t.Errorf("account marks table missing after upgrade: %v", err)
	}
	if err := s.AddListingCheck(DefaultProfileID, "acme", CheckListed, ""); err != nil {
		t.Errorf("listing_checks table missing after upgrade: %v", err)
	}
	_ = s.Close()

	s, err = NewStore(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = s.Close() }()
	check(s)
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM data_migrations WHERE name = ?`, utcMigration).Scan(&n); err != nil || n != 1 {
		t.Errorf("utc migration recorded %d times, %v", n, err)
	}
}

func TestNewStoreFailsWhenPathIsUnusable(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "plain")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if s, err := NewStore(filepath.Join(file, "sub", "h.db")); err == nil {
		_ = s.Close()
		t.Error("directory under a regular file: want error")
	} else if !strings.Contains(err.Error(), "history directory") {
		t.Errorf("err = %v", err)
	}
	// the db path is itself a directory: it cannot be opened as a file
	if s, err := NewStore(dir); err == nil {
		_ = s.Close()
		t.Error("db path is a directory: want error")
	}
}

func TestNewStoreRejectsGarbageDatabaseFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.db")
	if err := os.WriteFile(path, []byte(strings.Repeat("this is not a sqlite database ", 20)), 0o600); err != nil {
		t.Fatal(err)
	}
	if s, err := NewStore(path); err == nil {
		_ = s.Close()
		t.Error("garbage file: want migrate error")
	}
}

func TestDSNForEscapesQueryCharacters(t *testing.T) {
	abs, err := filepath.Abs(filepath.Join("rel", "a?b#c.db"))
	if err != nil {
		t.Fatal(err)
	}
	u := &url.URL{Scheme: "file", OmitHost: true, Path: "/" + strings.TrimPrefix(filepath.ToSlash(abs), "/")}
	got := dsnFor(filepath.Join("rel", "a?b#c.db"))
	if !strings.HasPrefix(got, u.String()+"?") || !strings.Contains(got, "a%3Fb%23c.db?") {
		t.Errorf("dsn = %q", got)
	}
	for _, p := range []string{"journal_mode(WAL)", "busy_timeout(5000)", "_txlock=immediate"} {
		if !strings.Contains(got, p) {
			t.Errorf("dsn %q missing %s", got, p)
		}
	}
}

func TestDefaultDBPathWithoutHomeFallsBackToCWD(t *testing.T) {
	testenv.SetHome(t, "")
	if _, err := os.UserHomeDir(); err == nil {
		t.Skip("this OS still resolves a home directory")
	}
	if got := DefaultDBPath(); got != "history.db" {
		t.Errorf("DefaultDBPath = %q, want history.db", got)
	}
}

func TestNewStoreRelativePath(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	s, err := NewStore(filepath.Join("sub", "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("CREATE TABLE IF NOT EXISTS rel_probe (v TEXT)"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("INSERT INTO rel_probe VALUES ('x')"); err != nil {
		t.Fatal(err)
	}
	var v string
	if err := s.db.QueryRow("SELECT v FROM rel_probe").Scan(&v); err != nil || v != "x" {
		t.Fatalf("read back %q, %v", v, err)
	}
	_ = s.Close()
	if _, err := os.Stat(filepath.Join(dir, "sub", "history.db")); err != nil {
		t.Errorf("db not in cwd: %v", err)
	}
	if _, err := os.Stat(filepath.Join(string(filepath.Separator), "sub", "history.db")); err == nil {
		t.Error("db created at filesystem root")
	}
}

func TestDSNForRelativeEqualsAbs(t *testing.T) {
	t.Chdir(t.TempDir())
	if a, b := dsnFor("x.db"), dsnFor(mustAbs(t, "x.db")); a != b {
		t.Errorf("relative %q != abs %q", a, b)
	}
}

func mustAbs(t *testing.T, p string) string {
	t.Helper()
	a, err := filepath.Abs(p)
	if err != nil {
		t.Fatal(err)
	}
	return a
}
