// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

// Scripts written for 3.8 must keep working through 3.x (docs/stability.md):
// same flags and arguments, plus one note naming the replacement.
func TestRenamedCommandsStillWork(t *testing.T) {
	for old, want := range map[string]struct{ use, now string }{
		"update-brokers":  {"update-brokers", "delistd update"},
		"list-brokers":    {"list-brokers", "delistd brokers list"},
		"add-broker":      {"add-broker", "delistd brokers add"},
		"mark-bounced":    {"mark-bounced <broker-id> [<broker-id>...]", "delistd bounces mark"},
		"cleanup-bounces": {"cleanup-bounces", "delistd bounces clear"},
		"status":          {"status", "delistd pipeline requests"},
	} {
		root := newRootCmd()
		cmd, _, err := root.Find([]string{old})
		if err != nil {
			t.Errorf("%s is gone: %v", old, err)
			continue
		}
		if cmd.Use != want.use || !strings.Contains(cmd.Deprecated, "`"+want.now+"`") {
			t.Errorf("%s: use %q, note %q", old, cmd.Use, cmd.Deprecated)
		}
		now, _, err := root.Find(strings.Fields(want.now)[1:])
		if err != nil || now.CommandPath() != want.now {
			t.Errorf("%s points to %q, which is not a command", old, want.now)
			continue
		}
		cmd.Flags().VisitAll(func(f *pflag.Flag) {
			if now.Flags().Lookup(f.Name) == nil {
				t.Errorf("%s --%s has no counterpart on %s", old, f.Name, want.now)
			}
		})
	}
}

func TestRenamedCommandNoteGoesToStderr(t *testing.T) {
	e := newCLIEnv(t, "")
	run := func(args ...string) string {
		t.Helper()
		f, err := os.CreateTemp(t.TempDir(), "stderr")
		if err != nil {
			t.Fatal(err)
		}
		oldErr, oldOut := os.Stderr, os.Stdout
		defer func() { os.Stderr, os.Stdout = oldErr, oldOut }()
		null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = null.Close() }()
		os.Stderr, os.Stdout = f, null
		root := newRootCmd() // no SetOut or SetErr: main does not set them either
		root.SetArgs(append([]string{"--config", e.cfgPath, "--brokers", e.brokersPath}, args...))
		if err := root.Execute(); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		_ = f.Close()
		out, err := os.ReadFile(f.Name())
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	if got := run("list-brokers"); strings.Count(got, "is deprecated") != 1 || !strings.Contains(got, "`delistd brokers list`") {
		t.Errorf("old name: note %q", got)
	}
	if got := run("brokers", "list"); strings.Contains(got, "deprecated") {
		t.Errorf("new name prints %q", got)
	}

	var help bytes.Buffer
	root := newRootCmd()
	root.SetOut(&help)
	root.SetArgs([]string{"--help"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	for _, hidden := range []string{"list-brokers", "audit-brokers", "validate-brokers", "  status"} {
		if strings.Contains(help.String(), hidden) {
			t.Errorf("--help still lists %q", hidden)
		}
	}
}
