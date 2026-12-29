// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/country"
)

// The README, site and setup guide quote these floors in every language. If
// this fails, fix the list or lower the claim: docs/auditing.md says where.
func TestPublicBrokerCounts(t *testing.T) {
	const minListed, overVerified, overEmailed, overForms = 1400, 300, 800, 200

	db, err := broker.LoadFromFile("../../data/brokers.yaml")
	if err != nil {
		t.Fatal(err)
	}
	verified, err := broker.LoadFromFile("../../data/brokers-verified.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if n := len(db.Brokers); n < minListed {
		t.Errorf("brokers.yaml has %d entries, the public claim is %d+", n, minListed)
	}
	if n := len(verified.Brokers); n <= overVerified {
		t.Errorf("brokers-verified.yaml has %d entries, the public claim is over %d", n, overVerified)
	}

	// what `send` selects with the whole list and default options
	brokers := db.Select(nil, nil, nil, nil, (&config.Config{}).SkippedCategories(nil, nil))
	type tally struct {
		code string
		n    int
	}
	var fewest, most tally
	for _, c := range country.All() {
		inScope := broker.ForCountry(brokers, c.Code)
		emailed, forms := countWithEmail(inScope), 0
		for _, b := range inScope {
			if strings.TrimSpace(b.Email) == "" && b.OptOutURL != "" {
				forms++
			}
		}
		if emailed <= overEmailed {
			t.Errorf("%s: %d brokers emailed, the public claim is over %d", c.Code, emailed, overEmailed)
		}
		if forms <= overForms {
			t.Errorf("%s: %d opt-out forms, the public claim is over %d", c.Code, forms, overForms)
		}
		if fewest.code == "" || emailed < fewest.n {
			fewest = tally{c.Code, emailed}
		}
		if emailed > most.n {
			most = tally{c.Code, emailed}
		}
	}
	t.Logf("%d listed, %d verified; emailed: %d (%s) to %d (%s)", len(db.Brokers), len(verified.Brokers), fewest.n, fewest.code, most.n, most.code)
}
