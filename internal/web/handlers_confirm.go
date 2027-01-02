// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"time"

	"github.com/drumandbytes/delistd/internal/browser"
	"github.com/drumandbytes/delistd/internal/history"
)

// confirmGap is the pause between links in a bulk run, so a broker is not hit in a burst.
const confirmGap = time.Second

// confirmHandlerFor lets a link go only to the broker it came from (and every
// redirect hop too); the browser package enforces https and public addresses.
func (s *Server) confirmHandlerFor(brokerID string) *browser.ConfirmationHandler {
	var domains []string
	for _, b := range s.brokers().Brokers {
		if b.ID == brokerID {
			domains = append(domains, b.Domains()...)
		}
	}
	return browser.NewConfirmationHandler(domains)
}

// openConfirmLink opens one stored link and settles the broker's pipeline stage
// the way `delistd confirm` does. msg is plain text for a person.
func (s *Server) openConfirmLink(profileID string, link history.StoredLink) (ok bool, msg string) {
	rep := s.confirmHandlerFor(link.BrokerID).Confirm(link.URL, true)
	switch {
	case rep.Err != nil:
		return false, fmt.Sprintf("%s: the link was not opened: %v", link.BrokerID, rep.Err)
	case rep.Undecided:
		return false, fmt.Sprintf("%s: the page did not say whether it worked. Open the link yourself to check.", link.BrokerID)
	case rep.Success:
		_ = s.historyStore.UpdatePipelineStatus(profileID, link.BrokerID, history.PipelineConfirmed)
		return true, fmt.Sprintf("%s: confirmed.", link.BrokerID)
	}
	_ = s.historyStore.UpdatePipelineStatus(profileID, link.BrokerID, history.PipelineFailed)
	return false, fmt.Sprintf("%s: %s.", link.BrokerID, rep.Status)
}

func confirmAlert(ok bool, text string) string {
	class := "alert-error"
	if ok {
		class = "alert-success"
	}
	return `<div class="alert ` + class + `" role="status">` + template.HTMLEscapeString(text) + `</div>`
}

// handleAPIResponseConfirm is `delistd confirm --broker` for one stored reply:
// it opens the link that reply carried.
func (s *Server) handleAPIResponseConfirm(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(r, "responseID")
	if !ok {
		http.Error(w, "Response not found", http.StatusNotFound)
		return
	}
	store := s.store(w, "Database not available")
	if store == nil {
		return
	}
	profileID := s.activeProfile(r).ID
	resp, err := store.GetBrokerResponseByID(id, profileID)
	if err != nil || resp == nil {
		http.Error(w, "Response not found", http.StatusNotFound)
		return
	}
	if resp.ConfirmURL == "" {
		writeFragment(w, http.StatusBadRequest, confirmAlert(false, "This reply carries no confirmation link."))
		return
	}
	done, msg := s.openConfirmLink(profileID, history.StoredLink{BrokerID: resp.BrokerID, URL: resp.ConfirmURL})
	writeFragment(w, http.StatusOK, confirmAlert(done, msg))
}

// handleAPIConfirmPending is `delistd confirm --pending`: it opens every
// confirmation link still waiting, one at a time.
func (s *Server) handleAPIConfirmPending(w http.ResponseWriter, r *http.Request) {
	store := s.store(w, "Database not available")
	if store == nil {
		return
	}
	profileID := s.activeProfile(r).ID
	links, err := store.StoredLinks(profileID, "confirmation_required", "", "", true, history.PipelineConfirmed,
		func(r history.BrokerResponse) string { return r.ConfirmURL }, "")
	if err != nil {
		http.Error(w, "Could not read the waiting links: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if len(links) == 0 {
		writeFragment(w, http.StatusOK, confirmAlert(true, "No confirmation links are waiting."))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	var out string
	confirmed := 0
	for i, l := range links {
		if i > 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(confirmGap):
			}
		}
		done, msg := s.openConfirmLink(profileID, l)
		if done {
			confirmed++
		}
		out += confirmAlert(done, msg)
	}
	w.Header().Set("HX-Trigger", "tasks-changed")
	summary := fmt.Sprintf("%d of %d confirmation links confirmed.", confirmed, len(links))
	writeFragment(w, http.StatusOK, confirmAlert(confirmed == len(links), summary)+out)
}
