// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"slices"
	"strings"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/country"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/social"
	"github.com/go-chi/chi/v5"
)

type accountRow struct {
	social.Platform
	Steps  []social.Step
	Status string // history.AccountHave, history.AccountDeleted or ""
	// CanEmail offers the composer: an email route, an account marked as had,
	// and account emails turned on. Mail is the latest email sent to them.
	CanEmail bool
	Mail     *history.AccountRequest
}

func (r accountRow) SourcesText() string { return strings.Join(r.Sources, ", ") }

// mailView is what the rows need to show email state.
type mailView struct {
	On   bool
	Reqs map[string]history.AccountRequest
}

type accountGroup struct {
	Category string
	Rows     []accountRow
}

type categoryChip struct {
	Name   string
	Count  int
	Active bool
}

// handleAccounts is the web view of `delistd social`: the platforms popular
// where the profile lives (limited to the saved categories) by default,
// everything by search or category.
func (s *Server) handleAccounts(w http.ResponseWriter, r *http.Request) {
	var prefs config.SocialPrefs
	if cfg := s.getConfig(); cfg != nil {
		prefs = cfg.Social
	}
	if !prefs.On() {
		http.Redirect(w, r, "/settings#social", http.StatusSeeOther)
		return
	}
	// ?country= is `delistd social --country`: see another country's routes
	own := s.activeProfile(r).Country
	code := own
	if c, ok := country.Code(r.URL.Query().Get("country")); ok {
		code = c
	}
	list, elsewhere := social.Partition(code)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	cat := r.URL.Query().Get("category")
	if !slices.Contains(social.Categories, cat) {
		cat = ""
	}

	profileID := s.activeProfile(r).ID
	var marks map[string]string
	if s.historyStore != nil {
		marks, _ = s.historyStore.AccountMarks(profileID)
	}
	mine := 0
	for _, p := range append(slices.Clone(list), elsewhere...) {
		if marks[p.ID] != "" {
			mine++
		}
	}

	// keep decides which entries a view shows; the same rule applies to the
	// entries for the profile's country and to the rest.
	mode := "popular"
	view := r.URL.Query().Get("view")
	var keep func(p social.Platform) bool
	switch {
	case view == "mine":
		mode = "mine"
		keep = func(p social.Platform) bool { return marks[p.ID] != "" }
	case q != "":
		mode = "search"
		hits := map[string]bool{}
		for _, p := range social.Search(append(slices.Clone(list), elsewhere...), q) {
			hits[p.ID] = true
		}
		keep = func(p social.Platform) bool { return hits[p.ID] }
	case cat != "":
		mode = "category"
		keep = func(p social.Platform) bool { return p.Category == cat }
	default:
		keep = func(p social.Platform) bool { return p.PopularFor(code) && prefs.ShowsCategory(p.Category) }
	}
	shown := slices.DeleteFunc(slices.Clone(list), func(p social.Platform) bool { return !keep(p) })
	// the popular view stays short: the rest is one click away
	var other []social.Platform
	if mode != "popular" {
		other = slices.DeleteFunc(slices.Clone(elsewhere), func(p social.Platform) bool { return !keep(p) })
	}

	var mv mailView
	if prefs.Email && s.historyStore != nil {
		mv.On = true
		mv.Reqs, _ = s.historyStore.SentAccountRequests(profileID)
	}
	var needsYou []accountRow
	for id, req := range mv.Reqs {
		switch req.ReplyType {
		case "confirmation_required", "form_required", "bounced", "unknown":
			if pl, ok := social.ByID(id); ok && marks[id] == history.AccountHave {
				needsYou = append(needsYou, accountRow{Platform: pl, Mail: &req})
			}
		}
	}
	slices.SortFunc(needsYou, func(a, b accountRow) int { return strings.Compare(a.Name, b.Name) })
	groups := accountGroups(shown, marks, mv)
	otherGroups := accountGroups(other, marks, mailView{}) // the composer is for the profile's own country
	var chips []categoryChip
	for _, c := range social.CategoryCounts(append(slices.Clone(list), elsewhere...)) {
		chips = append(chips, categoryChip{c.Category, c.Count, c.Category == cat})
	}
	// the picker offers the countries the data has a route for, plus the current ones
	seen := map[string]bool{own: true, code: true}
	for _, p := range social.All() {
		for _, c := range p.Where() {
			seen[c] = true
		}
	}
	var countries []country.Entry
	for c := range seen {
		if n := country.Name(c); n != "" {
			countries = append(countries, country.Entry{Code: c, Name: n})
		}
	}
	slices.SortFunc(countries, func(a, b country.Entry) int { return strings.Compare(a.Name, b.Name) })
	countryQ := ""
	if code != own {
		countryQ = code
	}
	s.renderWithCSRF(w, r, "accounts.html", map[string]interface{}{
		"Countries": countries, "CountryOverride": countryQ, "OwnCountry": own, "PickedCountry": code,
		"Title": "Accounts", "Groups": groups, "OtherGroups": otherGroups, "OtherCount": len(other), "Chips": chips, "Query": q, "Category": cat,
		"Mode": mode, "Total": len(list), "TotalAll": len(list) + len(elsewhere), "Shown": len(shown), "HasCountry": code != "", "Country": code, "Mine": mine,
		"Next": r.URL.RequestURI(), "NeedsYou": needsYou,
	})
}

