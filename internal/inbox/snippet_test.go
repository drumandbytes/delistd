// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import "testing"

func TestSnippet(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		n          int
		want       string
	}{
		{"short body kept", "hello world", 20, "hello world"},
		{"whitespace and newlines collapse", "  a \n\n b\t\tc  ", 20, "a b c"},
		{"exactly n is not truncated", "abcde", 5, "abcde"},
		{"longer is cut with an ellipsis", "abcdefgh", 5, "abcde…"},
		{"cuts on runes, not bytes", "äöüßéèêë", 3, "äöü…"},
		{"empty", "  \n ", 10, ""},
		{"zero limit", "abc", 0, "…"},
	} {
		if got := Snippet(Email{Body: tc.body}, tc.n); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
