// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import "testing"

func TestLocalPath(t *testing.T) {
	for in, want := range map[string]string{
		"/":             "/",
		"/accounts?x=1": "/accounts?x=1",
		"":              "",
		"//evil.com":    "",
		`/\evil.com`:    "",
		`/a\b`:          "",
		"https://evil":  "",
		"evil.com":      "",
		"/%0d/x":        "/%0d/x",
		"/\t/evil.com":  "",
	} {
		if got := localPath(in); got != want {
			t.Errorf("localPath(%q) = %q, want %q", in, got, want)
		}
	}
}
