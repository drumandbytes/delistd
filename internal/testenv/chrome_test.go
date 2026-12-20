// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package testenv

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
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
	// Windows runners ship Chrome under Program Files; point every root at an empty dir.
	for _, k := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
		t.Setenv(k, t.TempDir())
	}
	if runtime.GOOS == "darwin" {
		if _, err := os.Stat("/Applications/Google Chrome.app"); err == nil {
			t.Skip("Chrome is installed in /Applications")
		}
	}
	if got := ChromePath(); got != "" {
		t.Errorf("ChromePath() = %q, want none", got)
	}
}

func TestCandidatePatterns(t *testing.T) {
	env := map[string]string{
		"ProgramFiles":      `C:\Program Files`,
		"ProgramFiles(x86)": `C:\Program Files (x86)`,
		"LocalAppData":      `C:\Users\u\AppData\Local`,
	}
	get := func(k string) string { return env[k] }
	win := candidatePatterns("windows", `C:\Users\u`, get)
	for _, root := range []string{env["ProgramFiles"], env["ProgramFiles(x86)"], env["LocalAppData"]} {
		for _, rel := range [][]string{{"Google", "Chrome", "Application", "chrome.exe"}, {"Microsoft", "Edge", "Application", "msedge.exe"}} {
			want := filepath.Join(append([]string{root}, rel...)...)
			if !slices.Contains(win, want) {
				t.Errorf("windows candidates lack %s", want)
			}
		}
	}
	if len(candidatePatterns("windows", "", func(string) string { return "" })) != 0 {
		t.Error("windows candidates built from empty environment variables")
	}
	if got := candidatePatterns("darwin", "/h", get); len(got) != 3 || got[0] != "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" {
		t.Errorf("darwin candidates = %v", got)
	}
	if got := candidatePatterns("linux", "/h", get); len(got) != 1 {
		t.Errorf("linux candidates = %v", got)
	}
	if candidatePatterns("plan9", "/h", get) != nil {
		t.Error("unknown OS should have no candidates")
	}
}
