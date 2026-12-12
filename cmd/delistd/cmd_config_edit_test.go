// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

func TestConfigAddAndRemoveListEntries(t *testing.T) {
	e := newCLIEnv(t, manualConfig)

	for _, id := range []string{"spokeo", "Radaris", "SPOKEO"} { // the repeat, in any case, adds nothing
		if _, err := e.run(t, "", "config", "add", "options.excluded_brokers", id); err != nil {
			t.Fatalf("add %s: %v", id, err)
		}
	}
	cfg, err := config.Load(e.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Options.ExcludedBrokers, ","); got != "spokeo,Radaris" {
		t.Errorf("after add: %q", got)
	}

	out, err := e.run(t, "", "config", "rm", "options.excluded_brokers", "SPOKEO")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "options.excluded_brokers = Radaris")

	for _, args := range [][]string{
		{"config", "rm", "options.excluded_brokers", "never-there"},
		{"config", "add", "options.rate_limit_ms", "5"}, // not a list
		{"config", "add", "options.excluded_brokers", "a,b"},
		{"config", "add", "options.excluded_brokers", " "},
		{"config", "add", "options.regions", "mars"}, // the key's own check still applies
	} {
		if _, err := e.run(t, "", args...); err == nil {
			t.Errorf("%v succeeded", args)
		}
	}
	if cfg, _ = config.Load(e.cfgPath); len(cfg.Options.Regions) != 0 || strings.Join(cfg.Options.ExcludedBrokers, ",") != "Radaris" {
		t.Errorf("a refused edit changed the config: regions=%v excluded=%v", cfg.Options.Regions, cfg.Options.ExcludedBrokers)
	}
}

func TestConfigSecretReadsStdinAndNeverEchoes(t *testing.T) {
	e := newCLIEnv(t, manualConfig)

	out, err := e.run(t, "s3cret-pw\n", "config", "secret", "inbox.password")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "s3cret-pw") {
		t.Errorf("the password was printed: %q", out)
	}
	cfg, err := config.Load(e.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Inbox.Password != "s3cret-pw" {
		t.Errorf("inbox password = %q", cfg.Inbox.Password)
	}

	if _, err := e.run(t, "smtp-pw\r\n", "config", "secret", "email.smtp.password"); err != nil {
		t.Fatal(err)
	}
	if cfg, _ = config.Load(e.cfgPath); cfg.Email.SMTP.Password != "smtp-pw" {
		t.Errorf("smtp password = %q (a CRLF must be trimmed)", cfg.Email.SMTP.Password)
	}

	for name, args := range map[string][]string{
		"unknown key": {"config", "secret", "options.dry_run"},
		"empty":       {"config", "secret", "inbox.password"},
	} {
		if _, err := e.run(t, "\n", args...); err == nil {
			t.Errorf("%s: succeeded", name)
		}
	}
	if cfg, _ = config.Load(e.cfgPath); cfg.Inbox.Password != "s3cret-pw" {
		t.Errorf("an empty password replaced the saved one: %q", cfg.Inbox.Password)
	}
}

func TestConfigSecretRefusesAnOAuthAccount(t *testing.T) {
	e := newCLIEnv(t, manualConfig)
	if err := config.Update(e.cfgPath, func(c *config.Config) error {
		c.Inbox.Auth = config.AuthOAuth2
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	_, err := e.run(t, "pw\n", "config", "secret", "inbox.password")
	if err == nil || !strings.Contains(err.Error(), "oauth login") {
		t.Errorf("an OAuth account took a password: %v", err)
	}
}
