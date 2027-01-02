// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/country"
	"github.com/drumandbytes/delistd/internal/dpa"
	emailtmpl "github.com/drumandbytes/delistd/internal/template"
	"github.com/spf13/cobra"
)

// curatedCategories get a full "how to opt out of <broker>" page. Everything
// else (the marketing/adtech long tail) is listed in the directory only -
// hundreds of near-identical thin pages would hurt the site, not help.
var curatedCategories = map[string]bool{
	"people-search": true,
	"ai-provider":   true,
}

// mergedCategories share one page per value until a broker is researched, for the same reason:
// without its own facts, a bureau's page says nothing its neighbour's doesn't.
var mergedCategories = map[string]string{
	"financial-b2b":    "credit-bureaus",
	"background-check": "background-checks",
	"requires-id":      "background-checks",
}

// hasGuide: curated categories always get a page, a merged-category broker once it has facts of its
// own, and any other broker once someone has researched it and set guide: true in brokers.yaml.
// Device-ID vendors never do: they share one section of the advertising-broker guide
// (site/layouts/shortcodes/device-id-vendors.html).
func hasGuide(b broker.Broker) bool {
	if strings.EqualFold(b.Category, broker.DeviceIDCategory) {
		return false
	}
	cat := strings.ToLower(b.Category)
	return b.Guide || curatedCategories[cat] || (mergedCategories[cat] != "" && researched(b))
}

// researched: the entry has facts of its own, so its page says something its neighbours' don't.
func researched(b broker.Broker) bool {
	return b.Holds != "" || b.Verification != "" || b.ResponseTime != ""
}

// mergedEntry is one row of a shared page.
type mergedEntry struct {
	ID        string            `json:"id"`
	Page      string            `json:"page"`
	Name      string            `json:"name"`
	Region    string            `json:"region"`
	Email     string            `json:"email,omitempty"`
	OptOutURL string            `json:"opt_out_url,omitempty"`
	Where     string            `json:"where,omitempty"`
	WhereI18n map[string]string `json:"where_i18n,omitempty"`
	Langs     []string          `json:"langs,omitempty"` // languages that had a page for this broker, to redirect
}

func mergedEntries(brokers []broker.Broker) []mergedEntry {
	out := []mergedEntry{}
	for _, b := range brokers {
		page := mergedCategories[strings.ToLower(b.Category)]
		if page == "" || hasGuide(b) {
			continue
		}
		e := mergedEntry{ID: b.ID, Page: page, Name: b.Name, Region: b.Region, Email: b.Email, OptOutURL: b.OptOutURL}
		if gdpr, ccpa, _, _, _ := letterScope(b); gdpr || ccpa {
			e.Langs = guideLangs(b)
		}
		if len(b.Countries) > 0 {
			e.Where, e.WhereI18n = countryNames(b), map[string]string{}
			for _, lang := range allGuideLangs() {
				e.WhereI18n[lang] = countryNamesIn(b, lang)
			}
		}
		out = append(out, e)
	}
	slices.SortFunc(out, func(a, b mergedEntry) int {
		return cmp.Or(cmp.Compare(a.Where, b.Where), cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)))
	})
	return out
}

