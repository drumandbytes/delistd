// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"slices"
	"strings"
	"unicode"

	"github.com/go-chi/chi/v5"

	"github.com/drumandbytes/delistd/internal/history"
)

// handleAPIListingCheck is `delistd listed mark` for one broker: it records
// what the person saw when they searched in their own browser. It makes no
// request to the broker and logs neither the link nor the name. The response
// re-renders the row's check block (plus the mobile one, out of band).
func (s *Server) handleAPIListingCheck(w http.ResponseWriter, r *http.Request) {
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
	limitFormBody(w, r)
	result := r.FormValue("result")
	if !history.IsCheckResult(result) {
		http.Error(w, "Unknown result", http.StatusBadRequest)
		return
	}
	note := strings.TrimSpace(strings.Map(func(c rune) rune {
		if unicode.IsControl(c) {
			return -1
		}
		return c
	}, r.FormValue("note")))
	if len([]rune(note)) > history.MaxCheckNote {
		http.Error(w, "Note is too long", http.StatusBadRequest)
		return
	}
	id := s.activeProfile(r).ID
	st, err := s.historyStore.GetBrokerStatus(id, b.ID)
	if err != nil || st.TotalSent == 0 || !slices.Contains(checkCategories, b.Category) {
		http.Error(w, "Checks are only for people-search brokers you contacted", http.StatusBadRequest)
		return
	}
	if err := s.historyStore.AddListingCheck(id, b.ID, result, note); err != nil {
		http.Error(w, "Failed to record: "+err.Error(), http.StatusInternalServerError)
		return
	}
	rows := s.listBrokers(id, brokerQuery{Only: []string{b.ID}, AllCountries: true, ShowExcluded: true})
	if len(rows) == 0 {
		http.Error(w, "Broker not found", http.StatusNotFound)
		return
	}
	s.renderPartial(w, "partials/broker-check-swap.html", rows[0])
}
