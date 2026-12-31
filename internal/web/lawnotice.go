// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"slices"
	"strings"

	"github.com/drumandbytes/delistd/internal/config"
)

// lawNotice is the banner telling a user their requests now cite their own
// country's law instead of GDPR, until they dismiss it.
type lawNotice struct{ ID, Template, Law string }

func lawNoticeFor(cfg *config.Config, p config.NamedProfile) *lawNotice {
	if cfg == nil {
		return nil
	}
	t := cfg.RequestTemplate(p.Country)
	law, ok := config.LookupLaw(t)
	id := "law-" + t
	if !ok || slices.Contains(cfg.Options.NoticesSeen, id) {
		return nil
	}
	return &lawNotice{ID: id, Template: t, Law: law.Name}
}

// handleAPIAckNotice dismisses a notice; keep_gdpr=1 also keeps the GDPR letter.
func (s *Server) handleAPIAckNotice(w http.ResponseWriter, r *http.Request) {
	limitFormBody(w, r)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	id := r.FormValue("id")
	if id == listNoticeID {
		s.answerListNotice(w, r)
		return
	}
	if _, ok := config.LookupLaw(strings.TrimPrefix(id, "law-")); !ok || !strings.HasPrefix(id, "law-") {
		http.Error(w, "unknown notice", http.StatusBadRequest)
		return
	}
	defer s.lockConfig()()
	if cfg := s.getConfig(); cfg != nil {
		newCfg := *cfg
		if !slices.Contains(newCfg.Options.NoticesSeen, id) {
			newCfg.Options.NoticesSeen = append(slices.Clone(newCfg.Options.NoticesSeen), id)
		}
		if r.FormValue("keep_gdpr") != "" {
			newCfg.Options.NoLocalLaw = true
		}
		if err := s.saveConfig(&newCfg); err != nil {
			http.Error(w, "failed to save configuration: "+err.Error(), http.StatusInternalServerError)
			return
		}
		s.config.Store(&newCfg)
	}
	redirect := localPath(r.FormValue("redirect"))
	if redirect == "" {
		redirect = "/"
	}
	http.Redirect(w, r, redirect, http.StatusSeeOther)
}

// answerListNotice stores the answer to the dashboard's one-time question.
func (s *Server) answerListNotice(w http.ResponseWriter, r *http.Request) {
	defer s.lockConfig()()
	if cfg := s.getConfig(); cfg != nil {
		newCfg := *cfg
		markListNoticeAsked(&newCfg.Options)
		newCfg.Options.UpdateNotice = r.FormValue("enable") == "1"
		if err := s.saveConfig(&newCfg); err != nil {
			http.Error(w, "failed to save configuration: "+err.Error(), http.StatusInternalServerError)
			return
		}
		s.config.Store(&newCfg)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
