// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package social exposes the account deletion checklist embedded
// from data/social.yaml: platforms where the account or the data is deleted
// by hand, because it can't be done by email.
package social

import (
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/dataset"
	"gopkg.in/yaml.v3"
)

// Platform is one entry of the checklist. Every URL field is optional, but an
// entry needs at least one way to delete (DeleteURL or RequestURL).
type Platform struct {
	ID            string   `yaml:"id" json:"id"`
	Name          string   `yaml:"name" json:"name"`
	Category      string   `yaml:"category" json:"category"`
	ExportURL     string   `yaml:"export_url,omitempty" json:"export_url,omitempty"`
	DeactivateURL string   `yaml:"deactivate_url,omitempty" json:"deactivate_url,omitempty"`
	DeleteURL     string   `yaml:"delete_url,omitempty" json:"delete_url,omitempty"`
	RequestURL    string   `yaml:"request_url,omitempty" json:"request_url,omitempty"`
	Notes         string   `yaml:"notes,omitempty" json:"notes,omitempty"`
	Sources       []string `yaml:"sources" json:"sources"`
	Researched    string   `yaml:"researched" json:"researched"`
	// Countries limits the entry to these ISO alpha-2 codes; empty means it
	// applies everywhere. Regions holds country-specific routes that replace
	// the top-level fields for those countries.
	Countries []string `yaml:"countries,omitempty" json:"countries,omitempty"`
	Regions   []Region `yaml:"regions,omitempty" json:"regions,omitempty"`
	// Popular marks a service most people have an account on, wherever they
	// live; PopularIn marks one that is popular only in those countries. The
	// default view shows these; the rest stay reachable by search and --all.
	Popular   bool     `yaml:"popular,omitempty" json:"popular,omitempty"`
	PopularIn []string `yaml:"popular_in,omitempty" json:"popular_in,omitempty"`
	// Email is set only where the service's own page says to email a request
	// to this address. It enables the optional in-app email composer.
	Email *Mailbox `yaml:"email,omitempty" json:"email,omitempty"`
}

// Mailbox is a verified address that takes account deletion requests.
// Needs lists what the service asks for in the message besides the address.
type Mailbox struct {
	Address  string   `yaml:"address" json:"address"`
	Needs    []string `yaml:"needs,omitempty" json:"needs,omitempty"`
	Verified string   `yaml:"verified" json:"verified"`
}

// MailNeeds are the details a deletion email can carry. Services that want
// ID or a form are not email routes, so they have no value here.
var MailNeeds = []string{"account_email", "username", "phone", "name"}

// Region is the route for one group of countries. Fields left empty fall back
// to the entry's own.
type Region struct {
	Countries     []string `yaml:"countries" json:"countries"`
	ExportURL     string   `yaml:"export_url,omitempty" json:"export_url,omitempty"`
	DeactivateURL string   `yaml:"deactivate_url,omitempty" json:"deactivate_url,omitempty"`
	DeleteURL     string   `yaml:"delete_url,omitempty" json:"delete_url,omitempty"`
	RequestURL    string   `yaml:"request_url,omitempty" json:"request_url,omitempty"`
	Notes         string   `yaml:"notes,omitempty" json:"notes,omitempty"`
	Sources       []string `yaml:"sources,omitempty" json:"sources,omitempty"`
	Researched    string   `yaml:"researched,omitempty" json:"researched,omitempty"`
	Email         *Mailbox `yaml:"email,omitempty" json:"email,omitempty"`
}

// Step is one thing to do on a platform, in the order a person should do it.
type Step struct {
	Kind  string // "export", "deactivate", "delete" or "request"
	Label string
	URL   string
}

// Categories is the allowed set of Platform.Category values.
var Categories = []string{"social", "messaging", "professional", "video", "community", "dating", "gaming", "streaming", "shopping", "travel", "finance", "tools", "other"}

var idPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type file struct {
	Platforms []Platform `yaml:"platforms"`
}

// Parse reads a checklist file and checks it.
func Parse(raw []byte) ([]Platform, error) {
	var f file
	if err := yaml.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("parse social checklist: %w", err)
	}
	if err := Validate(f.Platforms); err != nil {
		return nil, err
	}
	return f.Platforms, nil
}

// MinSaneCount is the size below which a downloaded checklist is taken to be truncated.
const MinSaneCount = 200

// All returns the checklist in use, or nil if it is invalid (the tests and
// `delistd update` make sure it never is).
//
// Parsed once per version; the slice is a copy, but entries share their inner
// slices, so treat those as read-only.
func All() []Platform { return slices.Clone(current()) }

var current = dataset.Parsed(func(f dataset.Files) []Platform {
	list, err := Parse(f.Social)
	if err != nil {
		return nil
	}
	return list
})

// ByID finds a platform by its id or name, ignoring case.
func ByID(q string) (Platform, bool) {
	q = strings.TrimSpace(q)
	for _, p := range All() {
		if strings.EqualFold(p.ID, q) || strings.EqualFold(p.Name, q) {
			return p, true
		}
	}
	return Platform{}, false
}

