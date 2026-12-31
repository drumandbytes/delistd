// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"slices"

	"github.com/drumandbytes/delistd/internal/config"
)

const (
	sendGateMessage       = `This is your first send. <a href="/send" class="underline">Review it first</a>.`
	sendGateScheduleBlock = "Do your first send from the Brokers page before turning on automation."
)

func sendGateID(profileID string) string { return "first-send-" + profileID }

// sendGated reports whether this profile still has to go through the review
// page: it has never sent anything and has not pressed Send there.
func (s *Server) sendGated(cfg *config.Config, profileID string) bool {
	if cfg == nil || cfg.IsManualSend() || s.historyStore == nil ||
		slices.Contains(cfg.Options.NoticesSeen, sendGateID(profileID)) {
		return false
	}
	return s.neverSent(profileID)
}

// anySendGated is for automation, which sends for every profile.
func (s *Server) anySendGated(cfg *config.Config) bool {
	if cfg == nil {
		return false
	}
	return slices.ContainsFunc(cfg.GetProfiles(), func(p config.NamedProfile) bool { return s.sendGated(cfg, p.ID) })
}
