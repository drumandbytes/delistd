// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/idrefusal"
	"github.com/go-chi/chi/v5"
)

// refusalReason is why there is no letter, as a sentence the page can translate.
func refusalReason(err error) string {
	switch {
	case errors.Is(err, idrefusal.ErrNoRequest):
		return "History has no request to this broker that this reply could answer."
	case errors.Is(err, idrefusal.ErrNoLetter):
		return "There is no such letter for this kind of request yet, only for the EU and UK GDPR."
	}
	return err.Error()
}

// addRefusalDraft fills the review page's "decline to send an ID document"
// section: the exact mail that would go out, or why none can.
func (s *Server) addRefusalDraft(data map[string]interface{}, store *history.Store, np config.NamedProfile, resp *history.BrokerResponse, sendErr string) {
	data["RefusalError"] = sendErr
	cfg := s.getConfig()
	from := cfg.EmailForProfile(np)
	data["RefusalFrom"] = from.From
	data["RefusalManual"] = cfg.IsManualSend() || !from.Configured()
	b := s.brokers().FindByID(resp.BrokerID)
	if b == nil {
		data["RefusalBlocked"] = "This broker is no longer in the broker list."
		return
	}
	d, err := idrefusal.Plan(cfg, store, np, resp, b.For(np.Country))
	if err != nil {
		data["RefusalBlocked"] = refusalReason(err)
		return
	}
	data["RefusalDraft"] = d
}

// handleIDRefusal sends the letter that declines an identity document. Click
// only; automation never calls it, and the body is fixed, not editable, so the
// preview is what goes out.
func (s *Server) handleIDRefusal(w http.ResponseWriter, r *http.Request) {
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
	resp, err := store.GetBrokerResponseByID(id, np.ID)
	if err != nil || resp == nil {
		http.Error(w, "Response not found", http.StatusNotFound)
		return
	}
	fail := func(why string) { s.responsePage(w, r, reviewPage{refusalError: why}) }
	b := s.brokers().FindByID(resp.BrokerID)
	if b == nil {
		fail("This broker is no longer in the broker list.")
		return
	}
	d, err := idrefusal.Plan(cfg, store, np, resp, b.For(np.Country))
	if err != nil {
		fail(refusalReason(err))
		return
	}
	if d.Sent {
		fail(history.ErrIDRefusalSent.Error())
		return
	}
	from := cfg.EmailForProfile(np)
	if r.FormValue("by_hand") != "" {
		if err := idrefusal.MarkSent(store, d); err != nil {
			fail(err.Error())
			return
		}
		http.Redirect(w, r, "/pipeline/responses/"+chi.URLParam(r, "responseID"), http.StatusSeeOther)
		return
	}
	if cfg.IsManualSend() || !from.Configured() {
		fail("No sending account is set up (or send mode is manual): send this from your mail app.")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	if _, err := idrefusal.Send(ctx, cfg, store, email.SenderFor(cfg, from), np, d); err != nil {
		fail(err.Error())
		return
	}
	http.Redirect(w, r, "/pipeline/responses/"+chi.URLParam(r, "responseID"), http.StatusSeeOther)
}
