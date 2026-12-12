// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"strings"
	"testing"
)

func TestAddBrokerFromFlags(t *testing.T) {
	e := newCLIEnv(t, manualConfig)

	out, err := e.run(t, "", "add-broker", "--name", "Acme Data Ltd", "--email", "privacy@acme-data.example",
		"--website", "https://acme-data.example", "--opt-out-url", "https://acme-data.example/optout", "--region", "eu", "--category", "marketing")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Acme Data Ltd")

	list, err := e.run(t, "", "list-brokers", "--search", "acme data", "--all-countries")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, list, "Acme Data Ltd", "privacy@acme-data.example")

	for name, args := range map[string][]string{
		"duplicate":      {"add-broker", "--name", "Acme Data Ltd", "--email", "privacy@acme-data.example", "--region", "eu", "--category", "marketing"},
		"unknown region": {"add-broker", "--name", "Other Co", "--email", "p@other.example", "--region", "mars", "--category", "marketing"},
		"bad email":      {"add-broker", "--name", "Third Co", "--email", "not-an-email", "--region", "eu", "--category", "marketing"},
	} {
		if _, err := e.run(t, "", args...); err == nil {
			t.Errorf("%s: succeeded", name)
		}
	}
	if list, _ = e.run(t, "", "list-brokers", "--search", "other co", "--all-countries"); strings.Contains(list, "Other Co") {
		t.Errorf("a refused broker was saved: %s", list)
	}
}
