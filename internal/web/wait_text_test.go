// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
)

// The pages tell people how long a broker is left alone. Those numbers are
// typed into the templates, so they have to follow the constants.
func TestWaitTimesInTemplatesMatchTheRules(t *testing.T) {
	days := func(d time.Duration) string { return fmt.Sprintf("%d days", int(d.Hours()/24)) }
	awaiting, recheck := days(history.AwaitingWait), days(history.ConfirmedRecheck)
	for file, want := range map[string][]string{
		"pipeline.html":       {"same broker again within " + awaiting},
		"setup/complete.html": {"same broker again within " + awaiting},
		"brokers/email.html":  {"skipped for " + awaiting},
		"history.html":        {"not emailed again for " + awaiting, "the wait is " + recheck + " by default"},
		"settings.html":       {"re-sent " + awaiting + " after", "the wait is " + recheck + " by default"},
		"accounts/email.html": {"same service waits " + days(history.ResendCooldown)},
	} {
		b, err := os.ReadFile("templates/" + file)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range want {
			if !strings.Contains(string(b), w) {
				t.Errorf("%s does not say %q", file, w)
			}
		}
	}
}
