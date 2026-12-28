// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	seen := map[string]reviewed{
		"same":    {ID: 1, UserData: true},
		"gained":  {ID: 2},
		"lost":    {ID: 3, UserData: true},
		"deleted": {ID: 4},
		"gone":    {ID: 5},
	}
	vendors := map[string]vendor{
		"1": {DataDeclaration: []int{7}},
		"2": {DataDeclaration: []int{3, 7}},
		"3": {DataDeclaration: []int{5}},
		"4": {DeletedDate: "2026-12-01T00:00:00Z"},
	}
	emailed := map[string]bool{"same": true, "gained": false, "lost": true, "deleted": true}

	got := strings.Join(check(seen, vendors, emailed), "\n")
	for _, want := range []string{"`gained` (vendor 2): now declares", "`lost` (vendor 3): no longer declares", "`deleted` (vendor 4): removed", "`gone`: no longer in"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "`same`") {
		t.Errorf("unchanged vendor reported:\n%s", got)
	}
	if again := check(seen, vendors, emailed); len(again) != 0 {
		t.Errorf("second run reported %v", again)
	}
}

// A change that needs no action must leave the file alone, or the weekly
// workflow opens a PR with nothing to review.
func TestCheckKeepsUnreportedState(t *testing.T) {
	seen := map[string]reviewed{
		"lost-not-emailed": {ID: 1, UserData: true},
		"gained-emailed":   {ID: 2},
	}
	want := maps.Clone(seen)
	vendors := map[string]vendor{
		"1": {DataDeclaration: []int{3}},
		"2": {DataDeclaration: []int{7}},
	}
	emailed := map[string]bool{"lost-not-emailed": false, "gained-emailed": true}

	if got := check(seen, vendors, emailed); len(got) != 0 {
		t.Errorf("reported %v", got)
	}
	if !maps.Equal(seen, want) {
		t.Errorf("seen changed without a report: %v", seen)
	}
}

// The weekly workflow opens a PR whenever the tool rewrites the file.
func TestVendorsFileIsCanonical(t *testing.T) {
	raw, err := os.ReadFile("vendors.json")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]reviewed{}
	if err := json.Unmarshal(raw, &seen); err != nil {
		t.Fatal(err)
	}
	got, err := encode(seen)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, raw) {
		t.Error("vendors.json is not as the tool writes it: run go run ./scripts/iab-check")
	}
}
