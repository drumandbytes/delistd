// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
)

// Stats are the dashboard's headline numbers.
type Stats struct {
	TotalBrokers int
	Sent         int
	Failed       int
	Pending      int
}

// BrokerWithStatus is a broker plus what the active profile's history says
// about it.
type BrokerWithStatus struct {
	broker.Broker
	Status     string // "never", "sent" or "failed"
	LastSent   string // formatted date, empty when never sent
	TotalSent  int
	Excluded   bool // excluded by the config's ExcludedBrokers or ExcludedCategories
	ManualMode bool // send_mode is manual: rows offer "Email" and "Mark sent" instead of "Send"
	Waiting    bool // emailed within its resend wait: the row offers no Send
	lastSentAt time.Time

	// "Check if listed": only for people-search and background-check brokers
	// the profile has contacted. CheckLink is built per render from the
	// profile and never stored or fetched; CheckKind is "search" or "website".
	CanCheck      bool
	CheckLink     string
	CheckKind     string
	LastCheck     string // history.CheckListed, ...; empty when never checked
	LastCheckDate string
	ListedAgain   bool // latest check is "listed" and newer than the last send
}

// brokerQuery narrows the broker list. Text fields are matched
// case-insensitively and may be empty.
type brokerQuery struct {
	Search, Category, Region string
	// Status is one of never/pending, sent, failed, eligible (not sent within
	// the resend wait); anything else, including "all", keeps everyone.
	Status       string
	Only, Skip   []string        // broker IDs: when Only is set nothing else is listed; Skip marks IDs excluded for this run
	MissingEmail bool            // only brokers with no contact address
	ShowExcluded bool            // keep excluded brokers, with Excluded set, instead of dropping them
	AllCountries bool            // keep brokers that only handle other countries than the profile's
	From         []broker.Broker // list these instead of the loaded ones
	AnyRegion    bool            // ignore the configured regions
}

func lowerSet(items []string, trim bool) map[string]bool {
	set := make(map[string]bool, len(items))
	for _, it := range items {
		if trim {
			it = strings.TrimSpace(it)
		}
		set[strings.ToLower(it)] = true
	}
	return set
}

