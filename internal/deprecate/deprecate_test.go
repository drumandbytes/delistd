// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package deprecate

import (
	"bytes"
	"testing"
)

func TestGlobalWithOthers(t *testing.T) {
	for _, tc := range []struct {
		in   []string
		want bool
	}{
		{nil, false},
		{[]string{"global"}, false},
		{[]string{"eu", "us"}, false},
		{[]string{"eu", "global"}, true},
		{[]string{" Global ", "US"}, true},
		{[]string{"global", ""}, false},
	} {
		if got := GlobalWithOthers(tc.in); got != tc.want {
			t.Errorf("GlobalWithOthers(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestWarnOncePerKey(t *testing.T) {
	Reset()
	var b bytes.Buffer
	if !Warn(&b, "k", "hello") || Warn(&b, "k", "hello") {
		t.Fatal("same key must print once")
	}
	if !Warn(&b, "other", "x") {
		t.Fatal("a different key prints")
	}
	if b.String() != "NOTE: hello\nNOTE: x\n" {
		t.Errorf("output = %q", b.String())
	}
}
