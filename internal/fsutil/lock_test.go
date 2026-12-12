// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package fsutil

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLockWaitsThenTimesOut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	release, ok, err := TryLock(path)
	if err != nil || !ok {
		t.Fatalf("TryLock: ok=%v err=%v", ok, err)
	}
	if _, err := Lock(path, 50*time.Millisecond); err == nil {
		t.Fatal("Lock succeeded while the lock was held")
	}
	time.AfterFunc(50*time.Millisecond, release)
	release2, err := Lock(path, 5*time.Second)
	if err != nil {
		t.Fatalf("Lock after the holder let go: %v", err)
	}
	release2()
}
