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
// then one on PATH or in the usual macOS and Windows install folders (Edge counts: it
// is Chromium), then a Playwright download (`npx playwright install chromium`). It returns "" when there is none.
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
	patterns := candidatePatterns(runtime.GOOS, home, os.Getenv)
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

// candidatePatterns lists the glob patterns to try for goos, most preferred first.
func candidatePatterns(goos, home string, getenv func(string) string) []string {
	switch goos {
	case "darwin":
		return []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
			filepath.Join(home, "Library/Caches/ms-playwright/chromium-*/chrome-mac*/*.app/Contents/MacOS/*"),
		}
	case "linux":
		return []string{filepath.Join(home, ".cache/ms-playwright/chromium-*/chrome-linux*/chrome")}
	case "windows":
		var out []string
		for _, v := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
			root := getenv(v)
			if root == "" {
				continue
			}
			out = append(out,
				filepath.Join(root, "Google", "Chrome", "Application", "chrome.exe"),
				filepath.Join(root, "Chromium", "Application", "chrome.exe"),
				filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe"))
		}
		if root := getenv("LocalAppData"); root != "" {
			out = append(out, filepath.Join(root, "ms-playwright", "chromium-*", "chrome-win*", "chrome.exe"))
		}
		return out
	}
	return nil
}
