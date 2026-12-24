// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	seen := map[string]reviewed{
		"same":    {ID: 1, Email: true},
		"gained":  {ID: 2},
		"lost":    {ID: 3, Email: true},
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
