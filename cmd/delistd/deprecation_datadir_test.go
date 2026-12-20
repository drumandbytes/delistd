// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWarnsOnlyWhenEraserDirInUse(t *testing.T) {
	home := t.TempDir()
	legacy, current := filepath.Join(home, ".eraser"), filepath.Join(home, ".delistd")
	for _, d := range []string{legacy, current} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if out := stderrOfList(t, legacy); !strings.Contains(out, "~/.eraser") {
		t.Errorf("~/.eraser in use should warn:\n%s", out)
	}
	if out := stderrOfList(t, current); out != "" {
		t.Errorf("~/.delistd must be silent:\n%s", out)
	}
}
