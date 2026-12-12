// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"strings"
	"testing"
)

// FuzzParse feeds Parse the kind of file a poisoned download could be.
func FuzzParse(f *testing.F) {
	f.Add([]byte("brokers:\n  - id: x\n    name: X\n    email: a@b.example\n"))
	f.Add([]byte("brokers: [{id: \"\", website: \"javascript:alert(1)\", opt_out_url: \"//evil\"}]"))
	f.Add([]byte("\x00\xff: [\n"))
	f.Fuzz(func(t *testing.T, raw []byte) {
		_, _ = Parse(raw)
	})
}

// FuzzIsValidEmail checks the property the mailto links rely on: an accepted
// address cannot add recipients, parameters or lines.
func FuzzIsValidEmail(f *testing.F) {
	for _, s := range []string{"a@b.example", "a@b.example,c@d.example", "a@b.example?bcc=x@y.example", "a@b.example\r\nBcc: x@y.example", "\"a b\"@c.example", "<a@b.example>"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		if isValidEmail(raw) && strings.ContainsAny(raw, ",;?&\r\n") {
			t.Fatalf("accepted %q", raw)
		}
	})
}

func TestIsValidEmailRejectsLineBreaks(t *testing.T) {
	for _, s := range []string{"a@b.example\r", "a@b.example\n", "a@b.example\r\n", "\ra@b.example"} {
		if isValidEmail(s) {
			t.Errorf("accepted %q", s)
		}
	}
	if !isValidEmail(" a@b.example ") {
		t.Error("surrounding spaces should still be tolerated")
	}
}
