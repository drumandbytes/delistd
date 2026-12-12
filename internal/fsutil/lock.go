// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package fsutil

import (
	"fmt"
	"os"
	"time"
)

// TryLock takes an exclusive lock on the file at path, creating it if needed.
// ok is false when someone else holds it. The lock belongs to the open file,
// not the process, so a second TryLock on the same path fails even in the
// same process; the OS drops it if the process dies, leaving nothing stale.
func TryLock(path string) (release func(), ok bool, err error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		return nil, false, fmt.Errorf("failed to open lock file: %w", err)
	}
	ok, err = tryLockFile(f)
	if err != nil || !ok {
		_ = f.Close()
		if err != nil {
			return nil, false, fmt.Errorf("failed to take lock: %w", err)
		}
		return nil, false, nil
	}
	// Closing the file releases the lock.
	return func() { _ = f.Close() }, true, nil
}

// Lock is TryLock that waits up to timeout for the holder to let go.
func Lock(path string, timeout time.Duration) (release func(), err error) {
	deadline := time.Now().Add(timeout)
	for {
		release, ok, err := TryLock(path)
		if err != nil {
			return nil, err
		}
		if ok {
			return release, nil
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("timed out after %s waiting for %s (another delistd process holds it)", timeout, path)
		}
		// polling keeps one non-blocking primitive per platform and a wait that can't hang
		time.Sleep(20 * time.Millisecond)
	}
}
