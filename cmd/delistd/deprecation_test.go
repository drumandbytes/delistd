// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/drumandbytes/delistd/internal/deprecate"
)

// stderrOfList runs `--config <dir>/config.yaml brokers list args` and returns stderr.
func stderrOfList(t *testing.T, dir string, args ...string) string {
	t.Helper()
	deprecate.Reset()
	oldErr, oldOut := os.Stderr, os.Stdout
	r, w, _ := os.Pipe()
	null, _ := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	os.Stderr, os.Stdout = w, null
	root := newRootCmd()
	root.SetArgs(append([]string{"--config", filepath.Join(dir, "config.yaml"), "brokers", "list"}, args...))
	root.SetOut(io.Discard)
	root.SetErr(w)
	_ = root.Execute()
	os.Stderr, os.Stdout = oldErr, oldOut
	_ = w.Close()
	_ = null.Close()
	out, _ := io.ReadAll(r)
	return string(out)
}
