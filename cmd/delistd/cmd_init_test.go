package main

import (
	"os"
	"path/filepath"
	"testing"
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
