// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestEnglishCopyDefaultAndExplicit(t *testing.T) {
	var o Options
	for kind, want := range map[string]bool{CopyRemoval: true, CopyFollowUp: true, CopyComplaint: false} {
		if got := o.EnglishCopyFor(kind); got != want {
			t.Errorf("default %s = %v, want %v", kind, got, want)
		}
	}
	o.EnglishCopy = KindList{}
	if o.EnglishCopyFor(CopyRemoval) || o.EnglishCopyFor(CopyFollowUp) {
		t.Error("explicit empty list must turn the copy off")
	}
	o.EnglishCopy = KindList{CopyComplaint}
	if !o.EnglishCopyFor(CopyComplaint) || o.EnglishCopyFor(CopyRemoval) {
		t.Error("explicit list must replace the default")
	}
}

// absent, empty and listed must survive a save and load as three different things.
func TestEnglishCopyYAMLRoundTrip(t *testing.T) {
	for in, wantNil := range map[string]bool{"template: gdpr\n": true, "english_copy: []\n": false, "english_copy: [removal]\n": false} {
		var o Options
		if err := yaml.Unmarshal([]byte(in), &o); err != nil {
			t.Fatal(err)
		}
		if (o.EnglishCopy == nil) != wantNil {
			t.Errorf("%q: nil = %v", in, o.EnglishCopy == nil)
		}
		out, err := yaml.Marshal(o)
		if err != nil {
			t.Fatal(err)
		}
		if has := strings.Contains(string(out), "english_copy"); has == wantNil {
			t.Errorf("%q marshalled to %q", in, out)
		}
		var back Options
		if err := yaml.Unmarshal(out, &back); err != nil {
			t.Fatal(err)
		}
		if (back.EnglishCopy == nil) != wantNil || len(back.EnglishCopy) != len(o.EnglishCopy) {
			t.Errorf("%q did not round-trip: %#v", in, back.EnglishCopy)
		}
	}
}

func TestEnglishCopyKeyAndValidate(t *testing.T) {
	k, ok := LookupKey("options.english_copy")
	if !ok {
		t.Fatal("key missing")
	}
	c := &Config{}
	if got := k.Get(c); got != "removal,followup" {
		t.Errorf("default Get = %q", got)
	}
	if err := k.Set(c, "none"); err != nil || c.Options.EnglishCopy == nil || len(c.Options.EnglishCopy) != 0 || k.Get(c) != "" {
		t.Errorf("none: %v %#v", err, c.Options.EnglishCopy)
	}
	if err := k.Set(c, ""); err != nil || c.Options.EnglishCopy != nil {
		t.Errorf("blank must reset to the default: %v %#v", err, c.Options.EnglishCopy)
	}
	if err := k.Set(c, "removal, nope"); err == nil || !strings.Contains(err.Error(), `"nope"`) {
		t.Errorf("unknown kind: %v", err)
	}
	c.Options.EnglishCopy = KindList{"removal", "bogus"}
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "options.english_copy") {
		t.Errorf("Validate: %v", err)
	}
}

func TestEnglishCopySavedConfigKeepsDefaultUnset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := Save(path, &Config{Options: Options{Template: "gdpr"}}); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Options.EnglishCopy != nil {
		t.Errorf("an unset key must stay unset, got %#v", cfg.Options.EnglishCopy)
	}
}
