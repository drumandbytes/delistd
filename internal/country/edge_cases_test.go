// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package country

import "testing"

func TestDisplayIn(t *testing.T) {
	for _, tc := range []struct{ in, lang, want string }{
		{"DE", "de", "Deutschland"},
		{"de", "fr", "Allemagne"},
		{"Germany", "de", "Deutschland"},
		{"LV", "en", "Latvia"},
		{"DE", "not a language", "Germany"}, // unparsable language falls back to English
		{"DE", "", "Germany"},
		{"  Atlantis ", "de", "Atlantis"}, // unresolved input passes through trimmed
	} {
		if got := DisplayIn(tc.in, tc.lang); got != tc.want {
			t.Errorf("DisplayIn(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
		}
	}
}
