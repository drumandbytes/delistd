// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package testenv

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestChromePathPrefersTheEnvironmentVariable(t *testing.T) {
	t.Setenv("DELISTD_TEST_CHROME", "/somewhere/chrome")
	if got := ChromePath(); got != "/somewhere/chrome" {
		t.Errorf("ChromePath() = %q", got)
	}
}

func TestChromePathFindsAPlaywrightDownload(t *testing.T) {
	var rel string
	switch runtime.GOOS {
	case "darwin":
		rel = "Library/Caches/ms-playwright/chromium-1/chrome-mac-arm64/Chromium.app/Contents/MacOS/Chromium"
	case "linux":
		rel = ".cache/ms-playwright/chromium-1/chrome-linux/chrome"
	default:
		t.Skip("no Playwright lookup on this OS")
	}
	home := t.TempDir()
	SetHome(t, home)
	t.Setenv("DELISTD_TEST_CHROME", "")
	t.Setenv("PATH", "")
	full := filepath.Join(home, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte("#!/bin/sh\n"), 0o700); err != nil { //nolint:gosec // test fixture
		t.Fatal(err)
	}
	// A real /Applications install would win on a Mac that has one; the lookup order is what is tested.
	if got := ChromePath(); got == "" {
		t.Error("ChromePath() found nothing")
	}
}

func TestChromePathEmptyWhenThereIsNone(t *testing.T) {
	SetHome(t, t.TempDir())
	t.Setenv("DELISTD_TEST_CHROME", "")
	t.Setenv("PATH", "")
	if runtime.GOOS == "darwin" {
		if _, err := os.Stat("/Applications/Google Chrome.app"); err == nil {
			t.Skip("Chrome is installed in /Applications")
		}
	}
	if got := ChromePath(); got != "" {
		t.Errorf("ChromePath() = %q, want none", got)
	}
}
