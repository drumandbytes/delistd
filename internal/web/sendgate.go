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
	"github.com/drumandbytes/delistd/internal/country"
	"github.com/drumandbytes/delistd/internal/template"
)

const (
	sendGateMessage       = "Confirm “Before your first send” on the Brokers page first."
	sendGateScheduleBlock = "Confirm “Before your first send” on the Brokers page before turning on automation."
)

func sendGateID(profileID string) string { return "first-send-" + profileID }

// sendGated reports whether this profile still has to confirm what sending does:
// it has never sent anything and has not confirmed.
func (s *Server) sendGated(cfg *config.Config, profileID string) bool {
	if cfg == nil || cfg.IsManualSend() || s.historyStore == nil ||
		slices.Contains(cfg.Options.NoticesSeen, sendGateID(profileID)) {
		return false
	}
	n, err := s.historyStore.CountSentSince(profileID, time.Time{})
	return err == nil && n == 0
}

// anySendGated is for automation, which sends for every profile.
func (s *Server) anySendGated(cfg *config.Config) bool {
	if cfg == nil {
		return false
	}
	return slices.ContainsFunc(cfg.GetProfiles(), func(p config.NamedProfile) bool { return s.sendGated(cfg, p.ID) })
}

// sendGate is what the card on the Brokers page shows.
type sendGate struct {
	Fields            []string
	Total, DailyLimit int
	Region            int  // companies with only European and worldwide brokers
	Now               int  // companies the current settings reach
	EUPicked          bool // the settings already say European and worldwide only
	Choices           bool // the options are shared by all profiles, so only a single profile picks them here
	AskScope          bool
	// The verified list, offered as a smaller first send; zero hides the offer.
	Verified, VerifiedRegion int
	verified                 *broker.BrokerDatabase
	Minimal                  bool
}

func (s *Server) sendGateFor(cfg *config.Config, p config.NamedProfile) *sendGate {
	if !s.sendGated(cfg, p.ID) {
		return nil
	}
	eu := broker.Set([]string{"eu"})
	g := &sendGate{
		Fields:     template.LetterFields(p.Profile, cfg.RequestTemplate(p.Country), cfg.Options.MinimalDetails),
		DailyLimit: effectiveDailyLimit(cfg),
		Choices:    len(cfg.GetProfiles()) == 1,
		Minimal:    cfg.Options.MinimalDetails,
		EUPicked:   broker.EUOnly(cfg.Options.Regions),
	}
	for _, b := range s.listBrokers(p.ID, brokerQuery{Status: "eligible", AnyRegion: g.EUPicked}) {
		if strings.TrimSpace(b.Email) == "" {
			continue
		}
		g.Total++
		if b.InRegions(eu) {
			g.Region++
		}
	}
	g.Now = g.Total
	if g.EUPicked {
		g.Now = g.Region
	}
	code, _ := country.Code(p.Country)
	undecided := regionNoteFor(s.brokers(), cfg, p.Country) != nil || (g.EUPicked && code != "US")
	g.AskScope = g.Choices && undecided && g.Region != g.Total
	if g.Choices && s.BrokerOverride == "" && cfg.Options.BrokerFile == "" && !strings.EqualFold(cfg.Options.BrokerList, "verified") {
		if db, err := broker.LoadList("", "", "verified"); err == nil {
			g.verified = db
			for _, b := range s.listBrokers(p.ID, brokerQuery{Status: "eligible", AnyRegion: g.EUPicked, From: db.Brokers}) {
				if strings.TrimSpace(b.Email) == "" {
					continue
				}
				g.Verified++
				if b.InRegions(eu) {
					g.VerifiedRegion++
				}
			}
		}
	}
	return g
}

// handleAPISendGate records that the active profile has read the card, with the
// scope picked on it.
func (s *Server) handleAPISendGate(w http.ResponseWriter, r *http.Request) {
	limitFormBody(w, r)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	active := s.activeProfile(r)
	defer s.lockConfig()()
	cfg := s.getConfig()
	if gate := s.sendGateFor(cfg, active); gate != nil {
		scope := r.FormValue("scope")
		if gate.AskScope && scope != "eu" && scope != "all" {
			http.Error(w, "choose who gets your requests", http.StatusBadRequest)
			return
		}
		newCfg := *cfg
		newCfg.Options.NoticesSeen = append(slices.Clone(newCfg.Options.NoticesSeen), sendGateID(active.ID))
		if gate.AskScope {
			newCfg.Options.Regions = nil
			if scope == "eu" {
				newCfg.Options.Regions = []string{"eu"}
			}
		}
		if gate.Choices {
			newCfg.Options.MinimalDetails = r.FormValue("minimal_details") != ""
		}
		startSmall := gate.Verified > 0 && r.FormValue("start_small") != ""
		if startSmall {
			newCfg.Options.BrokerList = "verified"
		}
		if err := s.saveConfig(&newCfg); err != nil {
			http.Error(w, "failed to save configuration: "+err.Error(), http.StatusInternalServerError)
			return
		}
		s.config.Store(&newCfg)
		if startSmall {
			s.brokerDB.Store(gate.verified)
		}
	}
	http.Redirect(w, r, "/brokers", http.StatusSeeOther)
}
