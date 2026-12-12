// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/smtptest"
)

func TestSocialArgErrors(t *testing.T) {
	e := newCLIEnv(t, manualConfig)
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"social", "--email"}, "need one platform"},
		{[]string{"social", "--login", "x"}, "need one platform"},
		{[]string{"social", "--country", "Narnia"}, "unknown country"},
		{[]string{"--profile", "default", "social", "--mark", "have"}, "--mark needs one platform"},
		{[]string{"--profile", "default", "social", "nosuchplatform", "--mark", "have"}, "no platform"},
		{[]string{"social", "nosuchplatform12345"}, "no platform matches"},
		{[]string{"social", "--category", "nosuchcategory"}, "no platforms match"},
		{[]string{"--profile", "default", "social", "--email", "nosuchplatform"}, "no platform"},
	}
	for _, c := range cases {
		_, err := e.run(t, "", c.args...)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: err = %v, want %q", c.args, err, c.want)
		}
	}
}

func TestMonitorReportsEveryUnreachableInbox(t *testing.T) {
	e := newCLIEnv(t, manualConfig+"inbox:\n  enabled: true\n  server: 127.0.0.1\n  port: 1\n  email: a@b.example\n  password: p\n")
	out, err := e.run(t, "", "monitor", "--days", "3")
	if err == nil || !strings.Contains(err.Error(), "failed to connect to inbox a@b.example") {
		t.Errorf("err = %v", err)
	}
	if strings.Contains(out, "Summary for") {
		t.Errorf("printed a summary for an inbox that never connected:\n%s", out)
	}
}

func TestSendDryRunReportsTemplateRenderFailure(t *testing.T) {
	rl := smtptest.Start(t)
	e := newCLIEnv(t, customRelayConfig(rl, "Subject: x\n\nDear {{.BrokerName.Missing}}"))
	out, err := e.run(t, "", "--profile", "default", "send", "--dry-run")
	if err != nil {
		t.Fatalf("a render failure should be reported per broker, not abort: %v", err)
	}
	mustContain(t, out, "Failed to render template", "can't evaluate field Missing", "0 brokers would receive emails")
	if strings.Contains(out, "Would send:") {
		t.Errorf("claimed to send a broken template:\n%s", out)
	}
}

func TestDraftPrintsLocalLawNotice(t *testing.T) {
	cfg := `profiles:
  - id: default
    first_name: Ana
    last_name: Silva
    email: ana@example.com
    country: Brazil
options:
  send_mode: manual
`
	e := newCLIEnv(t, cfg)
	out, err := e.run(t, "", "--profile", "default", "draft", "acme")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Your profile is in BR", `"lgpd"`, "no_local_law: true")

	e = newCLIEnv(t, cfg+"  no_local_law: true\n")
	out, err = e.run(t, "", "--profile", "default", "draft", "acme")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Your profile is in") {
		t.Errorf("notice shown despite no_local_law:\n%s", out)
	}
}

func TestSocialSearchSeveralHitsListsIds(t *testing.T) {
	e := newCLIEnv(t, manualConfig)
	out, err := e.run(t, "", "social", "face")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "platforms match", "facebook", "Show one with")
}

func TestSocialMarkWithMineListsAfterMarking(t *testing.T) {
	e := newCLIEnv(t, manualConfig)
	out, err := e.run(t, "", "--profile", "default", "social", "tinder", "--mark", "have", "--mine")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Tinder: have", "Accounts marked for profile default", "tinder")
	out, _ = e.run(t, "", "--profile", "default", "social", "tinder", "--mark", "clear")
	mustContain(t, out, "Tinder: cleared")
}

func TestSocialEmailManualSentAndMissing(t *testing.T) {
	e := newCLIEnv(t, manualConfig+"social:\n  enabled: true\n  email: true\n")
	if _, err := e.run(t, "", "--profile", "default", "social", "kick", "--mark", "have"); err != nil {
		t.Fatal(err)
	}
	out, err := e.run(t, "", "--profile", "default", "social", "kick", "--email")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Missing: ", "--login", "Send it from your mail app")
	if _, err := e.run(t, "y\n", "--profile", "default", "social", "kick", "--email", "--send"); err == nil {
		t.Error("--send in manual mode should fail")
	}
	out, err = e.run(t, "", "--profile", "default", "social", "kick", "--email", "--login", "jane99", "--sent")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Saved the login", "Recorded as sent.")
	out, _ = e.run(t, "", "--profile", "default", "social", "--mine")
	mustContain(t, out, "waiting for a reply")
}

func TestSocialEmailSendRefusesMissingDetails(t *testing.T) {
	rl := smtptest.Start(t)
	e := newCLIEnv(t, relayConfig(rl, "social:\n  enabled: true\n  email: true\n"))
	if _, err := e.run(t, "", "social", "kick", "--mark", "have"); err != nil {
		t.Fatal(err)
	}
	_, err := e.run(t, "y\n", "social", "kick", "--email", "--send")
	if err == nil || !strings.Contains(err.Error(), "details missing") {
		t.Errorf("err = %v", err)
	}
	if len(rl.Recipients()) != 0 {
		t.Error("mail sent with missing details")
	}
}
