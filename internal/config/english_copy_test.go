// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestEnglishCopyIsOffByDefault(t *testing.T) {
	var o Options
	for _, k := range EnglishCopyKinds {
		if o.EnglishCopyFor(k) {
			t.Errorf("%s is on without being listed", k)
		}
	}
	o.EnglishCopy = []string{CopyComplaint}
	if !o.EnglishCopyFor(CopyComplaint) || o.EnglishCopyFor(CopyRemoval) {
		t.Error("only the listed kind may be on")
	}
}

func TestEnglishCopyKeyAndValidate(t *testing.T) {
	k, ok := LookupKey("options.english_copy")
	if !ok {
		t.Fatal("key missing")
	}
	c := &Config{}
	if got := k.Get(c); got != "" {
		t.Errorf("default Get = %q", got)
	}
	if err := k.Set(c, "Complaint, removal, removal"); err != nil || k.Get(c) != "removal,complaint" {
		t.Errorf("Set: %v %q", err, k.Get(c))
	}
	for _, off := range []string{"none", ""} {
		if err := k.Set(c, off); err != nil || len(c.Options.EnglishCopy) != 0 {
			t.Errorf("%q must turn it off: %v %#v", off, err, c.Options.EnglishCopy)
		}
	}
	if err := k.Set(c, "removal, nope"); err == nil || !strings.Contains(err.Error(), `"nope"`) {
		t.Errorf("unknown kind: %v", err)
	}
	c.Options.EnglishCopy = []string{"removal", "bogus"}
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "options.english_copy") {
		t.Errorf("Validate: %v", err)
	}
}

func TestEnglishCopySurvivesSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := Save(path, &Config{Options: Options{Template: "gdpr", EnglishCopy: []string{"removal", "complaint"}}}); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Options.EnglishCopyFor("removal") || !cfg.Options.EnglishCopyFor("complaint") || cfg.Options.EnglishCopyFor("followup") {
		t.Errorf("got %#v", cfg.Options.EnglishCopy)
	}
}
