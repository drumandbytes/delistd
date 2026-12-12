// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package fsutil

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLockReportsAnUnopenableLockFile(t *testing.T) {
	bad := filepath.Join(t.TempDir(), "missing-dir", "x.lock")
	if release, ok, err := TryLock(bad); err == nil || ok || release != nil {
		t.Errorf("TryLock in a missing directory: ok=%v err=%v", ok, err)
	}
	if release, err := Lock(bad, time.Second); err == nil || release != nil {
		t.Errorf("Lock in a missing directory: err=%v", err)
	}
}

func TestTryLockIsExclusiveUntilReleased(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	release, ok, err := TryLock(path)
	if err != nil || !ok {
		t.Fatalf("first TryLock: ok=%v err=%v", ok, err)
	}
	if r2, ok, err := TryLock(path); err != nil || ok || r2 != nil {
		t.Fatalf("second TryLock while held: ok=%v err=%v", ok, err)
	}
	release()
	release3, ok, err := TryLock(path)
	if err != nil || !ok {
		t.Fatalf("TryLock after release: ok=%v err=%v", ok, err)
	}
	release3()
}
