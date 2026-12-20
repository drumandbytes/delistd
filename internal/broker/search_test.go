// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"strings"
	"testing"
)

func TestSearchLink(t *testing.T) {
	b := Broker{ID: "x", Name: "X", Website: "https://www.example.com", SearchURL: "https://www.example.com/name/{first}-{last}/{state}/{city}?q={first}+{last}"}
	full := SearchFields{First: "Zoë", Last: "O'Neil/Jr", City: "St Paul", State: "MN"}
	got, ok := b.SearchLink(full)
	want := "https://www.example.com/name/Zo%C3%AB-O%27Neil%2FJr/MN/St%20Paul?q=Zo%C3%AB+O%27Neil%2FJr"
	if !ok || got != want {
		t.Errorf("got %q, %v; want %q", got, ok, want)
	}
	if strings.Count(got, "?") != 1 {
		t.Errorf("a value must not add a query: %q", got)
	}
	if _, ok := b.SearchLink(SearchFields{First: "A", Last: "B", State: "MN"}); ok {
		t.Error("empty city must fall back to the website")
	}
	if _, ok := (Broker{Website: b.Website}).SearchLink(full); ok {
		t.Error("no template must not produce a link")
	}
	b.SearchURL = "https://evil.example.net/{first}"
	if _, ok := b.SearchLink(full); ok {
		t.Error("foreign host accepted")
	}
}

func TestSearchURLProblems(t *testing.T) {
	site := "https://www.example.com"
	cases := map[string]bool{ // template -> valid
		"https://www.example.com/{first}/{last}":      true,
		"https://people.example.com/{country}/{city}": true,
		"https://example.com/s?n={first}%20{last}":    true,
		"http://www.example.com/{first}":              false,
		"https://www.example.com/{middle}":            false,
		"https://www.example.com/{first":              false,
		"https://user:pw@www.example.com/{first}":     false,
		"https://notexample.com/{first}":              false,
		"https://example.com.evil.net/{first}":        false,
		"https://evil.net/www.example.com/{first}":    false,
		"ftp://www.example.com/x":                     false,
		"":                                            true,
	}
	for tpl, valid := range cases {
		b := Broker{ID: "x", Name: "X", Website: site, SearchURL: tpl}
		if got := len(b.Problems()) == 0; got != valid {
			t.Errorf("%q: valid = %v, want %v (%v)", tpl, got, valid, b.Problems())
		}
	}
	if p := (Broker{ID: "x", Name: "X", SearchURL: "https://www.example.com/a"}).Problems(); len(p) == 0 {
		t.Error("search_url without a website must be a problem")
	}
	b := Broker{SearchURL: "http://www.example.com/a", Website: site}
	dropInvalidURLs(&b)
	if b.SearchURL != "" {
		t.Error("loader keeps an invalid search_url")
	}
}
