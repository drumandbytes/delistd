// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadCPATemplateOption(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	raw := `profiles:
  - id: default
    first_name: Alex
    last_name: Rivera
    email: alex@example.com
    state: CO
    country: US
options:
  template: cpa
  send_mode: manual
`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadWithoutPasswords(path)
	if err != nil {
		t.Fatalf("LoadWithoutPasswords: %v", err)
	}
	if cfg.Options.Template != "cpa" {
		t.Errorf("Template = %q, want %q", cfg.Options.Template, "cpa")
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Validate() failed for cpa config: %v", err)
	}
}
