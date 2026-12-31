// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"strings"
	"testing"
)

func TestEmailCountriesCLI(t *testing.T) {
	const list = `brokers:
    - id: one
      name: One
      email: eu@one.example
      opt_out_url: https://one.example/optout
      region: us
      email_countries:
        - LV
`
	for country, shown := range map[string]bool{"LV": true, "US": false} {
		e := newCLIEnv(t, "profiles:\n  - id: default\n    first_name: A\n    last_name: B\n    email: a@example.com\n    country: "+country+"\n")
		if err := os.WriteFile(e.brokersPath, []byte(list), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{{"brokers", "list"}, {"draft", "one"}} {
			out, err := e.run(t, "", args...)
			if err != nil {
				t.Fatalf("%v for %s: %v\n%s", args, country, err, out)
			}
			if got := strings.Contains(out, "eu@one.example"); got != shown {
				t.Errorf("%v for %s shows the address: %v, want %v\n%s", args, country, got, shown, out)
			}
		}
	}
}
