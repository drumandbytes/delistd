// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	mail "github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	emailtmpl "github.com/drumandbytes/delistd/internal/template"
	"github.com/go-chi/chi/v5"
)

func (s *Server) configuredTemplate(country string) string {
	if cfg := s.getConfig(); cfg != nil {
		return cfg.RequestTemplate(country)
	}
	return "gdpr"
}

// letterFor is the letter a send to b gets now: the configured one or its
// follow-up (options.followup).
func (s *Server) letterFor(p config.NamedProfile, b broker.Broker) mail.Letter {
	follow := false
	if cfg := s.getConfig(); cfg != nil {
		follow = cfg.Options.FollowUp
	}
	return mail.ChooseLetter(s.historyStore, follow, s.configuredTemplate(p.Country), p.ID, b, time.Now())
}

// handleBrokerEmail renders the removal email for one broker so a manual-mode
// user can copy it, open it in their mail client, and mark it sent.
func (s *Server) handleBrokerEmail(w http.ResponseWriter, r *http.Request) {
	brokerID := chi.URLParam(r, "brokerID")
	b := s.brokers().FindByID(brokerID)
	// No country check: opening this page for a broker names it.
	if b == nil {
		http.NotFound(w, r)
		return
	}

	active := s.activeProfile(r)
	email, err := s.letterFor(active, *b).Render(s.tmplEngine, active.Profile, *b)
	if err != nil {
		http.Error(w, "Failed to render email: "+err.Error(), http.StatusInternalServerError)
		return
	}

	from := active.Email
	if cfg := s.getConfig(); cfg != nil {
		if emailCfg := cfg.EmailForProfile(active); emailCfg.From != "" {
			from = emailCfg.From
		}
	}

	// mailto: query params - url.Values.Encode uses "+" for spaces, which some
	// mail clients drop into the body literally; %20 is safe everywhere.
	q := "subject=" + template.URLQueryEscaper(email.Subject) + "&body=" + template.URLQueryEscaper(email.Body)
	// PathEscape keeps "@" but escapes "?", "," and ";" so the address can't add recipients or params
	mailto := "mailto:" + url.PathEscape(b.Email) + "?" + strings.ReplaceAll(q, "+", "%20")

	s.renderWithCSRF(w, r, "brokers/email.html", map[string]interface{}{
		"Title":     b.Name + " - removal email",
		"Broker":    b,
		"From":      from,
		"Subject":   email.Subject,
		"Body":      email.Body,
		"MailtoURL": template.URL(mailto), //nolint:gosec // mailto: scheme, recipient is from our own broker DB
	})
}

// handleAPIMarkSent records a manual send for one broker and returns the
// refreshed status badge (mirrors the exclude/include HTMX handlers).
func (s *Server) handleAPIMarkSent(w http.ResponseWriter, r *http.Request) {
	brokerID := chi.URLParam(r, "brokerID")
	b := s.brokers().FindByID(brokerID)
	if b == nil {
		http.Error(w, "Broker not found", http.StatusNotFound)
		return
	}
	if s.historyStore == nil {
		http.Error(w, "History database not available", http.StatusInternalServerError)
		return
	}

	rec := &history.Record{
		ProfileID:  s.activeProfile(r).ID,
		BrokerID:   b.ID,
		BrokerName: b.Name,
		Email:      b.Email,
		Template:   emailtmpl.ResolveName(s.letterFor(s.activeProfile(r), *b).Template, *b),
		Status:     history.StatusSent,
		SentAt:     time.Now(),
		SentMethod: "manual",
		Minimal:    s.tmplEngine.Minimal(),
	}
	if err := s.historyStore.Add(rec); err != nil {
		http.Error(w, "Failed to record: "+err.Error(), http.StatusInternalServerError)
		return
	}

	s.renderPartial(w, "partials/broker-status-badge.html", map[string]interface{}{
		"ID":     b.ID,
		"Status": "sent",
	})
}

// handleAPIMarkSentMany is `delistd mark-sent --region/--category/ids` with its
// --dry-run (preview=true): records every broker the filters select as sent by
// hand. Like the CLI it ignores history, so the status defaults to "all", and
// naming brokers skips the country rule.
func (s *Server) handleAPIMarkSentMany(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fail := func(code int, msg string) {
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
	}
	limitFormBody(w, r)
	active := s.activeProfile(r)
	q, errMsg := s.bulkQuery(r, "all")
	if errMsg != "" {
		fail(http.StatusBadRequest, errMsg)
		return
	}
	q.AllCountries = len(q.Only) > 0
	picked := s.listBrokers(active.ID, q)
	if len(picked) == 0 {
		fail(http.StatusBadRequest, "No brokers match.")
		return
	}
	tmpl := s.configuredTemplate(active.Country)

	if r.FormValue("preview") == "true" {
		names := make([]string, 0, 10)
		for _, b := range picked[:min(len(picked), 10)] {
			names = append(names, b.Name)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"total": len(picked), "names": names, "template": tmpl})
		return
	}
	if s.historyStore == nil {
		fail(http.StatusInternalServerError, "History database not available")
		return
	}
	recorded := 0
	for _, b := range picked {
		rec := &history.Record{
			ProfileID: active.ID, BrokerID: b.ID, BrokerName: b.Name, Email: b.Email,
			Template: emailtmpl.ResolveName(s.letterFor(active, b.Broker).Template, b.Broker), Status: history.StatusSent,
			SentAt: time.Now(), SentMethod: "manual", Minimal: s.tmplEngine.Minimal(),
		}
		if err := s.historyStore.Add(rec); err != nil {
			fail(http.StatusInternalServerError, fmt.Sprintf("Recorded %d of %d, then failed on %s: %v", recorded, len(picked), b.Name, err))
			return
		}
		recorded++
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"recorded": recorded})
}

