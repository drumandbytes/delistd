// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/accountmail"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/social"
	"github.com/go-chi/chi/v5"
)

const (
	sentNotRecordedMsg      = "Sent. The history could not be saved; do not send it again."
	maybeSentNotRecordedMsg = "It may have been sent, but the history could not be saved; do not send it again."
)

// accountMailPage renders the composer. A refusal from accountmail.Check is
// shown on the page instead of the form; the latest request and its replies
// show either way.
func (s *Server) accountMailPage(w http.ResponseWriter, r *http.Request, platformID, subject, body, sendErr string) {
	store := s.store(w, "History store unavailable")
	if store == nil {
		return
	}
	np := s.activeProfile(r)
	cfg := s.getConfig()
	plat, ok := social.ByID(platformID)
	if !ok {
		http.NotFound(w, r)
		return
	}
	data := map[string]interface{}{"Title": plat.Name + " - deletion email", "Platform": plat, "Error": sendErr}
	if sendErr == sentNotRecordedMsg || sendErr == maybeSentNotRecordedMsg {
		data["Error"] = ""
		data["Blocked"] = sendErr
		s.renderWithCSRF(w, r, "accounts/email.html", data)
		return
	}
	logins, _ := store.AccountLogins(np.ID)
	data["Login"] = logins[platformID]
	if reqs, _ := store.AccountRequests(np.ID); reqs[platformID].ID != 0 {
		req := reqs[platformID]
		data["Request"] = req
		data["Replies"], _ = store.AccountReplies(np.ID, platformID)
	}

	p, err := accountmail.Check(cfg, store, np, platformID)
	if err != nil {
		data["Blocked"] = err.Error()
		s.renderWithCSRF(w, r, "accounts/email.html", data)
		return
	}
	draft, _ := social.NewDraft(p, accountmail.Person(np, logins[platformID]))
	if subject == "" {
		subject, body = draft.Subject, draft.Body
	}
	from := np.Email
	emailCfg := cfg.EmailForProfile(np)
	if emailCfg.From != "" {
		from = emailCfg.From
	}
	data["To"], data["From"], data["Subject"], data["Body"], data["Missing"] = p.Email.Address, from, subject, body, draft.Missing
	data["Manual"] = cfg.IsManualSend() || !emailCfg.Configured()
	// %20 for spaces: url.Values.Encode's "+" lands in some mail clients' body literally
	q := "subject=" + template.URLQueryEscaper(subject) + "&body=" + template.URLQueryEscaper(body)
	data["MailtoURL"] = template.URL("mailto:" + url.PathEscape(p.Email.Address) + "?" + strings.ReplaceAll(q, "+", "%20")) //nolint:gosec // mailto: scheme, address comes from our own checklist data
	s.renderWithCSRF(w, r, "accounts/email.html", data)
}

func (s *Server) handleAccountEmail(w http.ResponseWriter, r *http.Request) {
	s.accountMailPage(w, r, chi.URLParam(r, "platformID"), "", "", "")
}

// handleAccountEmailSend sends the edited email (action=send) or records one
// the person sent from their own mail app (action=mark). Click only; never
// called from automation.
func (s *Server) handleAccountEmailSend(w http.ResponseWriter, r *http.Request) {
	limitFormBody(w, r)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}
	id := chi.URLParam(r, "platformID")
	store := s.store(w, "History store unavailable")
	if store == nil {
		return
	}
	np, cfg := s.activeProfile(r), s.getConfig()
	p, err := accountmail.Check(cfg, store, np, id)
	if err != nil {
		s.accountMailPage(w, r, id, "", "", err.Error())
		return
	}
	subject, body := strings.TrimSpace(r.FormValue("subject")), strings.TrimSpace(r.FormValue("body"))
	if subject == "" || body == "" || strings.ContainsAny(subject, "\r\n") {
		s.accountMailPage(w, r, id, subject, body, "Subject and message can't be empty, and the subject is one line.")
		return
	}
	var rec *history.AccountRequest
	if r.FormValue("action") == "mark" {
		_, err = accountmail.MarkSent(cfg, store, np, p, subject, body)
	} else {
		// held like the broker send, so a running send can't share the mailbox limit mid-count
		s.cycleMu.Lock()
		busy := s.cycleRunning || s.jobManager.GetActive(np.ID) != nil
		s.cycleMu.Unlock()
		if busy {
			s.accountMailPage(w, r, id, subject, body, "A send is running right now. Try again once it finishes.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		rec, err = accountmail.Send(ctx, cfg, store, email.NewSMTPSender(cfg.EmailForProfile(np).SMTP, cfg.EmailForProfile(np).From), np, p, subject, body)
	}
	if errors.Is(err, email.ErrSentNotRecorded) {
		// it went out: show the notice in place of the form so it can't be sent twice
		msg := sentNotRecordedMsg
		if rec != nil && rec.Status == string(history.StatusUnconfirmed) {
			msg = maybeSentNotRecordedMsg
		}
		s.accountMailPage(w, r, id, "", "", msg)
		return
	}
	if err != nil {
		s.accountMailPage(w, r, id, subject, body, err.Error())
		return
	}
	http.Redirect(w, r, "/accounts?view=mine", http.StatusSeeOther)
}

// handleAccountLogin saves the address or username the account was made
// under, then returns to the composer so the draft picks it up.
func (s *Server) handleAccountLogin(w http.ResponseWriter, r *http.Request) {
	limitFormBody(w, r)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}
	id := chi.URLParam(r, "platformID")
	if _, ok := social.ByID(id); !ok {
		http.NotFound(w, r)
		return
	}
	store := s.store(w, "History store unavailable")
	if store == nil {
		return
	}
	login := strings.TrimSpace(r.FormValue("login"))
	if err := store.SetAccountLogin(s.activeProfile(r).ID, id, login); err != nil {
		if errors.Is(err, history.ErrBadAccountLogin) {
			http.Error(w, "That login is too long or has a line break", http.StatusBadRequest)
			return
		}
		http.Error(w, "Failed to save: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/accounts/"+id+"/email", http.StatusSeeOther)
}
