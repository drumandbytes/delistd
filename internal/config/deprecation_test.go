// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"io"
	"os"
	"testing"

	"github.com/drumandbytes/delistd/internal/deprecate"
)

// stderrOf runs f and returns what it wrote to os.Stderr.
func stderrOf(t *testing.T, f func()) string {
	t.Helper()
	deprecate.Reset()
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	f()
	os.Stderr = old
	_ = w.Close()
	out, _ := io.ReadAll(r)
	return string(out)
}

const depProfile = "profiles:\n  - id: default\n    first_name: A\n    last_name: B\n    email: a@b.co\n    country: DE\n"
