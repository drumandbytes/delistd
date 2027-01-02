// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"net/http"
	"time"

	"github.com/drumandbytes/delistd/internal/adidreply"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/go-chi/chi/v5"
)

// addAdIDDraft fills the review page's "reply with advertising ID" section:
// the exact mail that would go out, or why none can.
func (s *Server) addAdIDDraft(data map[string]interface{}, store *history.Store, np config.NamedProfile, resp *history.BrokerResponse, label, sendErr string) {
	if label == "" && len(np.AdvertisingIDs) > 0 {
		label = np.AdvertisingIDs[0].Label // the page has a device picker, so it starts on the first
	}
	data["AdIDLabels"] = np.AdvertisingIDs
	data["AdIDLabel"] = label
	data["AdIDError"] = sendErr
	cfg := s.getConfig()
	from := cfg.EmailForProfile(np)
	data["AdIDFrom"] = from.From
	data["AdIDManual"] = cfg.IsManualSend() || !from.Configured()
	b := s.brokers().FindByID(resp.BrokerID)
	if b == nil {
		data["AdIDBlocked"] = "This broker is no longer in the broker list."
		return
	}
	d, err := adidreply.Plan(store, np, resp, b.For(np.Country), label)
	if err != nil {
		data["AdIDBlocked"] = err.Error()
		return
	}
	data["AdIDDraft"] = d
}

// handleAdIDReply sends the advertising-ID reply for one stored reply. Click
// only; automation never calls it, and the body is fixed, not editable, so the
// preview is what goes out.
func (s *Server) handleAdIDReply(w http.ResponseWriter, r *http.Request) {
	limitFormBody(w, r)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}
	id, ok := urlID(r, "responseID")
	if !ok {
		http.Error(w, "Response not found", http.StatusNotFound)
		return
	}
	store := s.store(w, "History store unavailable")
	if store == nil {
		return
	}
	np, cfg := s.activeProfile(r), s.getConfig()
	label := r.FormValue("label")
	resp, err := store.GetBrokerResponseByID(id, np.ID)
	if err != nil || resp == nil {
		http.Error(w, "Response not found", http.StatusNotFound)
		return
	}
	b := s.brokers().FindByID(resp.BrokerID)
	if b == nil {
		s.responsePage(w, r, reviewPage{label: label, adIDError: "This broker is no longer in the broker list."})
		return
	}
	d, err := adidreply.Plan(store, np, resp, b.For(np.Country), label)
	if err != nil {
		s.responsePage(w, r, reviewPage{label: label, adIDError: err.Error()})
		return
	}
	if d.Sent {
		s.responsePage(w, r, reviewPage{label: label, adIDError: history.ErrAdIDReplySent.Error()})
		return
	}
	if cfg.IsManualSend() || !cfg.EmailForProfile(np).Configured() {
		s.responsePage(w, r, reviewPage{label: label, adIDError: "No sending account is set up (or send mode is manual): send this from your mail app."})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	from := cfg.EmailForProfile(np)
	if _, err := adidreply.Send(ctx, cfg, store, email.NewSMTPSender(from.SMTP, from.From), np, d); err != nil {
		s.responsePage(w, r, reviewPage{label: label, adIDError: err.Error()})
		return
	}
	http.Redirect(w, r, "/pipeline/responses/"+chi.URLParam(r, "responseID"), http.StatusSeeOther)
}
