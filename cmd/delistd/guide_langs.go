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

// guideLangs lists the languages (never "en") that get a translated guide for b.
// A broker with no country list is pan-European or global: every EU/EEA language.
// A country-scoped one gets only its countries' languages, and a US-only broker
// none, since nobody it serves has a GDPR right to cite.
func guideLangs(b broker.Broker) []string {
	if len(b.Countries) == 0 {
		if b.Region == "us" {
			return nil
		}
		return euLangs()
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
