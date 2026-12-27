// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
)

// The demo config must be in the current format: a 1.x one is converted (and
// backed up) on load, which 4.0 stops doing.
func TestSeedConfigNeedsNoConversion(t *testing.T) {
	dir := t.TempDir()
	if err := seed(dir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.yaml")
	if _, err := config.Load(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path + ".1x.bak"); !os.IsNotExist(err) {
		t.Errorf("loading the seeded config converted it from 1.x (%v)", err)
	}
}
