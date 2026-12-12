// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package spdx fails when a source file is missing its copyright and licence line.
package spdx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var covered = map[string]bool{".go": true, ".js": true, ".mjs": true, ".css": true, ".sh": true, ".html": true}

func skipped(f string) bool {
	return strings.HasPrefix(f, "site/content/") || strings.HasPrefix(f, "docs/") ||
		strings.Contains(f, "/testdata/") || strings.HasSuffix(f, "htmx.min.js") // third-party, own licence
}

func TestEverySourceFileNamesItsLicence(t *testing.T) {
	root, _ := filepath.Abs("../..")
	out, err := exec.Command("git", "-C", root, "ls-files").Output() //nolint:gosec // fixed git command; the whole repo, not just this directory
	if err != nil {
		t.Skip("not a git checkout")
	}
	var missing []string
	for _, f := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if !covered[filepath.Ext(f)] || skipped(f) {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			continue // deleted but still indexed
		}
		head := string(b)
		if len(head) > 400 {
			head = head[:400]
		}
		if !strings.Contains(head, "SPDX-License-Identifier: MIT") || !strings.Contains(head, "Copyright the Delistd contributors") {
			missing = append(missing, f)
		}
	}
	if len(missing) > 0 {
		t.Errorf("add a Copyright and SPDX-License-Identifier header to:\n  %s", strings.Join(missing, "\n  "))
	}
}
