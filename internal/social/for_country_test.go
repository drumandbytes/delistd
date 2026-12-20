// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package social

import "testing"

func TestForCountryResolvesRegionsAndDropsOtherCountries(t *testing.T) {
	everything := All()
	if got := ForCountry(""); len(got) != len(everything) {
		t.Errorf("empty country: %d entries, want all %d", len(got), len(everything))
	}
	cn := ForCountry("cn")
	us := ForCountry("US")
	has := func(list []Platform, id string) bool {
		for _, p := range list {
			if p.ID == id {
				return true
			}
		}
		return false
	}
	if !has(cn, "weibo") || has(us, "weibo") {
		t.Error("weibo is limited to CN: expected in cn (any case) and absent for US")
	}
	for _, p := range cn {
		if len(p.Regions) != 0 {
			t.Errorf("%s still carries regions after resolving for CN", p.ID)
		}
	}
	if len(us) == 0 || len(us) >= len(everything) {
		t.Errorf("US list = %d of %d: country-limited entries should be dropped", len(us), len(everything))
	}
}
