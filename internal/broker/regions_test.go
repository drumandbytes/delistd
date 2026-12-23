// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import "testing"

func TestEUOnly(t *testing.T) {
	for _, c := range []struct {
		regions []string
		want    bool
	}{{[]string{"eu"}, true}, {[]string{"EU"}, true}, {nil, false}, {[]string{"us"}, false}, {[]string{"eu", "us"}, false}} {
		if got := EUOnly(c.regions); got != c.want {
			t.Errorf("%v: %v", c.regions, got)
		}
	}
}
