// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/url"
	"strings"
	"testing"
)

// FuzzLocalPath is the open-redirect guard: whatever comes in, a non-empty result
// must stay on this site even after a browser strips tabs and newlines and treats
// a backslash as a slash.
func FuzzLocalPath(f *testing.F) {
	for _, s := range []string{"/", "/accounts?x=1", "//evil.com", "/\\evil.com", "/\t/evil.com", "/\n/evil.com", "///evil.com", "/..//evil.com", "https://evil.com", "javascript:alert(1)", "/%2f/evil.com", "/%5cevil.com"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got := localPath(s)
		if got == "" {
			return
		}
		seen := strings.NewReplacer("\t", "", "\r", "", "\n", "", "\\", "/").Replace(got)
		if !strings.HasPrefix(seen, "/") || strings.HasPrefix(seen, "//") {
			t.Fatalf("localPath(%q) = %q leaves the site after browser normalisation", s, got)
		}
		if u, err := url.Parse(seen); err != nil || u.Host != "" || u.Scheme != "" {
			t.Fatalf("localPath(%q) = %q has a host or scheme", s, got)
		}
	})
}
