// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

// The seeded config must be in the current format: a 1.x one is converted (and
// backed up) on load, which 4.0 stops doing.
func TestSeedConfigNeedsNoConversion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path + ".1x.bak"); !os.IsNotExist(err) {
		t.Errorf("loading the seeded config converted it from 1.x (%v)", err)
	}
}