func (p Platform) hasRoute() bool { return p.DeleteURL != "" || p.RequestURL != "" }

func (r Region) hasRoute() bool { return r.DeleteURL != "" || r.RequestURL != "" }

// For resolves the entry for one ISO alpha-2 country. A region listing the
// country replaces the entry's own routes; otherwise the entry's own routes
// apply if it has any and isn't limited to other countries. ok is false when
// the entry doesn't apply there. An empty country returns the entry as is.
func (p Platform) For(country string) (Platform, bool) {
	if country == "" {
		return p, true
	}
	country = strings.ToUpper(country)
	for _, r := range p.Regions {
		if !slices.Contains(r.Countries, country) {
			continue
		}
		out := p
		out.Regions = nil
		out.Countries = r.Countries
		if r.hasRoute() {
			out.ExportURL, out.DeactivateURL = r.ExportURL, r.DeactivateURL
			out.DeleteURL, out.RequestURL = r.DeleteURL, r.RequestURL
		}
		if r.hasRoute() {
			out.Email = nil
		}
		if r.Email != nil {
			out.Email = r.Email
		}
		if r.Notes != "" {
			out.Notes = r.Notes
		}
		if len(r.Sources) > 0 {
			out.Sources = r.Sources
		}
		if r.Researched != "" {
			out.Researched = r.Researched
		}
		return out, true
	}
	if !p.hasRoute() || (len(p.Countries) > 0 && !slices.Contains(p.Countries, country)) {
		return Platform{}, false
	}
	out := p
	out.Regions = nil
	return out, true
}

// PopularFor reports whether the default view shows the entry for a country
// (empty means unknown: only the globally popular ones).
func (p Platform) PopularFor(country string) bool {
	return p.Popular || (country != "" && slices.Contains(p.PopularIn, strings.ToUpper(country)))
}

// ForCountry lists the entries that apply in a country, resolved for it.
func ForCountry(country string) []Platform {
	var out []Platform
	for _, p := range All() {
		if r, ok := p.For(country); ok {
			out = append(out, r)
		}
	}
	return out
}

// Where lists every country the entry is limited to, own and regional;
// empty means it applies everywhere.
func (p Platform) Where() []string {
	out := slices.Clone(p.Countries)
	for _, r := range p.Regions {
		for _, c := range r.Countries {
			if !slices.Contains(out, c) {
				out = append(out, c)
			}
		}
	}
	slices.Sort(out)
	return out
}

// Partition splits the checklist for a country: here are the entries that
// might apply (resolved for it), elsewhere the rest, kept so they can be
// shown after the first group. An elsewhere entry carries a route of its own
// (the first regional one when it has no top-level route) and Countries lists
// where it applies. An empty country puts everything in here.
func Partition(country string) (here, elsewhere []Platform) {
	for _, p := range All() {
		if r, ok := p.For(country); ok {
			here = append(here, r)
			continue
		}
		out, where := p, p.Where()
		if !p.hasRoute() {
			for _, r := range p.Regions {
				if r.hasRoute() {
					out, _ = p.For(r.Countries[0])
					break
				}
			}
		}
		out.Countries = where
		elsewhere = append(elsewhere, out)
	}
	return here, elsewhere
}

// Steps lists what to do on the platform: export first, then deactivate if
// that is a separate page, then delete, then the request form.
func (p Platform) Steps() []Step {
	var steps []Step
	add := func(kind, label, u string) {
		if u != "" {
			steps = append(steps, Step{Kind: kind, Label: label, URL: u})
		}
	}
	add("export", "Download your data", p.ExportURL)
	if p.DeactivateURL != p.DeleteURL {
		add("deactivate", "Deactivate the account (reversible)", p.DeactivateURL)
	}
	add("delete", "Delete the account", p.DeleteURL)
	add("request", "Request deletion of your data", p.RequestURL)
	return steps
}

