// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"strings"
	"testing"
)

func TestLoadWarnsAboutUnsavedAnd1xMigration(t *testing.T) {
	old1x := "profile:\n  first_name: A\n  last_name: B\n  email: a@b.co\n  country: DE\n"
	p := writeCfg(t, old1x)
	out := stderrOf(t, func() { _, _ = Load(p) })
	if !strings.Contains(out, "Upgraded") || !strings.Contains(out, "stops converting 1.x") {
		t.Errorf("migrated load should warn:\n%s", out)
	}
	if out := stderrOf(t, func() { _, _ = Load(p) }); strings.Contains(out, "1.x") {
		t.Errorf("current config must not warn:\n%s", out)
	}
	// read-only load (no password decrypt) leaves the file 1.x
	p = writeCfg(t, old1x)
	if out := stderrOf(t, func() { _, _ = LoadWithoutPasswords(p) }); !strings.Contains(out, "still in the 1.x format") {
		t.Errorf("unsaved 1.x should warn:\n%s", out)
	}
	if out := stderrOf(t, func() { _, _ = Load(writeCfg(t, depProfile)) }); strings.Contains(out, "1.x") {
		t.Errorf("current config must not warn:\n%s", out)
	}
}
