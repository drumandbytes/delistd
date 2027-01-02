// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// yamlLeaves lists the dotted yaml path of every setting in Config. A slice of
// structs (profiles) counts as one leaf.
func yamlLeaves(t reflect.Type, prefix string, out *[]string) {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")
		if name == "" || name == "-" {
			continue
		}
		path := prefix + name
		if f.Type.Kind() == reflect.Struct {
			yamlLeaves(f.Type, path+".", out)
			continue
		}
		*out = append(*out, path)
	}
}

// A config.yaml key that is neither editable through `delistd config` nor on
// the exempt list fails here, so new settings can't ship from one surface only.
func TestEveryConfigKeyIsRegisteredOrExempt(t *testing.T) {
	var leaves []string
	yamlLeaves(reflect.TypeOf(Config{}), "", &leaves)
	known := map[string]bool{}
	for _, k := range Keys {
		if known[k.Name] {
			t.Errorf("key %s is registered twice", k.Name)
		}
		known[k.Name] = true
	}
	for _, e := range exemptKeys {
		if known[e] {
			t.Errorf("%s is both registered and exempt", e)
		}
		known[e] = true
	}
	for _, l := range leaves {
		if !known[l] {
			t.Errorf("config.yaml key %s is not in Keys or exemptKeys (keys.go): add it so the CLI can edit it, or exempt it with a reason", l)
		}
	}
	for name := range known {
		if !slices.Contains(leaves, name) {
			t.Errorf("%s is registered or exempt but is not a config.yaml key", name)
		}
	}
}

