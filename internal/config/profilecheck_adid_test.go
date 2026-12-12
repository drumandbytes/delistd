// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package config

import (
	"testing"
	"time"
)

func TestParseAdvertisingIDs(t *testing.T) {
	const id = "6d9f1f2e-7c34-4b4e-9a53-0c1f2d3e4a5b"
	got, err := ParseAdvertisingIDs("phone="+id+"\n tablet : 11111111222233334444555555555555 \n\n", "\n")
	if err != nil || len(got) != 2 || got[0].Label != "phone" || got[1].Label != "tablet" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if FormatAdvertisingIDs(got[:1], ", ") != "phone="+id {
		t.Error("Format does not round-trip")
	}
	for _, bad := range []string{"no-label-here", "phone=not-a-uuid", "phone=" + id + ", phone=" + id, "=" + id} {
		if _, err := ParseAdvertisingIDs(bad, ","); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestAdvertisingIDLimits(t *testing.T) {
	const id = "6d9f1f2e-7c34-4b4e-9a53-0c1f2d3e4a5b"
	var many []AdvertisingID
	for i := 0; i < 11; i++ {
		many = append(many, AdvertisingID{Label: string(rune('a' + i)), ID: id})
	}
	if checkAdvertisingIDs(many) == "" {
		t.Error("eleven IDs accepted")
	}
	long := AdvertisingID{Label: "a-label-that-is-much-too-long-for-a-device-name", ID: id}
	if checkAdvertisingIDs([]AdvertisingID{long}) == "" {
		t.Error("over-long label accepted")
	}
	if errs := ValidateProfileFields(Profile{AdvertisingIDs: []AdvertisingID{{Label: "x", ID: "nope"}}}, time.Now()); errs["advertising_ids"] == "" {
		t.Error("ValidateProfileFields skips advertising_ids")
	}
}
