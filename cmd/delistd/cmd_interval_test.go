// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

func TestIntervalSettingFromTheCLI(t *testing.T) {
	e := newCLIEnv(t, manualConfig)
	if _, err := e.run(t, "", "config", "set", "schedule.interval_hours", "4"); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(e.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Schedule.IntervalHours != 4 {
		t.Errorf("saved %d, want 4", cfg.Schedule.IntervalHours)
	}
	for _, bad := range []string{"5", "-1", "x", "48"} {
		if _, err := e.run(t, "", "config", "set", "schedule.interval_hours", bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestProfileCustomMailEditKeepsTheInbox(t *testing.T) {
	e := newCLIEnv(t, manualConfig)
	cfg, _ := config.Load(e.cfgPath)
	id := cfg.Profiles[1].ID

	if _, err := e.run(t, "pw-1\n", "profile", "edit", id, "--mail-provider", "custom", "--mail-address", "me@own.example",
		"--smtp-host", "smtp.own.example", "--imap-host", "imap.own.example", "--imap-port", "1993", "--mail-password-stdin"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.run(t, "", "profile", "edit", id, "--mail-address", "new@own.example"); err != nil {
		t.Fatal(err)
	}
	cfg, _ = config.Load(e.cfgPath)
	p, _ := cfg.GetProfile(id)
	if p.Mail == nil || p.Mail.Inbox == nil || p.Mail.Inbox.Server != "imap.own.example" || p.Mail.Inbox.Port != 1993 {
		t.Fatalf("a partial edit lost the inbox: %+v", p.Mail)
	}
	if p.Mail.Email.From != "new@own.example" || p.Mail.Email.SMTP.Host != "smtp.own.example" {
		t.Errorf("email: %+v", p.Mail.Email)
	}
}
