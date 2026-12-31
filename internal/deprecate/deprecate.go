// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package deprecate prints the notices about what Delistd 4.0 removes. Each is
// shown only when it applies to the user's own setup, at most once per process.
package deprecate

import (
	"fmt"
	"io"
	"sync"
)

var (
	mu   sync.Mutex
	seen = map[string]bool{}
)

// Warn writes "NOTE: msg" to w the first time key is seen in this process.
func Warn(w io.Writer, key, msg string) {
	mu.Lock()
	defer mu.Unlock()
	if seen[key] {
		return
	}
	seen[key] = true
	_, _ = fmt.Fprintln(w, "NOTE:", msg)
}

// Reset forgets what was printed (tests).
func Reset() {
	mu.Lock()
	defer mu.Unlock()
	clear(seen)
}

const (
	// LegacyDataDir: data directory still named ~/.eraser.
	LegacyDataDir = "Your data is in ~/.eraser. Delistd 4.0 only looks in ~/.delistd, so move it before upgrading: mv ~/.eraser ~/.delistd"
	// LegacyKey: password that could not be re-sealed under the current key.
	LegacyKey = "A stored mail password is still sealed with the old Eraser key and could not be re-saved (config read-only, locked or passphrase-protected). Delistd 4.0 can no longer read it: re-enter the password with `delistd init` or in Settings."
	// Config1x: 1.x config file converted on this load.
	Config1x = "Delistd 4.0 stops converting 1.x config files. This one is converted now; open any other 1.x copy (a backup or another machine) with this version first."
	// Config1xUnsaved: 1.x config converted in memory only.
	Config1xUnsaved = "This config file is still in the 1.x format. Delistd 4.0 stops converting it; this version rewrites it the next time a command that sends mail loads it."
)