func TestKeysSetAndGet(t *testing.T) {
	own := filepath.Join(t.TempDir(), "brokers.yaml")
	if err := os.WriteFile(own, []byte("brokers: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	samples := map[string][2]string{ // key: value to set, value read back
		"options.template":             {"ccpa", "ccpa"},
		"options.custom_template":      {"Subject: x\r\n\r\nHi {{.FullName}}", "Subject: x\n\nHi {{.FullName}}"},
		"options.send_mode":            {"Manual", "manual"},
		"options.dry_run":              {"yes", "true"},
		"options.rate_limit_ms":        {"1500", "1500"},
		"options.daily_send_limit":     {"100", "100"},
		"options.resend_after_days":    {"90", "90"},
		"options.broker_list":          {"verified", "verified"},
		"options.broker_file":          {own, own},
		"options.regions":              {"EU, global", "eu,global"},
		"options.excluded_brokers":     {"Acme, Foo Bar", "Acme,Foo Bar"},
		"options.excluded_categories":  {" Requires-ID,, foo", "requires-id,foo"},
		"pipeline.browser_headless":    {"false", "false"},
		"pipeline.browser_timeout_sec": {"45", "45"},
		"schedule.enabled":             {"on", "true"},
		"schedule.interval_hours":      {"12", "12"},
		"email.from":                   {"me@example.org", "me@example.org"},
		"email.smtp.host":              {"smtp.example.org", "smtp.example.org"},
		"email.smtp.port":              {"587", "587"},
		"email.smtp.username":          {"me", "me"},
		"email.smtp.use_tls":           {"false", "false"},
		"inbox.enabled":                {"true", "true"},
		"inbox.provider":               {"gmail", "gmail"},
		"inbox.server":                 {"imap.example.org", "imap.example.org"},
		"inbox.port":                   {"993", "993"},
		"inbox.email":                  {"me@example.org", "me@example.org"},
		"inbox.folder":                 {"Brokers", "Brokers"},
		"inbox.auto_archive":           {"true", "true"},
		"inbox.archive_folder":         {"Done", "Done"},
		"inbox.auth_server_id":         {"mx.example.org", "mx.example.org"},
		"inbox.account_replies":        {"Label", "label"},
		"options.no_local_law":         {"true", "true"},
		"options.minimal_details":      {"true", "true"},
		"options.followup":             {"true", "true"},
		"options.ai_providers":         {"true", "true"},
		"options.b2b":                  {"true", "true"},
		"options.bcc_self":             {"true", "true"},
		"options.update_notice":        {"true", "true"},
		"options.english_copy":         {"Complaint, removal", "removal,complaint"},
		"social.enabled":               {"no", "false"},
		"social.categories":            {"Dating, shopping", "dating,shopping"},
		"social.email":                 {"on", "true"},
	}
	cfg := &Config{Inbox: InboxConfig{Email: "me@example.org", Server: "imap.example.org"}}
	for _, k := range Keys {
		s, ok := samples[k.Name]
		if !ok {
			t.Errorf("no sample value for %s: add one to TestKeysSetAndGet", k.Name)
			continue
		}
		if err := k.Set(cfg, s[0]); err != nil {
			t.Errorf("%s: Set(%q): %v", k.Name, s[0], err)
			continue
		}
		if got := k.Get(cfg); got != s[1] {
			t.Errorf("%s: Get = %q, want %q", k.Name, got, s[1])
		}
	}
}

func TestKeysRejectBadValues(t *testing.T) {
	cfg := &Config{}
	for name, bad := range map[string]string{
		"options.template":          "nope",
		"options.send_mode":         "fax",
		"options.broker_list":       "all",
		"options.rate_limit_ms":     "-1",
		"options.daily_send_limit":  "0",
		"options.resend_after_days": "-1",
		"options.regions":           "mars",
		"options.english_copy":      "removal, letters",
		"options.broker_file":       "/no/such/file.yaml",
		"pipeline.browser_headless": "maybe",
		"email.from":                "not an address",
		"inbox.provider":            "nosuchprovider",
		"inbox.folder":              "INBOX\r\nA1 DELETE",
		"email.smtp.port":           "http",
	} {
		k, _ := LookupKey(name)
		if err := k.Set(cfg, bad); err == nil {
			t.Errorf("%s accepted %q", name, bad)
		}
	}
	// custom needs text; inbox needs an account first; failures leave the config alone
	tpl, _ := LookupKey("options.template")
	if err := tpl.Set(cfg, "custom"); err == nil || cfg.Options.Template != "" {
		t.Errorf("custom without text: err=%v template=%q", err, cfg.Options.Template)
	}
	on, _ := LookupKey("inbox.enabled")
	if err := on.Set(cfg, "true"); err == nil || cfg.Inbox.Enabled {
		t.Errorf("enabling an empty inbox: err=%v enabled=%v", err, cfg.Inbox.Enabled)
	}
}

func TestDefaultGate(t *testing.T) {
	var nilCfg *Config
	on := &Config{Options: Options{AIProviders: true}}
	for _, tc := range []struct {
		name      string
		c         *Config
		cats, ids []string
		want      string
	}{
		{"no config", nilCfg, nil, nil, "ai-provider,b2b,device-id-only"},
		{"other category", &Config{}, []string{"marketing"}, nil, "ai-provider,b2b,device-id-only"},
		{"asked for ai", &Config{}, []string{"People-Search", "AI-Provider"}, nil, "b2b,device-id-only"},
		{"asked for device ids", &Config{}, []string{"Device-ID-Only"}, nil, "ai-provider,b2b"},
		{"explicit id", &Config{}, nil, []string{"openai"}, ""},
		{"opted in to ai", on, nil, nil, "b2b,device-id-only"},
		{"asked for b2b", &Config{}, []string{"B2B"}, nil, "ai-provider,device-id-only"},
		{"opted in to b2b", &Config{Options: Options{B2B: true}}, nil, nil, "ai-provider,device-id-only"},
	} {
		if got := strings.Join(tc.c.DefaultGate(tc.cats, tc.ids), ","); got != tc.want {
			t.Errorf("%s: gate = %q, want %q", tc.name, got, tc.want)
		}
	}
	excl := &Config{Options: Options{ExcludedCategories: []string{"requires-id"}}}
	if got := strings.Join(excl.SkippedCategories(nil, nil), ","); got != "requires-id,ai-provider,b2b,device-id-only" {
		t.Errorf("SkippedCategories = %q", got)
	}
}

func TestSkippedCategoriesNilConfig(t *testing.T) {
	var c *Config
	if got := c.SkippedCategories(nil, nil); strings.Join(got, ",") != "ai-provider,b2b,device-id-only" {
		t.Errorf("nil config skips %v, want just the default gate", got)
	}
}
