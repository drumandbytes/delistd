// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/smtptest"
)

const socialPrefsConfig = manualConfig + `social:
  enabled: true
  categories: [social, messaging]
`

// Saved categories narrow the summary and say what they hid; --all, search and
// --category still reach everything.
func TestSocialSummaryHonoursSavedCategories(t *testing.T) {
	e := newCLIEnv(t, socialPrefsConfig)
	out, err := e.run(t, "", "social")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "messaging", "Hidden by your category setting", "dating")
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "shopping ") {
			t.Errorf("a hidden category was listed: %q", line)
		}
	}

	out, err = e.run(t, "", "social", "--category", "dating")
	if err != nil || !strings.Contains(out, "Tinder") {
		t.Errorf("--category should ignore the saved setting: %v\n%.300s", err, out)
	}
	if out, err = e.run(t, "", "social", "tinder"); err != nil || !strings.Contains(out, "Tinder") {
		t.Errorf("search should ignore the saved setting: %v", err)
	}

	// no setting: nothing hidden
	e = newCLIEnv(t, manualConfig)
	if out, _ = e.run(t, "", "social"); strings.Contains(out, "Hidden by") {
		t.Error("nothing should be hidden without a setting")
	}
}

func TestSocialOffInConfig(t *testing.T) {
	e := newCLIEnv(t, manualConfig+"social:\n  enabled: false\n")
	out, err := e.run(t, "", "social")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "turned off")
	if strings.Contains(out, "Account deletion checklist") {
		t.Errorf("summary printed while off:\n%s", out)
	}
}

func TestSocialMarksArePerProfile(t *testing.T) {
	e := newCLIEnv(t, manualConfig)
	if _, err := e.run(t, "", "social", "tinder", "--mark", "have"); err == nil {
		t.Fatal("two profiles and no --profile should be ambiguous")
	}
	out, err := e.run(t, "", "--profile", "default", "social", "tinder", "--mark", "deleted")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "deleted")
	out, _ = e.run(t, "", "--profile", "default", "social", "--mine")
	mustContain(t, out, "tinder")
	out, _ = e.run(t, "", "--profile", "spouse", "social", "--mine")
	if strings.Contains(out, "tinder") {
		t.Errorf("spouse sees the other profile's marks:\n%s", out)
	}
	if _, err := e.run(t, "", "--profile", "default", "social", "tinder", "--mark", "clear"); err != nil {
		t.Fatal(err)
	}
	out, _ = e.run(t, "", "--profile", "default", "social", "--mine")
	mustContain(t, out, "No accounts marked")
	if _, err := e.run(t, "", "--profile", "default", "social", "tinder", "--mark", "bogus"); err == nil {
		t.Error("bad status accepted")
	}
}

// A country puts its own platforms first and keeps the others, marked.
func TestSocialListsOtherCountriesAfterwards(t *testing.T) {
	e := newCLIEnv(t, manualConfig)
	out, err := e.run(t, "", "social", "--all", "--country", "LV")
	if err != nil {
		t.Fatal(err)
	}
	i, j := strings.Index(out, "Facebook"), strings.Index(out, "Tied to other countries")
	k := strings.Index(out, "Kleinanzeigen")
	if i < 0 || j < 0 || k < j || i > j {
		t.Fatalf("order wrong: facebook %d, heading %d, kleinanzeigen %d", i, j, k)
	}
	if out, _ = e.run(t, "", "social", "kleinanzeigen", "--country", "LV"); !strings.Contains(out, "Tied to DE") {
		t.Errorf("showing a foreign platform should say where it applies:\n%.300s", out)
	}
}

func TestSocialEmailDraftAndSend(t *testing.T) {
	rl := smtptest.Start(t)
	e := newCLIEnv(t, relayConfig(rl, "social:\n  enabled: true\n  email: true\n"))

	if _, err := e.run(t, "", "social", "kick", "--email"); err == nil {
		t.Fatal("drafted an email for an account that isn't marked")
	}
	if _, err := e.run(t, "", "social", "kick", "--mark", "have"); err != nil {
		t.Fatal(err)
	}
	out, err := e.run(t, "", "social", "kick", "--email", "--login", "jane99")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "To:      support@kick.com", "Username: jane99", "Article 17", "Nothing sent")
	if len(rl.Recipients()) != 0 {
		t.Fatal("draft alone sent mail")
	}

	out, _ = e.run(t, "n\n", "social", "kick", "--email", "--send")
	mustContain(t, out, "Not sent.")
	if len(rl.Recipients()) != 0 {
		t.Fatal("sent after answering n")
	}
	out, err = e.run(t, "y\n", "social", "kick", "--email", "--send")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Sent.")
	if got := rl.Recipients(); len(got) != 1 || got[0] != "support@kick.com" {
		t.Fatalf("recipients = %v", got)
	}
	out, _ = e.run(t, "", "social", "--mine")
	mustContain(t, out, "waiting for a reply")
	if _, err := e.run(t, "y\n", "social", "kick", "--email", "--send"); err == nil {
		t.Error("second send inside the cooldown")
	}
}

func TestSocialEmailNeedsTheSetting(t *testing.T) {
	rl := smtptest.Start(t)
	e := newCLIEnv(t, relayConfig(rl, ""))
	_, _ = e.run(t, "", "social", "kick", "--mark", "have")
	if _, err := e.run(t, "", "social", "kick", "--email"); err == nil || !strings.Contains(err.Error(), "turned off") {
		t.Errorf("err = %v", err)
	}
}
