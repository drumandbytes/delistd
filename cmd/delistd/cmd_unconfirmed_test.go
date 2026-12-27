// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"testing"

	"github.com/drumandbytes/delistd/internal/smtptest"
)

// A lost final reply reads as "may have been sent" everywhere the CLI shows it.
func TestCLIShowsUnconfirmedSends(t *testing.T) {
	relay := smtptest.Start(t)
	relay.AfterData("")
	e := newCLIEnv(t, relayConfig(relay, "social:\n  email: true\n"))
	run := func(stdin string, args ...string) string {
		t.Helper()
		out, err := e.run(t, stdin, args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return out
	}

	out := run("", "send", "--broker", "acme")
	mustContain(t, out, "May have been sent: no reply", "0 sent, 0 failed, 1 may have been sent")
	mustContain(t, run("", "pipeline", "requests"), "❓")
	mustContain(t, run("", "pipeline"), "May have been sent:     1")

	run("", "social", "kick", "--mark", "have")
	if out, err := e.run(t, "y\n", "social", "kick", "--email", "--login", "jane", "--send"); err == nil {
		t.Fatalf("a lost reply reported success:\n%s", out)
	}
	mustContain(t, run("", "social", "--mine"), "may have been sent, check your Sent folder")
}
