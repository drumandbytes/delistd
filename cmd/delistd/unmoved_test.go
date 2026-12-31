// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStopsWhenDataIsStillInEraserDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // Windows
	old := filepath.Join(home, ".eraser")
	if err := os.Mkdir(old, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, "config.yaml"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) error {
		root := newRootCmd()
		root.SetArgs(args)
		root.SetOut(io.Discard)
		root.SetErr(io.Discard)
		var err error
		captureStdout(t, func() { err = root.Execute() })
		return err
	}
	if err := run("brokers", "list", "--search", "no such broker"); err == nil || !strings.Contains(err.Error(), old) || !strings.Contains(err.Error(), "upgrading-to-4.0.md") {
		t.Errorf("default directory: err = %v", err)
	}
	if err := run("--config", filepath.Join(home, "other.yaml"), "brokers", "list", "--search", "no such broker"); err != nil {
		t.Errorf("an explicit --config must work: %v", err)
	}
	if err := os.Rename(old, filepath.Join(home, ".delistd")); err != nil {
		t.Fatal(err)
	}
	if err := run("brokers", "list", "--search", "no such broker"); err != nil {
		t.Errorf("after the move: %v", err)
	}
}
