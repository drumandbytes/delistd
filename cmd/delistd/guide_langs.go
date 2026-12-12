// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"slices"
	"strings"

	"github.com/drumandbytes/delistd/internal/broker"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

// countryLangs maps an EU/EEA country to the site languages its residents read.
// Only these countries earn a translated guide: GDPR is what a translated page
// tells the reader to invoke. UK, Ireland and Malta read English, so they get none.
var countryLangs = map[string][]string{
	"AT": {"de"}, "BE": {"nl", "fr"}, "BG": {"bg"}, "HR": {"hr"}, "CY": {"el"},
	"CZ": {"cs"}, "DK": {"da"}, "EE": {"et"}, "FI": {"fi", "sv"}, "FR": {"fr"},
	"DE": {"de"}, "GR": {"el"}, "HU": {"hu"}, "IS": {"is"}, "IT": {"it"},
	"LV": {"lv"}, "LI": {"de"}, "LT": {"lt"}, "LU": {"fr", "de"}, "NL": {"nl"},
	"NO": {"no"}, "PL": {"pl"}, "PT": {"pt"}, "RO": {"ro"}, "SK": {"sk"},
	"SI": {"sl"}, "ES": {"es"}, "SE": {"sv"},
}

// otherLangs are the site languages that belong to no EU/EEA country. Their readers
// live in the EU too (GDPR protects anyone located there), so a pan-EU or global
// broker's guide is offered in them, but a country-scoped broker's is not.
var otherLangs = []string{"ar", "es-419", "id", "ja", "ko", "ms", "pt-br", "ru", "tr", "vi", "zh"}

// euLangs is every language in countryLangs, sorted. guides.json carries it so the site's
// directory link doesn't keep a second copy.
func euLangs() []string {
	var out []string
	for _, ls := range countryLangs {
		out = append(out, ls...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// allGuideLangs is every language that can have a translated guide, sorted.
func allGuideLangs() []string {
	out := slices.Concat(euLangs(), otherLangs)
	slices.Sort(out)
	return out
}

// guideLangs lists the languages (never "en") that get a translated guide for b.
// A broker with no country list is pan-European or global: every language. A
// country-scoped one gets only its countries' languages, and a US-only broker
// none: the CCPA letter is English anyway, so a translated page adds little.
func guideLangs(b broker.Broker) []string {
	if len(b.Countries) == 0 {
		if b.Region == "us" {
			return nil
		}
		return allGuideLangs()
	}
	var out []string
	for _, c := range b.Countries {
		out = append(out, countryLangs[strings.ToUpper(c)]...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// countryNamesIn is b's countries as one list in the language lang, "A, B or C"
// joined with the generic "/" so no per-language "or" is needed.
func countryNamesIn(b broker.Broker, lang string) string {
	n := display.Regions(language.Make(lang))
	var names []string
	for _, c := range b.Countries {
		r, err := language.ParseRegion(strings.ToUpper(c))
		if err != nil {
			names = append(names, c)
			continue
		}
		names = append(names, n.Name(r))
	}
	return strings.Join(names, " / ")
}
