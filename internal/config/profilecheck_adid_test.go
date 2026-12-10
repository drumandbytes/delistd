package config

import "testing"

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
