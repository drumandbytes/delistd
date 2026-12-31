// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package datadir resolves where Delistd keeps config.yaml, history.db and
// friends.
package datadir

import (
	"os"
	"path/filepath"
)

// Of returns ~/.delistd.
func Of(home string) string { return filepath.Join(home, ".delistd") }

// Unmoved returns ~/.eraser when it still holds a config or history and
// ~/.delistd holds neither, else "". Delistd up to 3.x read that directory;
// starting empty instead would forget what was sent and mail everyone again.
func Unmoved(home string) string {
	if old := filepath.Join(home, ".eraser"); has(old) && !has(Of(home)) {
		return old
	}
	return ""
}

func has(dir string) bool {
	for _, f := range []string{"config.yaml", "history.db"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
			return true
		}
	}
	return false
}
