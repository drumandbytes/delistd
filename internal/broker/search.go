// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package broker

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// AIProviderCategory is the broker category gated by options.ai_providers.
const AIProviderCategory = "ai-provider"

// DeviceIDCategory holds vendors known to have only cookie, device or hashed
// IDs: nothing says they store names or email addresses. They have no email, so
// default lists skip them; --category or --broker still selects them.
const DeviceIDCategory = "device-id-only"

// B2BCategory selects the brokers marked b2b, whatever their own category. It
// works wherever a category does and is gated by options.b2b.
const B2BCategory = "b2b"

// InCategories reports whether b's category, or its B2B mark, is in set
// (lower-case keys).
func (b Broker) InCategories(set map[string]bool) bool {
	return set[strings.ToLower(b.Category)] || b.B2B && set[B2BCategory]
}

// checkCategories have a person-name search page.
var checkCategories = []string{"people-search", "background-check"}

// HasNameSearch reports whether the broker has a person-name search page the
// person can check by hand.
func (b Broker) HasNameSearch() bool { return slices.Contains(checkCategories, b.Category) }

// SearchFields are the profile values a search_url can use.
type SearchFields struct{ First, Last, City, State, Country string }

var placeholderRE = regexp.MustCompile(`\{[^{}]*\}`)

func (f SearchFields) value(name string) (string, bool) {
	switch name {
	case "{first}":
		return f.First, true
	case "{last}":
		return f.Last, true
	case "{city}":
		return f.City, true
	case "{state}":
		return f.State, true
	case "{country}":
		return f.Country, true
	}
	return "", false
}

// searchURLProblem explains why a search_url template is unusable, or "".
// https only, no credentials, known placeholders only, and a host in the
// broker's own domain family (the site or a subdomain of it).
func (b Broker) searchURLProblem() string {
	if b.SearchURL == "" {
		return ""
	}
	for _, p := range placeholderRE.FindAllString(b.SearchURL, -1) {
		if _, ok := (SearchFields{}).value(p); !ok {
			return "unknown placeholder " + p
		}
	}
	rest := placeholderRE.ReplaceAllString(b.SearchURL, "x")
	if strings.ContainsAny(rest, "{}") {
		return "unbalanced braces"
	}
	u, err := url.Parse(rest)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return "not a valid https URL"
	}
	if u.User != nil {
		return "contains credentials"
	}
	d, host := b.Domain(), strings.ToLower(u.Hostname())
	if d == "" || (host != d && !strings.HasSuffix(host, "."+d)) {
		return "host " + host + " is not the broker's website domain"
	}
	return ""
}

// SearchLink fills search_url from f; path-escapes before "?", query-escapes
// after. ok is false when there is no template or a used placeholder is empty
// (caller falls back to the website). The link is only built, never fetched.
func (b Broker) SearchLink(f SearchFields) (link string, ok bool) {
	if b.SearchURL == "" || b.searchURLProblem() != "" {
		return "", false
	}
	path, query, hasQuery := strings.Cut(b.SearchURL, "?")
	fill := func(s string, esc func(string) string) (string, bool) {
		missing := false
		out := placeholderRE.ReplaceAllStringFunc(s, func(p string) string {
			v, _ := f.value(p)
			if v = strings.TrimSpace(v); v == "" {
				missing = true
			}
			return esc(v)
		})
		return out, !missing
	}
	path, ok1 := fill(path, url.PathEscape)
	if !ok1 {
		return "", false
	}
	if !hasQuery {
		return path, true
	}
	query, ok2 := fill(query, url.QueryEscape)
	return path + "?" + query, ok2
}
