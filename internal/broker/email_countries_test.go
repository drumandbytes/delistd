// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"slices"
	"testing"
)

func TestEmailCountries(t *testing.T) {
	b := Broker{ID: "x", Email: "a@example.com", OptOutURL: "https://example.com/optout", EmailCountries: []string{"LV", "DE"}}
	for country, want := range map[string]string{"LV": "a@example.com", "Latvia": "a@example.com", "": "a@example.com", "US": ""} {
		got := ForCountry([]Broker{b}, country)
		if len(got) != 1 || got[0].Email != want {
			t.Errorf("ForCountry(%q) = %+v, want one broker with email %q", country, got, want)
		}
	}
	if b.Email == "" {
		t.Error("For changed the original broker")
	}
}

func TestSpokeoEmailIsEUOnly(t *testing.T) {
	db, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	b := db.FindByID("spokeo")
	if b == nil || b.For("LV").Email == "" || b.For("US").Email != "" {
		t.Fatalf("spokeo = %+v, want an email for LV and none for US", b)
	}
}

func TestEmailCountriesProblems(t *testing.T) {
	b := Broker{Name: "X", EmailCountries: []string{"lv"}}
	want := `email_countries entry is not an upper-case ISO 3166-1 alpha-2 code: "lv"`
	if got := b.Problems(); !slices.Contains(got, want) {
		t.Errorf("Problems() = %q, want %q", got, want)
	}
}