func guidesCmd() *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use: "guides",
		// maintainer tool for the project website; not part of the stable CLI
		Hidden: true,
		Short:  "Write the broker data the documentation site builds its guide pages from",
		Long: `Write brokers.json (the whole list, for the directory page) and guides.json
(one entry per opt-out guide: the broker's facts, the editorial text and the
rendered request letters) into the site's data directory. Hugo turns guides.json
into the "how to opt out of <broker>" pages (site/content/brokers/_content.gotmpl).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runGuides(output)
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "site/data", "Hugo data directory")

	return cmd
}

// placeholderProfile renders the request templates with fill-in-the-blank
// values instead of a real person's details.
func placeholderProfile() config.Profile {
	return config.Profile{
		FirstName: "[your first name]",
		LastName:  "[your last name]",
		Email:     "[your email address]",
		Address:   "[your street address]",
		City:      "[your city]",
		State:     "[your state/province]",
		ZipCode:   "[your postal code]",
		Country:   "[your country]",
	}
}

var dateInText = regexp.MustCompile(`\b(\d{4}-\d{2}-\d{2})\b`)

// guideEntry is one opt-out page's data. The site lays it out and writes every sentence
// from its i18n files (site/layouts/partials/guide-body.md), English included.
type guideEntry struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	Region       string         `json:"region"`
	Category     string         `json:"category"`
	Email        string         `json:"email,omitempty"`
	OptOutURL    string         `json:"opt_out_url,omitempty"`
	LastChecked  string         `json:"last_checked,omitempty"`
	Noindex      bool           `json:"noindex,omitempty"`
	Law          string         `json:"law,omitempty"` // names the law when neither GDPR nor the CCPA applies (Window "other")
	NeedsID      bool           `json:"needs_id,omitempty"`
	Parent       string         `json:"parent,omitempty"`
	HQ           string         `json:"hq,omitempty"`
	Holds        string         `json:"holds,omitempty"`
	Verification string         `json:"verification,omitempty"`
	ResponseTime string         `json:"response_time,omitempty"`
	Researched   string         `json:"researched,omitempty"`
	Sources      []string       `json:"sources,omitempty"`
	Related      []relatedGuide `json:"related,omitempty"`
	GDPR         string         `json:"gdpr,omitempty"`
	CCPA         string         `json:"ccpa,omitempty"`
	Scope        string         `json:"scope,omitempty"`
	Where        string         `json:"where,omitempty"` // the broker's countries in English, shown instead of the region
	LocalLaw     string         `json:"local_law,omitempty"`

	// What the page's sentences are picked by; the wording itself is in site/i18n.
	Langs     []string          `json:"langs,omitempty"`      // languages with a translated page; "en" is implied
	EnglishIn []string          `json:"english_in,omitempty"` // languages whose address redirects to the English page
	WhereI18n map[string]string `json:"where_i18n,omitempty"` // Where, per language in Langs
	Window    string            `json:"window"`               // eu, us, global, other: which deadline and law sentence
	RouteKind string            `json:"route_kind"`           // both, form, email, none
}

// letterScope decides which letters a country-scoped broker's page offers: the
// GDPR one only for EU/EEA/UK countries, the CCPA one only for the US. Other
// countries get a line naming their own law instead of a template, because a
// GDPR letter copied to, say, a Swiss-only bureau is a request it can't act on
// (Creditreform Schweiz asked for exactly this, 2026-12-02). scope is the
// "who they hold data on" sentence; local names the other countries' laws, and
// law is the "Law that applies" value when neither letter does.
func letterScope(b broker.Broker) (gdpr, ccpa bool, scope, local, law string) {
	if len(b.Countries) == 0 {
		return true, true, "", "", ""
	}
	var laws, lawNames, localNames []string
	for _, c := range b.Countries {
		name := countryName(c)
		a := dpa.ForCountry(c)
		switch {
		case strings.EqualFold(c, "US"):
			ccpa = true
		case a != nil && (a.Law == "" || strings.EqualFold(c, "GB")): // no law field = EU/EEA, i.e. GDPR
			gdpr = true
		case a != nil:
			localNames = append(localNames, name)
			laws = append(laws, fmt.Sprintf("in %s, cite the %s", name, a.Law))
			lawNames = append(lawNames, fmt.Sprintf("%s: %s", name, a.Law))
		default:
			localNames = append(localNames, name)
			laws = append(laws, fmt.Sprintf("in %s, cite your national data-protection law", name))
			lawNames = append(lawNames, name+": national data-protection law")
		}
	}
	scope = fmt.Sprintf("%s only processes personal data of people living in %s. If you live elsewhere, they hold no data on you, so don't send them a request.", b.Name, countryNames(b))
	if len(laws) > 0 {
		j := strings.Join(laws, "; ")
		local = "There's no ready-made letter here for residents of " + joinNames(localNames) + ". " + strings.ToUpper(j[:1]) + j[1:] + "."
	}
	return gdpr, ccpa, scope, local, strings.Join(lawNames, "; ")
}

func countryName(code string) string {
	if n := country.Name(code); n != "" {
		return n
	}
	return code
}

// countryNames is b's countries as "A, B or C".
func countryNames(b broker.Broker) string {
	var n []string
	for _, c := range b.Countries {
		n = append(n, countryName(c))
	}
	return joinNames(n)
}

func joinNames(n []string) string {
	if len(n) < 2 {
		return strings.Join(n, "")
	}
	return strings.Join(n[:len(n)-1], ", ") + " or " + n[len(n)-1]
}

type relatedGuide struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// noindexedBrokers: reachable but kept out of search and the sitemap, as they
// offer nothing actionable. Curated by hand; a dead end is an editorial call.
var noindexedBrokers = map[string]bool{
	"publicrecordsnow": true, // no email or opt-out URL on file; the one we had bounced
	"regis24":          true, // DE/AT-only credit bureau; explicit no-further-action reply
}

// relatedGuides returns up to n other guides from the same category: the ones that follow b in
// name order, wrapping around, so every guide in a category gets about the same number of
// incoming links. Noindexed brokers are not linked to.
func relatedGuides(b broker.Broker, curated []broker.Broker, n int) []relatedGuide {
	var same []broker.Broker
	idx := -1
	for _, o := range curated {
		if !strings.EqualFold(o.Category, b.Category) {
			continue
		}
		if o.ID == b.ID {
			idx = len(same)
		}
		same = append(same, o)
	}
	var out []relatedGuide
	for i := 1; i < len(same) && len(out) < n; i++ {
		o := same[(idx+i)%len(same)]
		if noindexedBrokers[o.ID] {
			continue
		}
		out = append(out, relatedGuide{ID: o.ID, Name: o.Name})
	}
	return out
}

func runGuides(dataDir string) error {
	db, err := broker.Load(brokerFile)
	if err != nil {
		return fmt.Errorf("failed to load brokers: %w", err)
	}
	engine, err := emailtmpl.NewEngine()
	if err != nil {
		return fmt.Errorf("failed to init template engine: %w", err)
	}
	pp := placeholderProfile()
	if err := os.MkdirAll(dataDir, 0o755); err != nil { //nolint:gosec // generated site content is public
		return err
	}

	var curated []broker.Broker
	for _, b := range db.Brokers {
		if hasGuide(b) {
			curated = append(curated, b)
		}
	}
	slices.SortFunc(curated, func(a, b broker.Broker) int { return cmp.Compare(a.Name, b.Name) })

	guides := make([]guideEntry, 0, len(curated))
	letters := map[string]map[string]string{} // language -> guide id -> localized GDPR letter
	for _, b := range curated {
		g := guideEntry{
			ID: b.ID, Name: b.Name, Region: b.Region, Category: b.Category,
			Email: b.Email, OptOutURL: b.OptOutURL,
			Parent: b.Parent, HQ: b.HQ, Holds: b.Holds, Verification: b.Verification,
			ResponseTime: b.ResponseTime, Researched: b.Researched, Sources: b.Sources,
			Related: relatedGuides(b, curated, 5), Noindex: noindexedBrokers[b.ID],
			NeedsID: strings.EqualFold(b.Category, "requires-id"),
		}
		if m := dateInText.FindStringSubmatch(b.Notes); m != nil {
			g.LastChecked = m[1]
		}
		gdprOK, ccpaOK, scope, local, law := letterScope(b)
		g.Scope, g.LocalLaw = scope, local
		if len(b.Countries) > 0 {
			g.Where = countryNames(b)
		}
		en := b
		en.Language = "" // the English page shows the English letter
		letterName := "gdpr"
		if emailtmpl.IsAIProvider(b) {
			letterName, ccpaOK = emailtmpl.AIProviderName, false
		}
		if gdpr, err := engine.Render(letterName, pp, en); err == nil && gdprOK {
			g.GDPR = gdpr.Body
		}
		if ccpa, err := engine.Render("ccpa", pp, b); err == nil && ccpaOK {
			g.CCPA = ccpa.Body
		}

		// Which deadline and law sentence the page uses. Neither GDPR nor the CCPA: the broker's own
		// national law, named in Law.
		switch {
		case !gdprOK && !ccpaOK:
			g.Window, g.Law = "other", law
		case b.Region == "eu" || b.Region == "us":
			g.Window = b.Region
		default:
			g.Window = "global" // could be either, depending on the requester
		}
		switch {
		case b.OptOutURL != "" && b.Email != "":
			g.RouteKind = "both"
		case b.OptOutURL != "":
			g.RouteKind = "form"
		case b.Email != "":
			g.RouteKind = "email"
		default:
			g.RouteKind = "none"
		}
		if g.Window != "other" && !emailtmpl.IsAIProvider(b) { // AI letter is English only; national-law-only brokers get no EU-language guide
			g.Langs = guideLangs(b)
		}
		// Translated pages without facts of their own got next to no search traffic.
		if !researched(b) {
			g.Langs, g.EnglishIn = nil, g.Langs
		}
		for _, lang := range g.Langs {
			if len(b.Countries) > 0 {
				if g.WhereI18n == nil {
					g.WhereI18n = map[string]string{}
				}
				g.WhereI18n[lang] = countryNamesIn(b, lang)
			}
			lb := b
			lb.Language = lang
			if gdprOK && emailtmpl.ResolveName("gdpr", lb) != "gdpr" {
				if l, err := engine.Render("gdpr", pp, lb); err == nil {
					if letters[lang] == nil {
						letters[lang] = map[string]string{}
					}
					letters[lang][b.ID] = l.Body
				}
			}
		}
		guides = append(guides, g)
	}

	type dirEntry struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Region   string `json:"region"`
		Category string `json:"category"`
		Email    string `json:"email,omitempty"`
		OptOut   string `json:"opt_out_url,omitempty"`
		Curated  bool   `json:"curated"`
	}
	dir := make([]dirEntry, 0, len(db.Brokers))
	for _, b := range db.Brokers {
		dir = append(dir, dirEntry{
			ID: b.ID, Name: b.Name, Region: b.Region, Category: b.Category,
			Email: b.Email, OptOut: b.OptOutURL, Curated: hasGuide(b),
		})
	}
	slices.SortFunc(dir, func(a, b dirEntry) int { return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })

	// Hugo data files must be objects, not top-level arrays.
	for name, v := range map[string]any{"guides.json": map[string]any{"guides": guides, "merged": mergedEntries(db.Brokers), "eu_langs": euLangs()}, "brokers.json": map[string]any{"brokers": dir}} {
		out, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dataDir, name), out, 0o644); err != nil { //nolint:gosec // generated site content is public
			return err
		}
	}

	// One file per language, so a page only loads its own letters (hugo.Data.guide_letters.<lang>).
	lettersDir := filepath.Join(dataDir, "guide_letters")
	if err := os.RemoveAll(lettersDir); err != nil {
		return err
	}
	if err := os.MkdirAll(lettersDir, 0o755); err != nil { //nolint:gosec // generated site content is public
		return err
	}
	for lang, byID := range letters {
		out, err := json.MarshalIndent(map[string]any{"letters": byID}, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(lettersDir, lang+".json"), out, 0o644); err != nil { //nolint:gosec // generated site content is public
			return err
		}
	}

	fmt.Println("📚 Guide data written")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("   %d guide(s) and a directory of %d brokers in %s\n", len(guides), len(dir), dataDir)
	return nil
}
