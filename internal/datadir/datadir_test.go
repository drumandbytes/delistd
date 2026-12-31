// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package datadir

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUnmoved(t *testing.T) {
	home := t.TempDir()
	old, next := filepath.Join(home, ".eraser"), filepath.Join(home, ".delistd")
	check := func(when, want string) {
		t.Helper()
		if got := Unmoved(home); got != want {
			t.Errorf("%s: Unmoved = %q, want %q", when, got, want)
		}
		if got := Of(home); got != next {
			t.Errorf("%s: Of = %q", when, got)
		}
	}
	touch := func(p string) {
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	check("fresh home", "")
	for _, d := range []string{old, next} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	check("both empty", "")
	touch(filepath.Join(old, "history.db"))
	check("only the old one in use", old)
	touch(filepath.Join(next, "config.yaml"))
	check("both in use", "")
}
