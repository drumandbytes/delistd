// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
)

func TestGuideLangs(t *testing.T) {
	tests := []struct {
		name string
		b    broker.Broker
		want []string
	}{
		{"us-only broker", broker.Broker{Region: "us"}, nil},
		{"us region with a US country list", broker.Broker{Region: "us", Countries: []string{"US"}}, nil},
		{"german bureau", broker.Broker{Region: "eu", Countries: []string{"DE", "AT"}}, []string{"de"}},
		{"belgium has two", broker.Broker{Region: "eu", Countries: []string{"BE"}}, []string{"fr", "nl"}},
		{"swiss only is not EU/EEA", broker.Broker{Region: "eu", Countries: []string{"CH"}}, nil},
		{"country-scoped brokers skip the non-EU languages", broker.Broker{Region: "eu", Countries: []string{"FR"}}, []string{"fr"}},
		{"uk and ireland read English", broker.Broker{Region: "eu", Countries: []string{"GB", "IE"}}, nil},
		{"mixed EU and non-EU keeps the EU language", broker.Broker{Region: "eu", Countries: []string{"DE", "CH"}}, []string{"de"}},
	}
	for _, tt := range tests {
		if got := guideLangs(tt.b); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}

	for _, r := range []string{"eu", "global"} {
		got := guideLangs(broker.Broker{Region: r})
		if len(got) != 34 || slices.Contains(got, "en") || !slices.Contains(got, "ja") || !slices.Contains(got, "de") {
			t.Errorf("region %s with no countries: got %d languages (%v), want all 34 non-English ones", r, len(got), got)
		}
	}
}

func TestRunGuidesTranslations(t *testing.T) {
	useBrokers(t, `brokers:
  - id: de-only
    name: DE Bureau
    email: info@de.example
    region: eu
    category: financial-b2b
    guide: true
    holds: business records
    countries: [DE]
  - id: de-thin
    name: Thin Bureau
    email: info@thin.example
    region: eu
    category: financial-b2b
    guide: true
    countries: [DE]
  - id: acme
    name: Acme People Finder
    email: privacy@acme.example
    region: us
    category: people-search
  - id: ch-only
    name: CH Bureau
    email: info@ch.example
    region: eu
    category: financial-b2b
    guide: true
    countries: [CH]
`)
	out := t.TempDir()
	stale := filepath.Join(out, "guide_letters", "xx.json")
	if err := os.MkdirAll(filepath.Dir(stale), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := runGuides(out); err != nil {
		t.Fatalf("runGuides: %v", err)
	}
	g := readGuides(t, out)

	de := g["de-only"]
	if !slices.Equal(de.Langs, []string{"de"}) || de.WhereI18n["de"] != "Deutschland" || de.Window != "eu" || de.RouteKind != "email" {
		t.Errorf("de-only: langs=%v where=%v window=%q route=%q", de.Langs, de.WhereI18n, de.Window, de.RouteKind)
	}
	if thin := g["de-thin"]; len(thin.Langs) != 0 || !slices.Equal(thin.EnglishIn, []string{"de"}) {
		t.Errorf("a broker with no facts redirects to English: langs=%v english_in=%v", thin.Langs, thin.EnglishIn)
	}
	if a := g["acme"]; len(a.Langs) != 0 || a.Window != "us" || a.RouteKind != "email" {
		t.Errorf("a US-only broker gets no translated page: %+v", a)
	}
	if ch := g["ch-only"]; len(ch.Langs) != 0 {
		t.Errorf("a Swiss-only broker is outside the EU/EEA languages: %v", ch.Langs)
	}

	raw, err := os.ReadFile(filepath.Join(out, "guide_letters", "de.json"))
	if err != nil {
		t.Fatalf("no German letters: %v", err)
	}
	var letters struct {
		Letters map[string]string `json:"letters"`
	}
	if err := json.Unmarshal(raw, &letters); err != nil {
		t.Fatal(err)
	}
	if l := letters.Letters["de-only"]; !strings.Contains(l, "DSGVO") || len(letters.Letters) != 1 {
		t.Errorf("German letter missing or wrong: %d letters, %q", len(letters.Letters), l)
	}
	if _, err := os.Stat(stale); err == nil {
		t.Error("a stale letters file from an earlier run was kept")
	}

	var top struct {
		EULangs []string `json:"eu_langs"`
	}
	raw, err = os.ReadFile(filepath.Join(out, "guides.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &top); err != nil || len(top.EULangs) != 23 {
		t.Errorf("eu_langs: %v, err %v", top.EULangs, err)
	}
}

// Every EU language needs its adapter, or its guides silently never build.
func TestGuideAdaptersMatchLanguages(t *testing.T) {
	files, err := filepath.Glob("../../site/content/brokers/_content.*.gotmpl")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range files {
		name := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(f), "_content."), ".gotmpl")
		got = append(got, name)
	}
	slices.Sort(got)
	if want := allGuideLangs(); !slices.Equal(got, want) {
		t.Errorf("site/content/brokers adapters %v, want one per guide language %v", got, want)
	}
}

func TestCountryNamesIn(t *testing.T) {
	b := broker.Broker{Countries: []string{"DE", "AT"}}
	if got := countryNamesIn(b, "de"); got != "Deutschland / Österreich" {
		t.Errorf("de: %q", got)
	}
	if got := countryNamesIn(b, "fr"); got != "Allemagne / Autriche" {
		t.Errorf("fr: %q", got)
	}
}
