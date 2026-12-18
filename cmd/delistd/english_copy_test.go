// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"strings"
	"testing"
)

const germanBrokersYAML = `brokers:
  - id: acme-de
    name: Acme DE
    email: privacy@acme.example
    website: https://acme.example
    category: marketing
    region: eu
    language: de
`

func TestDraftEnglishCopy(t *testing.T) {
	draft := func(extra string) string {
		e := newCLIEnv(t, manualConfig+extra)
		if err := os.WriteFile(e.brokersPath, []byte(germanBrokersYAML), 0o600); err != nil {
			t.Fatal(err)
		}
		out, err := e.run(t, "", "--profile", "default", "draft", "acme-de")
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	both := draft("") // the key is absent: default is removal and follow-up
	mustContain(t, both, "Sehr geehrtes", "English version", "Dear Acme DE privacy team")
	if !strings.Contains(both, " / GDPR Data Erasure Request") {
		t.Errorf("subject lacks the English half:\n%s", both)
	}
	off := draft("  english_copy: []\n")
	if strings.Contains(off, "English version") {
		t.Errorf("explicit empty list still added the copy:\n%s", off)
	}
	if strings.Contains(draft("  english_copy: [complaint]\n"), "English version") {
		t.Error("a list without removal must not add the copy to a removal letter")
	}
}
