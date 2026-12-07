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