func clean(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// listBrokers applies q the same way the CLI's broker filter does: config
// exclusions, the profile's country and the configured regions all count.
func (s *Server) listBrokers(profileID string, q brokerQuery) []BrokerWithStatus {
	return s.listBrokersWith(s.getConfig(), profileID, q)
}

// listBrokersWith is listBrokers under settings that need not be saved yet.
func (s *Server) listBrokersWith(cfg *config.Config, profileID string, q brokerQuery) []BrokerWithStatus {
	var statuses map[string]history.BrokerStatus
	if s.historyStore != nil {
		statuses, _ = s.historyStore.GetAllBrokerStatuses(profileID)
	}

	var excludedKeys, regions map[string]bool // nil sets match nothing
	var country string
	var fields broker.SearchFields
	manual := false
	var recheck time.Duration
	if cfg != nil {
		if p, err := cfg.GetProfile(profileID); err == nil {
			country = p.Country
			fields = p.SearchFields()
		}
		excludedKeys = lowerSet(cfg.Options.ExcludedBrokers, false) // by ID or by name
		if !q.AnyRegion {
			regions = broker.Set(cfg.Options.Regions)
		}
		manual = cfg.IsManualSend()
		recheck = cfg.Options.ResendRecheck()
	}

	excludedCategories := lowerSet(cfg.SkippedCategories([]string{q.Category}, q.Only), true)

	search, category, region, status := clean(q.Search), clean(q.Category), clean(q.Region), clean(q.Status)
	only, skip := broker.Set(q.Only), broker.Set(q.Skip)

	now := time.Now()
	var out []BrokerWithStatus
	from := q.From
	if from == nil {
		from = s.brokers().Brokers
	}
	for _, b := range from {
		b = b.For(country)
		id := strings.ToLower(b.ID)
		if len(only) > 0 && !only[id] {
			continue
		}
		excluded := excludedKeys[id] || excludedKeys[strings.ToLower(b.Name)] ||
			b.InCategories(excludedCategories) || skip[id]
		if excluded && !q.ShowExcluded {
			continue
		}
		if search != "" && !containsAnyFold(search, id, b.Name, b.Email) {
			continue
		}
		if category != "" && !b.InCategories(map[string]bool{category: true}) {
			continue
		}
		if (!q.AllCountries && !b.AppliesTo(country)) || !b.InRegions(regions) {
			continue
		}
		if region != "" && strings.ToLower(b.Region) != region {
			continue
		}
		if q.MissingEmail && b.Email != "" {
			continue
		}

		row := BrokerWithStatus{Broker: b, Status: "never", Excluded: excluded, ManualMode: manual}
		var st *history.BrokerStatus
		if h, ok := statuses[b.ID]; ok {
			st = &h
			row.Status, row.TotalSent, row.lastSentAt = string(h.Status), h.TotalSent, h.LastSent
			if !h.LastSent.IsZero() {
				row.LastSent = h.LastSent.Format("Jan 2, 2006")
			}
		}
		row.Waiting = !history.MatchesFilter("eligible", st, now, recheck)
		if !history.MatchesFilter(status, st, now, recheck) {
			continue
		}
		if st != nil && st.TotalSent > 0 && b.HasNameSearch() {
			row.CanCheck, row.CheckLink, row.CheckKind = true, b.Website, "website"
			if l, ok := b.SearchLink(fields); ok {
				row.CheckLink, row.CheckKind = l, "search"
			}
			if st.LastCheck != "" {
				row.LastCheck, row.LastCheckDate = st.LastCheck, st.LastCheckAt.Format("2006-01-02")
				row.ListedAgain = st.LastCheck == history.CheckListed && st.LastCheckAt.After(st.LastSent)
			}
		}
		out = append(out, row)
	}
	return out
}

// brokerFor is the broker with id as the active profile may contact it, or nil.
func (s *Server) brokerFor(r *http.Request, id string) *broker.Broker {
	b := s.brokers().FindByID(id)
	if b == nil {
		return nil
	}
	local := b.For(s.activeProfile(r).Country)
	return &local
}

// brokerRow is one broker as its row on the brokers page shows it, whatever
// the regions, country and exclusions say.
func (s *Server) brokerRow(profileID, id string) (BrokerWithStatus, bool) {
	rows := s.listBrokers(profileID, brokerQuery{Only: []string{id}, ShowExcluded: true, AllCountries: true, AnyRegion: true})
	if len(rows) == 0 {
		return BrokerWithStatus{}, false
	}
	return rows[0], true
}

// containsAnyFold reports whether needle (already lowercase) is in any field.
func containsAnyFold(needle string, fields ...string) bool {
	return slices.ContainsFunc(fields, func(f string) bool { return strings.Contains(strings.ToLower(f), needle) })
}

// countryHidden counts the brokers the profile's country rules out, for the
// "N hidden" note on the brokers page; zero when no country is set.
func (s *Server) countryHidden(profileID string) (n int, country string) {
	cfg := s.getConfig()
	if cfg == nil {
		return 0, ""
	}
	p, err := cfg.GetProfile(profileID)
	if err != nil || p.Country == "" {
		return 0, ""
	}
	for _, b := range s.brokers().Brokers {
		if !b.AppliesTo(p.Country) {
			n++
		}
	}
	return n, p.Country
}

// brokerTotal is the broker count the pages show: the whole list minus the
// categories skipped by default.
func (s *Server) brokerTotal() int {
	n := len(s.brokers().Brokers)
	gate := broker.Set(s.getConfig().DefaultGate(nil, nil))
	for _, b := range s.brokers().Brokers {
		if b.InCategories(gate) {
			n--
		}
	}
	return n
}

func (s *Server) uniqueValues(get func(broker.Broker) string) []string {
	seen := map[string]bool{}
	var out []string
	for _, b := range s.brokers().Brokers {
		if v := get(b); v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func (s *Server) getUniqueCategories() []string {
	return s.uniqueValues(func(b broker.Broker) string { return b.Category })
}

// categoryFilters is what the category filter offers: the categories, and b2b
// when a broker carries the mark.
func (s *Server) categoryFilters() []string {
	cats := s.getUniqueCategories()
	if slices.ContainsFunc(s.brokers().Brokers, func(b broker.Broker) bool { return b.B2B }) && !slices.Contains(cats, broker.B2BCategory) {
		cats = append(cats, broker.B2BCategory)
	}
	return cats
}

func (s *Server) getUniqueRegions() []string {
	return s.uniqueValues(func(b broker.Broker) string { return b.Region })
}

func (s *Server) getStats(profileID string) Stats {
	st := Stats{TotalBrokers: s.brokerTotal()}
	var requests int // also holds unconfirmed sends, which are not pending
	if s.historyStore != nil {
		if total, sent, failed, err := s.historyStore.GetStats(profileID); err == nil {
			requests, st.Sent, st.Failed = total, sent, failed
		}
	}
	st.Pending = max(st.TotalBrokers-requests, 0)
	return st
}

func (s *Server) getRecentHistory(profileID string, limit int) []history.Record {
	if s.historyStore == nil {
		return nil
	}
	records, _ := s.historyStore.GetRecentRequests(profileID, limit)
	return records
}

// listingCounts counts brokers whose newest check is "listed" and newer than
// the last send, and brokers whose newest check is "not found".
func (s *Server) listingCounts(profileID string) (again, gone int) {
	if s.historyStore == nil {
		return 0, 0
	}
	statuses, _ := s.historyStore.GetAllBrokerStatuses(profileID)
	for _, st := range statuses {
		switch {
		case st.LastCheck == history.CheckNotFound:
			gone++
		case st.LastCheck == history.CheckListed && st.LastCheckAt.After(st.LastSent):
			again++
		}
	}
	return again, gone
}
