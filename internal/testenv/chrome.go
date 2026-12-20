// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package testenv

import (
	"cmp"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
)

// ChromePath finds a Chrome or Chromium for the browser tests: $DELISTD_TEST_CHROME,
// then one on PATH or in the usual macOS app folders, then a Playwright download
// (`npx playwright install chromium`). It returns "" when there is none.
func ChromePath() string {
	if p := os.Getenv("DELISTD_TEST_CHROME"); p != "" {
		return p
	}
	for _, name := range []string{"google-chrome", "chromium", "chromium-browser"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	var patterns []string
	switch runtime.GOOS {
	case "darwin":
		patterns = []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
			filepath.Join(home, "Library/Caches/ms-playwright/chromium-*/chrome-mac*/*.app/Contents/MacOS/*"),
		}
	case "linux":
		patterns = []string{filepath.Join(home, ".cache/ms-playwright/chromium-*/chrome-linux*/chrome")}
	}
	for _, pat := range patterns {
		matches, _ := filepath.Glob(pat)
		slices.SortFunc(matches, func(a, b string) int { return cmp.Compare(b, a) }) // newest Playwright build first
		for _, m := range matches {
			if st, err := os.Stat(m); err == nil && !st.IsDir() {
				return m
			}
		}
	}
	return ""
}
