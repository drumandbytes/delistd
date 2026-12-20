// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package deprecate prints the notices about what Delistd 4.0 removes. Each is
// shown only when it applies to the user's own setup, at most once per process.
package deprecate

import (
	"fmt"
	"io"
	"strings"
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

// GlobalWithOthers reports a region list that has "global" next to another
// region: [global] alone or a list without it is fine.
func GlobalWithOthers(regions []string) bool {
	hasGlobal, others := false, false
	for _, r := range regions {
		if strings.EqualFold(strings.TrimSpace(r), "global") {
			hasGlobal = true
		} else if strings.TrimSpace(r) != "" {
			others = true
		}
	}
	return hasGlobal && others
}

// CheckRegions warns once when regions mixes "global" with others.
func CheckRegions(w io.Writer, regions []string) {
	if GlobalWithOthers(regions) {
		Warn(w, "global-regions", GlobalRegions)
	}
}

const (
	// GlobalRegions is for a region list that mixes "global" with others.
	GlobalRegions = "The region list (options.regions or --region) has \"global\" together with other regions. Today that reaches every broker; in Delistd 4.0 \"global\" stops matching every broker, so [eu, global] will behave like [eu]. Remove \"global\" if you meant only EU. Global brokers are already included for any region set."
	// LegacyDataDir is for a data directory still named ~/.eraser.
	LegacyDataDir = "Your data is in ~/.eraser. Delistd 4.0 only looks in ~/.delistd, so move it before upgrading: mv ~/.eraser ~/.delistd"
	// LegacyKey is for a password that could not be re-sealed under the current key.
	LegacyKey = "A stored mail password is still sealed with the old Eraser key and could not be re-saved (config read-only, locked or passphrase-protected). Delistd 4.0 can no longer read it: re-enter the password with `delistd init` or in Settings."
	// Config1x is for a 1.x config file that was converted on this load.
	Config1x = "Delistd 4.0 stops converting 1.x config files. This one is converted now; open any other 1.x copy (a backup or another machine) with this version first."
	// Config1xUnsaved is for a 1.x config that is converted in memory only.
	Config1xUnsaved = "This config file is still in the 1.x format. Delistd 4.0 stops converting it; this version rewrites it the next time a command that sends mail loads it."
)