// bouncedNote appends the person's optional note (HX-Prompt) to the default
// reason: control characters stripped, at most 200 characters.
func bouncedNote(prompt string) string {
	const base = "bounced - manually confirmed"
	note := strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, prompt))
	if rs := []rune(note); len(rs) > 200 {
		note = strings.TrimSpace(string(rs[:200]))
	}
	if note == "" {
		return base
	}
	return base + ": " + note
}

// handleAPIMarkBounced is `delistd mark-bounced` for one broker: flips the
// active profile's latest "sent" record to failed so the next send retries it.
func (s *Server) handleAPIMarkBounced(w http.ResponseWriter, r *http.Request) {
	brokerID := chi.URLParam(r, "brokerID")
	b := s.brokers().FindByID(brokerID)
	if b == nil {
		http.Error(w, "Broker not found", http.StatusNotFound)
		return
	}
	if s.historyStore == nil {
		http.Error(w, "History database not available", http.StatusInternalServerError)
		return
	}
	if _, err := s.historyStore.MarkFailed(s.activeProfile(r).ID, b.ID, bouncedNote(r.Header.Get("HX-Prompt"))); err != nil {
		http.Error(w, "Failed to record: "+err.Error(), http.StatusInternalServerError)
		return
	}
	// re-render from history: "failed", or unchanged if there was no sent record
	s.handleAPIBrokerStatus(w, r)
}

// handleBrokerNew is `delistd add-broker`: the entry goes to the user's own
// brokers file (broker.LocalPath), which update-brokers never touches.
func (s *Server) handleBrokerNew(w http.ResponseWriter, r *http.Request) {
	render := func(b broker.Broker, errors map[string]string) {
		s.renderWithCSRF(w, r, "brokers/new.html", map[string]interface{}{
			"Title":      "Add Broker",
			"Broker":     b,
			"Errors":     errors,
			"Categories": s.getUniqueCategories(),
		})
	}
	if r.Method != http.MethodPost {
		render(broker.Broker{Region: "eu"}, map[string]string{})
		return
	}
	limitFormBody(w, r)
	b := broker.Broker{
		Name:      strings.TrimSpace(r.FormValue("name")),
		Email:     strings.TrimSpace(r.FormValue("email")),
		OptOutURL: strings.TrimSpace(r.FormValue("opt_out_url")),
		Website:   strings.TrimSpace(r.FormValue("website")),
		Region:    strings.TrimSpace(r.FormValue("region")),
		Category:  strings.ToLower(strings.TrimSpace(r.FormValue("category"))),
	}
	b.ID = broker.NewID(b.Name)

	errors := map[string]string{}
	if b.ID == "" {
		errors["name"] = "Company name is required"
	} else if s.brokers().FindByID(b.ID) != nil || s.brokers().FindByName(b.Name) != nil {
		errors["name"] = "A broker with this name is already in the list"
	}
	if b.Email == "" && b.OptOutURL == "" {
		errors["email"] = "Give a privacy email or an opt-out form URL"
	}
	for _, p := range b.Problems() {
		switch {
		case strings.Contains(p, "email"):
			errors["email"] = "That doesn't look like an email address"
		case strings.Contains(p, "opt_out_url"):
			errors["opt_out_url"] = "Use a full http(s):// address"
		case strings.Contains(p, "website"):
			errors["website"] = "Use a full http(s):// address"
		case strings.Contains(p, "region"):
			errors["_"] = "Pick a region"
		}
	}
	if len(errors) > 0 {
		render(b, errors)
		return
	}

	if err := broker.SaveLocal(b); err != nil {
		render(b, map[string]string{"_": "Failed to save: " + err.Error()})
		return
	}
	if err := s.reloadBrokers(); err != nil {
		render(b, map[string]string{"_": "Saved, but reloading the list failed: " + err.Error()})
		return
	}
	http.Redirect(w, r, "/brokers?search="+url.QueryEscape(b.ID), http.StatusSeeOther)
}