func accountGroups(list []social.Platform, marks map[string]string, mv mailView) []accountGroup {
	var groups []accountGroup
	for _, c := range social.Categories {
		var g accountGroup
		for _, p := range list {
			if p.Category == c {
				row := accountRow{Platform: p, Steps: p.Steps(), Status: marks[p.ID]}
				if req, ok := mv.Reqs[p.ID]; ok && mv.On && history.Status(req.Status).MayHaveGone() {
					row.Mail = &req
				}
				row.CanEmail = mv.On && p.Email != nil && row.Status == history.AccountHave
				g.Rows = append(g.Rows, row)
			}
		}
		if len(g.Rows) > 0 {
			g.Category = c
			groups = append(groups, g)
		}
	}
	return groups
}

// handleAccountMark is the tick on a checklist row: have, deleted, or clear.
func (s *Server) handleAccountMark(w http.ResponseWriter, r *http.Request) {
	limitFormBody(w, r)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}
	store := s.store(w, "History store unavailable")
	if store == nil {
		return
	}
	id := chi.URLParam(r, "platformID")
	if _, ok := social.ByID(id); !ok {
		http.NotFound(w, r)
		return
	}
	status := r.FormValue("status")
	switch status {
	case "clear":
		status = ""
	case history.AccountHave, history.AccountDeleted:
	default:
		http.Error(w, "unknown status", http.StatusBadRequest)
		return
	}
	if err := store.SetAccountMark(s.activeProfile(r).ID, id, status); err != nil {
		http.Error(w, "Failed to save: "+err.Error(), http.StatusInternalServerError)
		return
	}
	next := localPath(r.FormValue("next"))
	if !strings.HasPrefix(next, "/accounts") {
		next = "/accounts"
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

// handleSettingsSocial saves the checklist choices: the on/off switch and the
// categories shown by default. from=dialog is the one-time question.
func (s *Server) handleSettingsSocial(w http.ResponseWriter, r *http.Request) {
	limitFormBody(w, r)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}
	defer s.lockConfig()()
	cfg := s.getConfig()
	if cfg == nil {
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	on := r.FormValue("enabled") == "1"
	prefs := cfg.Social
	prefs.Enabled = &on
	newCfg := *cfg
	if r.FormValue("from") != "dialog" {
		prefs.Email = r.FormValue("email") == "1"
		newCfg.Inbox.AccountReplies = r.FormValue("account_replies")
		prefs.Categories = nil
		for _, c := range r.Form["categories"] {
			if slices.Contains(social.Categories, c) && !slices.Contains(prefs.Categories, c) {
				prefs.Categories = append(prefs.Categories, c)
			}
		}
		if len(prefs.Categories) == len(social.Categories) {
			prefs.Categories = nil // all checked is the same as no limit
		}
	}
	newCfg.Social = prefs
	if err := s.saveConfig(&newCfg); err != nil {
		http.Error(w, "Failed to save configuration: "+err.Error(), http.StatusInternalServerError)
		return
	}
	s.config.Store(&newCfg)
	switch {
	case !on && r.FormValue("from") == "dialog":
		http.Redirect(w, r, "/", http.StatusSeeOther)
	case on && r.FormValue("from") == "dialog":
		http.Redirect(w, r, "/accounts", http.StatusSeeOther)
	default:
		http.Redirect(w, r, "/settings#social", http.StatusSeeOther)
	}
}

// socialCategoryChoices are the Settings checkboxes: ticked when the
// category is in the default views.
func socialCategoryChoices(prefs config.SocialPrefs) []regionChoice {
	out := make([]regionChoice, len(social.Categories))
	for i, c := range social.Categories {
		out[i] = regionChoice{Name: c, Checked: prefs.ShowsCategory(c)}
	}
	return out
}
