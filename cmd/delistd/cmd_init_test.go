// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

// A config init can't read must be left alone, not replaced with a blank one.
func TestInitRefusesUnreadableConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	broken := []byte("profiles: [\n")
	if err := os.WriteFile(path, broken, 0o600); err != nil {
		t.Fatal(err)
	}
	prev := cfgFile
	cfgFile = path
	t.Cleanup(func() { cfgFile = prev })

	if err := runInit(); err == nil {
		t.Fatal("runInit succeeded on an unreadable config")
	}
	if got, _ := os.ReadFile(path); string(got) != string(broken) {
		t.Fatalf("config was rewritten: %q", got)
	}
}

// Re-running init keeps settings it doesn't ask about.
func TestInitKeepsUnaskedSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	cfg := &config.Config{
		Profiles: []config.NamedProfile{{ID: "default", Profile: config.Profile{FirstName: "Ada", Email: "ada@example.org"}}},
		Options:  config.Options{SendMode: "manual", DryRun: true},
		Schedule: config.Schedule{Enabled: true},
	}
	if err := config.Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	prev := cfgFile
	cfgFile = path
	t.Cleanup(func() { cfgFile = prev })

	// every answer blank: keep the current values
	stdin := os.Stdin
	t.Cleanup(func() { os.Stdin = stdin })
	os.Stdin, _ = os.Open(os.DevNull)
	stdout := os.Stdout
	t.Cleanup(func() { os.Stdout = stdout })
	os.Stdout, _ = os.Open(os.DevNull)

	if err := runInit(); err != nil {
		t.Fatal(err)
	}
	got, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Schedule.Enabled || !got.Options.DryRun || !got.IsManualSend() || got.PrimaryProfile().FirstName != "Ada" {
		t.Fatalf("init dropped settings: %+v", got)
	}
}

// Choosing manual mode must not wipe the saved sending account.
func TestInitManualKeepsSavedSMTP(t *testing.T) {
	e := newCLIEnv(t, passphraseTestConfig)
	out, err := e.run(t, lines("", "", "", "", "", "", "", "", "", "", "", "", "", "", "2", ""), "init")
	if err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	cfg := loadCfg(t, e)
	if !cfg.IsManualSend() || cfg.Email.SMTP.Host != "smtp.example.com" || cfg.Email.SMTP.Password != "smtp-secret" {
		t.Errorf("manual switch dropped the SMTP account: %+v", cfg.Email)
	}
}
