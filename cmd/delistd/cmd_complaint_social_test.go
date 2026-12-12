// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

func covAddSent(t *testing.T, cfgPath string, sentAt time.Time) {
	t.Helper()
	store, err := history.NewStore(history.DBPathFor(cfgPath))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	if err := store.Add(&history.Record{
		BrokerID: "acme", BrokerName: "Acme Data", Email: "privacy@acme.example",
		Template: "gdpr", Status: history.StatusSent, SentAt: sentAt,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestComplaintWritesFilesForOverdueBroker(t *testing.T) {
	e := newCLIEnv(t, relayConfig(smtptest.Start(t), ""))
	covAddSent(t, e.cfgPath, time.Now().AddDate(0, -3, 0))

	outDir := filepath.Join(t.TempDir(), "out")
	out, err := e.run(t, "", "complaint", "--lang", "en", "-o", outDir)
	if err != nil {
		t.Fatalf("complaint: %v\n%s", err, out)
	}
	mustContain(t, out, "Complaints to", "Attach the evidence report")
	entries, err := os.ReadDir(outDir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("want 1 complaint file, got %v (%v)", entries, err)
	}
	data, err := os.ReadFile(filepath.Join(outDir, entries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, string(data), "Acme Data", "Jane Doe")
	if !strings.Contains(out, entries[0].Name()) {
		t.Errorf("output does not list %s:\n%s", entries[0].Name(), out)
	}

	if _, err := e.run(t, "", "complaint", "globex", "-o", filepath.Join(t.TempDir(), "x")); err == nil ||
		!strings.Contains(err.Error(), "no history for globex") {
		t.Errorf("err = %v, want no history for globex", err)
	}
}

func TestComplaintNothingOverdue(t *testing.T) {
	e := newCLIEnv(t, relayConfig(smtptest.Start(t), ""))
	covAddSent(t, e.cfgPath, time.Now().Add(-24*time.Hour))
	outDir := filepath.Join(t.TempDir(), "out")
	out, err := e.run(t, "", "complaint", "-o", outDir)
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "No broker is past the response deadline")
	if _, err := os.Stat(outDir); err == nil {
		t.Error("output dir created although nothing to write")
	}
}

func TestSocialFindMultipleAndNone(t *testing.T) {
	e := newCLIEnv(t, manualConfig)
	out, err := e.run(t, "", "social", "--profile", "default", "tin")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "match", "Show one with `delistd social <id>`.")
	if _, err := e.run(t, "", "social", "--profile", "default", "zzzz-no-such-platform"); err == nil ||
		!strings.Contains(err.Error(), "no platform matches") {
		t.Errorf("err = %v, want no platform matches", err)
	}
}
