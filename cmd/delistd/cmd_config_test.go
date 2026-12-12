// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

func TestConfigListGetSet(t *testing.T) {
	e := newCLIEnv(t, manualConfig)

	out, err := e.run(t, "", "config", "list")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "options.rate_limit_ms", "inbox.folder", "pipeline.browser_headless")

	out, err = e.run(t, "", "config", "set", "options.regions", "EU, global")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "options.regions = eu,global")
	got, _ := e.run(t, "", "config", "get", "options.regions")
	if strings.TrimSpace(got) != "eu,global" {
		t.Errorf("get = %q", got)
	}

	// it persisted through a fresh load, and the rest of the config survived
	cfg, err := config.Load(e.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(cfg.Options.Regions, ",") != "eu,global" || !cfg.IsManualSend() || len(cfg.Profiles) != 2 {
		t.Errorf("config after set: regions=%v manual=%v profiles=%d", cfg.Options.Regions, cfg.IsManualSend(), len(cfg.Profiles))
	}

	if _, err := e.run(t, "", "config", "set", "options.regions", ""); err != nil {
		t.Fatal(err)
	}
	if cfg, _ = config.Load(e.cfgPath); len(cfg.Options.Regions) != 0 {
		t.Errorf("empty value did not clear: %v", cfg.Options.Regions)
	}
}

func TestConfigSetRefusesBadInput(t *testing.T) {
	e := newCLIEnv(t, manualConfig)
	before, _ := os.ReadFile(e.cfgPath)
	for _, args := range [][]string{
		{"config", "set", "options.nope", "1"},
		{"config", "set", "email.smtp.password", "secret"}, // exempt: has its own flow
		{"config", "set", "options.rate_limit_ms", "fast"},
		{"config", "set", "options.template", "custom"},
		{"config", "set", "options.custom_template", "Hi {{.NoSuchField}}"},
		{"config", "get", "options.nope"},
	} {
		if _, err := e.run(t, "", args...); err == nil {
			t.Errorf("%v succeeded", args)
		}
	}
	if after, _ := os.ReadFile(e.cfgPath); string(after) != string(before) {
		t.Error("a refused set rewrote the config")
	}
	if _, err := runCLI(t, "", "--config", e.cfgPath+".missing", "config", "set", "options.dry_run", "true"); err == nil {
		t.Error("set on a missing config should point at init")
	}
}

func TestProfileEditFlags(t *testing.T) {
	e := newCLIEnv(t, manualConfig)
	if _, err := e.run(t, "", "profile", "edit", "spouse",
		"--date-of-birth", "1990-04-23",
		"--other-names", "Johnny Doe, J. Doe",
		"--other-emails", "old@example.org, older@example.org",
		"--previous-addresses", "1 Old St, Riga; 2 Older St, Tartu",
		"--other-phones", "+37120000000"); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(e.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	p, _ := cfg.GetProfile("spouse")
	if p.DateOfBirth != "1990-04-23" || strings.Join(p.NameVariants, "|") != "Johnny Doe|J. Doe" ||
		strings.Join(p.AdditionalEmails, "|") != "old@example.org|older@example.org" ||
		strings.Join(p.PreviousAddresses, "|") != "1 Old St, Riga|2 Older St, Tartu" ||
		strings.Join(p.AdditionalPhones, "|") != "+37120000000" {
		t.Errorf("spouse after edit: %+v", p.Profile)
	}
	if p.FirstName != "John" || p.Email != "john@example.com" {
		t.Errorf("untouched fields changed: %+v", p.Profile)
	}
	if d, _ := cfg.GetProfile("default"); d.DateOfBirth != "" {
		t.Error("another profile was edited")
	}

	// one flag changes one field, an empty value clears it
	if _, err := e.run(t, "", "profile", "edit", "spouse", "--other-names", ""); err != nil {
		t.Fatal(err)
	}
	cfg, _ = config.Load(e.cfgPath)
	if p, _ = cfg.GetProfile("spouse"); len(p.NameVariants) != 0 || p.DateOfBirth != "1990-04-23" {
		t.Errorf("clear one field: %+v", p.Profile)
	}

	for _, args := range [][]string{
		{"--date-of-birth", "next year"},
		{"--other-emails", "not-an-address"},
		{"--other-phones", "call me"},
	} {
		if _, err := e.run(t, "", append([]string{"profile", "edit", "spouse"}, args...)...); err == nil {
			t.Errorf("%v accepted", args)
		}
	}
}
