// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package browser

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// A Chrome that launches but never answers must end in an error after one
// restart, not block the caller for good.
func TestStartGivesUpWhenChromeNeverAnswers(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell script as the browser binary")
	}
	script := filepath.Join(t.TempDir(), "chrome")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexec sleep 600\n"), 0o755); err != nil { //nolint:gosec // test fixture: a browser that never answers
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	cfg.Timeout = time.Second
	cfg.ExecutablePath = script
	b, err := New(cfg, testProfile(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	first := b.ctx

	began := time.Now()
	err = b.start()
	if !errors.Is(err, errStartTimeout) {
		t.Fatalf("start() = %v, want errStartTimeout", err)
	}
	if took := time.Since(began); took > 30*time.Second {
		t.Errorf("start() took %s; the wait must stay bounded", took)
	}
	if b.ctx == first {
		t.Error("the browser context was not replaced for the second attempt")
	}
}
