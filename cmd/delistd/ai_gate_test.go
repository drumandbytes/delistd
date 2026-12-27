// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/smtptest"
)

const gateBrokers = `brokers:
  - id: acme
    name: Acme Data
    email: privacy@acme.example
    region: eu
    category: marketing
  - id: ai-one
    name: Ai One
    email: dsar@ai-one.example
    region: global
    category: ai-provider
`

func TestAIProvidersAreOptIn(t *testing.T) {
	rl := smtptest.Start(t)
	e := newCLIEnv(t, relayConfig(rl, ""))
	if err := os.WriteFile(e.brokersPath, []byte(gateBrokers), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		t.Helper()
		out, err := e.run(t, "", args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return out
	}
	hides := func(out string) bool {
		return strings.Contains(out, "Acme") && !strings.Contains(out, "Ai One") && !strings.Contains(out, "ai-one")
	}
	shows := func(out string) bool { return strings.Contains(out, "Ai One") || strings.Contains(out, "ai-one") }

	for name, args := range map[string][]string{
		"send":      {"send", "--dry-run"},
		"list":      {"brokers", "list"},
		"mark-sent": {"mark-sent", "--region", "eu,global", "--dry-run"},
	} {
		if out := run(args...); !hides(out) {
			t.Errorf("%s: AI providers must be skipped by default:\n%s", name, out)
		}
	}
	// draft writes files, not names
	dir := t.TempDir()
	run("draft", "--region", "eu,global", "-o", dir)
	if _, err := os.Stat(dir + "/ai-one.eml"); err == nil {
		t.Error("draft wrote an AI provider letter by default")
	}
	if _, err := os.Stat(dir + "/acme.eml"); err != nil {
		t.Errorf("draft skipped the normal broker: %v", err)
	}

	// explicit intent
	for name, args := range map[string][]string{
		"send --category":         {"send", "--dry-run", "--category", "ai-provider"},
		"send --broker":           {"send", "--dry-run", "--broker", "ai-one"},
		"brokers list --category": {"brokers", "list", "--category", "ai-provider"},
		"mark-sent --category":    {"mark-sent", "--category", "ai-provider", "--dry-run"},
		"mark-sent id":            {"mark-sent", "ai-one", "--dry-run"},
	} {
		if out := run(args...); !shows(out) {
			t.Errorf("%s must select the AI provider:\n%s", name, out)
		}
	}
	dir = t.TempDir()
	run("draft", "ai-one", "-o", dir)
	if _, err := os.Stat(dir + "/ai-one.eml"); err != nil {
		t.Errorf("draft by id: %v", err)
	}

	// opted in
	if err := os.WriteFile(e.cfgPath, []byte(relayConfig(rl, "  ai_providers: true\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	if out := run("send", "--dry-run"); !shows(out) {
		t.Errorf("options.ai_providers did not include them:\n%s", out)
	}
}
