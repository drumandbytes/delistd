// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

func TestProfileAddFromFlags(t *testing.T) {
	e := newCLIEnv(t, manualConfig)

	out, err := e.run(t, "", "profile", "add", "--id", "Kid One", "--first-name", "Ana", "--last-name", "Berzina",
		"--email", "ana@example.org", "--country", "Latvia", "--city", "Riga", "--date-of-birth", "1990-04-23",
		"--other-emails", "a@old.example, b@old.example", "--previous-addresses", "1 Old St, Riga; 2 Older St, Tartu")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "kid-one")
	cfg, err := config.Load(e.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	p, err := cfg.GetProfile("kid-one")
	if err != nil {
		t.Fatal(err)
	}
	if p.Country != "LV" || p.City != "Riga" || p.DateOfBirth != "1990-04-23" ||
		len(p.AdditionalEmails) != 2 || len(p.PreviousAddresses) != 2 || p.Mail != nil {
		t.Errorf("profile = %+v", p)
	}
	if len(cfg.Profiles) != 3 {
		t.Errorf("profiles = %d, want 3", len(cfg.Profiles))
	}
}

func TestProfileAddFromFlagsRefusesBadInput(t *testing.T) {
	e := newCLIEnv(t, manualConfig)
	before, _ := config.Load(e.cfgPath)
	good := []string{"--id", "x", "--first-name", "A", "--last-name", "B", "--email", "a@example.org"}
	with := func(extra ...string) []string { return append(append([]string{"profile", "add"}, good...), extra...) }
	for name, args := range map[string][]string{
		"no id":            {"profile", "add", "--first-name", "A", "--last-name", "B", "--email", "a@example.org"},
		"no email":         {"profile", "add", "--id", "x", "--first-name", "A", "--last-name", "B"},
		"bad email":        {"profile", "add", "--id", "x", "--first-name", "A", "--last-name", "B", "--email", "nope"},
		"unknown country":  with("--country", "Narnia"),
		"bad birth date":   with("--date-of-birth", "1990-13-45"),
		"unknown provider": with("--mail-provider", "carrier-pigeon", "--mail-address", "a@example.org"),
		"mail, no pw":      with("--mail-provider", "gmail", "--mail-address", "a@gmail.com"),
		"remove + others":  with("--mail-remove", "--mail-address", "a@example.org"),
	} {
		if _, err := e.run(t, "", args...); err == nil {
			t.Errorf("%s: succeeded", name)
		}
	}
	if _, err := e.run(t, "", with()...); err != nil {
		t.Fatalf("the base case should work: %v", err)
	}
	if _, err := e.run(t, "", with()...); err == nil {
		t.Error("a duplicate id was accepted")
	}
	after, _ := config.Load(e.cfgPath)
	if len(after.Profiles) != len(before.Profiles)+1 {
		t.Errorf("refused adds changed the profile list: %d -> %d", len(before.Profiles), len(after.Profiles))
	}
}

func TestProfileEditCoreFieldsFromFlags(t *testing.T) {
	e := newCLIEnv(t, manualConfig)
	cfg, _ := config.Load(e.cfgPath)
	id := cfg.Profiles[0].ID

	if _, err := e.run(t, "", "profile", "edit", id, "--first-name", "Jana", "--address", "5 New St", "--country", "de", "--zip", "10115", "--phone", ""); err != nil {
		t.Fatal(err)
	}
	cfg, _ = config.Load(e.cfgPath)
	p, _ := cfg.GetProfile(id)
	if p.FirstName != "Jana" || p.Address != "5 New St" || p.Country != "DE" || p.ZipCode != "10115" || p.Phone != "" {
		t.Errorf("after edit: %+v", p)
	}
	if p.LastName == "" || p.Email == "" {
		t.Errorf("a flag edit cleared fields it was not given: %+v", p)
	}
	if _, err := e.run(t, "", "profile", "edit", id, "--email", "not-an-email"); err == nil {
		t.Error("a bad email was accepted")
	}
}

func TestProfileOwnMailAccountFromFlags(t *testing.T) {
	e := newCLIEnv(t, manualConfig)
	cfg, _ := config.Load(e.cfgPath)
	id := cfg.Profiles[1].ID

	out, err := e.run(t, "app-pw-123\n", "profile", "edit", id, "--mail-provider", "gmail", "--mail-address", "spouse@gmail.com", "--mail-password-stdin")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "app-pw-123") {
		t.Errorf("the password was printed: %q", out)
	}
	cfg, _ = config.Load(e.cfgPath)
	p, _ := cfg.GetProfile(id)
	if p.Mail == nil || p.Mail.Email == nil || p.Mail.Email.From != "spouse@gmail.com" || p.Mail.Email.SMTP.Password != "app-pw-123" ||
		p.Mail.Email.SMTP.Host == "" || p.Mail.Inbox == nil || p.Mail.Inbox.Server == "" {
		t.Fatalf("own mail account: %+v", p.Mail)
	}

	// changing only the address keeps the stored password
	if _, err := e.run(t, "", "profile", "edit", id, "--mail-address", "other@gmail.com"); err != nil {
		t.Fatal(err)
	}
	cfg, _ = config.Load(e.cfgPath)
	if p, _ = cfg.GetProfile(id); p.Mail.Email.From != "other@gmail.com" || p.Mail.Email.SMTP.Password != "app-pw-123" {
		t.Errorf("a partial mail edit lost the password: %+v", p.Mail.Email)
	}

	if _, err := e.run(t, "", "profile", "edit", id, "--mail-remove"); err != nil {
		t.Fatal(err)
	}
	cfg, _ = config.Load(e.cfgPath)
	if p, _ = cfg.GetProfile(id); p.Mail != nil {
		t.Errorf("--mail-remove left %+v", p.Mail)
	}
}
