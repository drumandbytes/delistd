// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package schedule runs Delistd's send + inbox cycle unattended: the OS
// scheduler (launchd, systemd) when installed, otherwise an in-process loop.
// All modes share one lock so two cycles never overlap.
package schedule

import (
	"path/filepath"

	"github.com/drumandbytes/delistd/internal/fsutil"
)

// TryLock takes the cycle lock in dir (the config directory). ok is false
// when another cycle holds it. The OS releases the lock if the process
// dies, so there are no stale lock files to clean up.
func TryLock(dir string) (release func(), ok bool, err error) {
	return fsutil.TryLock(filepath.Join(dir, "auto.lock"))
}
