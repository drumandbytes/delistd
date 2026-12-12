// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package i18n

import "testing"

func TestFillDoesNotReexpandValues(t *testing.T) {
	got := fill("see {} and {}", []string{"http://x/{}/y", "second"})
	if want := "see http://x/{}/y and second"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := fill("only {}", []string{"a", "b"}); got != "only a" {
		t.Errorf("surplus values: %q", got)
	}
}
