// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/smtptest"
)

func TestB2BBrokersAreOptIn(t *testing.T) {
	rl := smtptest.Start(t)
	e := newCLIEnv(t, relayConfig(rl, ""))
	list := strings.ReplaceAll(gateBrokers, "category: ai-provider", "category: marketing\n    b2b: true")
	list = strings.NewReplacer("ai-one", "work-one", "Ai One", "Work One").Replace(list)
	if err := os.WriteFile(e.brokersPath, []byte(list), 0o600); err != nil {
		t.Fatal(err)
	}
	check := func(want bool, args ...string) {
		t.Helper()
		out, err := e.run(t, "", args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		if got := strings.Contains(out, "Work One") || strings.Contains(out, "work-one"); got != want {
			t.Errorf("%v: B2B broker selected = %v, want %v:\n%s", args, got, want, out)
		}
	}

	check(false, "send", "--dry-run")
	check(false, "brokers", "list")
	check(false, "mark-sent", "--region", "eu,global", "--dry-run")
	check(false, "send", "--dry-run", "--category", "marketing") // its own category does not lift the gate
	dir := t.TempDir()
	check(false, "draft", "--region", "eu,global", "-o", dir)
	if _, err := os.Stat(dir + "/work-one.eml"); err == nil {
		t.Error("draft wrote a B2B letter by default")
	}

	check(true, "send", "--dry-run", "--category", "b2b")
	check(true, "send", "--dry-run", "--broker", "work-one")
	check(true, "brokers", "list", "--category", "b2b")
	check(true, "mark-sent", "work-one", "--dry-run")

	if err := os.WriteFile(e.cfgPath, []byte(relayConfig(rl, "  b2b: true\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	check(true, "send", "--dry-run")
	check(true, "send", "--dry-run", "--category", "marketing")
}

// The init question turns options.b2b on, and Enter keeps the answer.
func TestInitAsksAboutB2B(t *testing.T) {
	e := newCLIEnv(t, "")
	_ = os.Remove(e.cfgPath)
	blank := make([]string, 11)
	first := append([]string{"Jane", "", "Doe", "", "jane@example.com"}, make([]string, 9)...)
	if out, err := e.run(t, lines(append(first, "2", "", "yes")...), "init"); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	if !loadCfg(t, e).Options.B2B {
		t.Fatal("yes did not turn options.b2b on")
	}
	again := append(blank, "", "", "")
	if out, err := e.run(t, lines(append(again, "2", "", "")...), "init"); err != nil {
		t.Fatalf("init again: %v\n%s", err, out)
	}
	if !loadCfg(t, e).Options.B2B {
		t.Error("Enter did not keep options.b2b")
	}
	if out, err := e.run(t, lines(append(again, "2", "", "no")...), "init"); err != nil {
		t.Fatalf("init no: %v\n%s", err, out)
	}
	if loadCfg(t, e).Options.B2B {
		t.Error("no did not turn options.b2b off")
	}
}
