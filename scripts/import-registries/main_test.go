// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
)

func TestGVLCandidates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gvl.json")
	raw := `{"vendorListVersion":1,"vendors":{
		"1":{"id":1,"name":"Devices Only","purposes":[3],"dataDeclaration":[1,3,10]},
		"2":{"id":2,"name":"Has Email","purposes":[3],"dataDeclaration":[3,7]},
		"3":{"id":3,"name":"Hashed Email","purposes":[4],"dataDeclaration":[5]}}}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	rows, err := readGVL(path, false)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]broker.Broker{}
	for _, r := range rows {
		r.email = "privacy@vendor.example" // as if filled from a registry
		b := candidate(r, "eu", "note")
		got[b.ID] = b
	}
	for _, id := range []string{"devices-only", "hashed-email"} {
		if b := got[id]; b.Email != "" || b.Category != broker.DeviceIDCategory {
			t.Errorf("%s: email %q, category %q", id, b.Email, b.Category)
		}
	}
	for _, id := range []string{"has-email"} {
		if b := got[id]; b.Email == "" || b.Category != "" {
			t.Errorf("%s: email %q, category %q", id, b.Email, b.Category)
		}
	}
}
