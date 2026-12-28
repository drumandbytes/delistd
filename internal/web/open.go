// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"os"
	"os/exec"
	"runtime"
)

// noBrowserEnv stops serve opening a browser. Scripts that run it with a throwaway
// HOME must set it: a browser started from there inherits that HOME, cannot find its
// Keychain key on macOS and can lose every login in the real profile.
const noBrowserEnv = "DELISTD_NO_BROWSER"

// OpenBrowser opens url in the default browser. Tests replace it.
//
//nolint:gosec // fixed opener per OS; the URL is our own listen address
var OpenBrowser = func(url string) {
	if name, args := browserCommand(runtime.GOOS, url); name != "" {
		_ = exec.Command(name, args...).Start()
	}
}

// browserCommand is the command line that opens url on goos, or "" where
// there is none or noBrowserEnv is set.
func browserCommand(goos, url string) (string, []string) {
	if os.Getenv(noBrowserEnv) != "" {
		return "", nil
	}
	switch goos {
	case "darwin":
		return "open", []string{url}
	case "linux":
		return "xdg-open", []string{url}
	case "windows":
		return "cmd", []string{"/c", "start", url}
	}
	return "", nil
}
