// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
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

func TestWarnsOnlyWhenGlobalRegionApplies(t *testing.T) {
	current := t.TempDir()
	if out := stderrOfList(t, current, "--region", "eu", "--region", "global"); !strings.Contains(out, "Delistd 4.0") {
		t.Errorf("--region eu,global should warn:\n%s", out)
	}
	if out := stderrOfList(t, current, "--region", "eu"); out != "" {
		t.Errorf("--region eu must be silent:\n%s", out)
	}
	if out := stderrOfList(t, current, "--region", "global"); out != "" {
		t.Errorf("--region global alone must be silent:\n%s", out)
	}
}