// Validate checks ids, categories, links, sources and dates.
func Validate(list []Platform) error {
	seen := map[string]bool{}
	for _, p := range list {
		if !idPattern.MatchString(p.ID) {
			return fmt.Errorf("social %q: id must be lower-case words joined by hyphens", p.ID)
		}
		if seen[p.ID] {
			return fmt.Errorf("social %q: duplicate id", p.ID)
		}
		seen[p.ID] = true
		if strings.TrimSpace(p.Name) == "" {
			return fmt.Errorf("social %q: name is empty", p.ID)
		}
		if !slices.Contains(Categories, p.Category) {
			return fmt.Errorf("social %q: category %q is not one of %s", p.ID, p.Category, strings.Join(Categories, ", "))
		}
		if p.DeleteURL == "" && p.RequestURL == "" && len(p.Regions) == 0 {
			return fmt.Errorf("social %q: needs a delete_url or a request_url", p.ID)
		}
		if err := checkCountries(p.ID, p.Countries); err != nil {
			return err
		}
		if err := checkCountries(p.ID, p.PopularIn); err != nil {
			return err
		}
		if p.Popular && len(p.PopularIn) > 0 {
			return fmt.Errorf("social %q: popular and popular_in are exclusive (popular already means everywhere)", p.ID)
		}
		if err := validateRegions(p); err != nil {
			return err
		}
		if err := checkMailbox(p.ID, p.Email); err != nil {
			return err
		}
		for name, u := range map[string]string{
			"export_url": p.ExportURL, "deactivate_url": p.DeactivateURL,
			"delete_url": p.DeleteURL, "request_url": p.RequestURL,
		} {
			if err := checkHTTPS(u); u != "" && err != nil {
				return fmt.Errorf("social %q: %s: %w", p.ID, name, err)
			}
		}
		if len(p.Sources) == 0 {
			return fmt.Errorf("social %q: needs at least one source", p.ID)
		}
		for _, u := range p.Sources {
			if err := checkHTTPS(u); err != nil {
				return fmt.Errorf("social %q: source: %w", p.ID, err)
			}
		}
		if _, err := time.Parse("2006-01-02", p.Researched); err != nil {
			return fmt.Errorf("social %q: researched must be a YYYY-MM-DD date", p.ID)
		}
	}
	return nil
}

func checkMailbox(id string, m *Mailbox) error {
	if m == nil {
		return nil
	}
	a, err := mail.ParseAddress(m.Address)
	if err != nil || a.Address != m.Address || a.Name != "" {
		return fmt.Errorf("social %q: email address %q is not a plain address", id, m.Address)
	}
	for _, n := range m.Needs {
		if !slices.Contains(MailNeeds, n) {
			return fmt.Errorf("social %q: email needs %q is not one of %s", id, n, strings.Join(MailNeeds, ", "))
		}
	}
	if _, err := time.Parse("2006-01-02", m.Verified); err != nil {
		return fmt.Errorf("social %q: email verified must be a YYYY-MM-DD date", id)
	}
	return nil
}

func checkHTTPS(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("%q is not an https URL", raw)
	}
	return nil
}

var countryPattern = regexp.MustCompile(`^[A-Z]{2}$`)

func checkCountries(id string, codes []string) error {
	for _, c := range codes {
		if !countryPattern.MatchString(c) {
			return fmt.Errorf("social %q: country %q is not an upper-case ISO alpha-2 code", id, c)
		}
	}
	return nil
}

func validateRegions(p Platform) error {
	seen := map[string]bool{}
	for i, r := range p.Regions {
		if len(r.Countries) == 0 {
			return fmt.Errorf("social %q: region %d has no countries", p.ID, i+1)
		}
		if err := checkCountries(p.ID, r.Countries); err != nil {
			return err
		}
		for _, c := range r.Countries {
			if seen[c] {
				return fmt.Errorf("social %q: country %s is in two regions", p.ID, c)
			}
			seen[c] = true
		}
		if r.DeleteURL == "" && r.RequestURL == "" && !p.hasRoute() {
			return fmt.Errorf("social %q: region %d needs a delete_url or a request_url", p.ID, i+1)
		}
		for name, u := range map[string]string{
			"export_url": r.ExportURL, "deactivate_url": r.DeactivateURL,
			"delete_url": r.DeleteURL, "request_url": r.RequestURL,
		} {
			if err := checkHTTPS(u); u != "" && err != nil {
				return fmt.Errorf("social %q: region %d %s: %w", p.ID, i+1, name, err)
			}
		}
		if err := checkMailbox(p.ID, r.Email); err != nil {
			return err
		}
		for _, u := range r.Sources {
			if err := checkHTTPS(u); err != nil {
				return fmt.Errorf("social %q: region %d source: %w", p.ID, i+1, err)
			}
		}
		if r.Researched != "" {
			if _, err := time.Parse("2006-01-02", r.Researched); err != nil {
				return fmt.Errorf("social %q: region %d researched must be a YYYY-MM-DD date", p.ID, i+1)
			}
		}
	}
	return nil
}

// Search finds platforms whose id or name contains every word of q, ignoring
// case, sorted by name. An empty query matches nothing.
func Search(list []Platform, q string) []Platform {
	words := strings.Fields(strings.ToLower(q))
	if len(words) == 0 {
		return nil
	}
	var out []Platform
	for _, p := range list {
		hay := strings.ToLower(p.ID + " " + p.Name)
		if slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(hay, w) }) {
			continue
		}
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b Platform) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

// CategoryCount is how many platforms a category holds.
type CategoryCount struct {
	Category string
	Count    int
}

// CategoryCounts counts platforms per category, largest first, ties in the
// order of Categories. Empty categories are left out.
func CategoryCounts(list []Platform) []CategoryCount {
	n := map[string]int{}
	for _, p := range list {
		n[p.Category]++
	}
	var out []CategoryCount
	for _, c := range Categories {
		if n[c] > 0 {
			out = append(out, CategoryCount{c, n[c]})
		}
	}
	slices.SortStableFunc(out, func(a, b CategoryCount) int { return b.Count - a.Count })
	return out
}
