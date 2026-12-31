// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"context"
	"log"
	"slices"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/dataset"
)

// listNoticeID marks options.update_notice as asked: the dashboard offers it
// once and takes no for an answer.
const listNoticeID = "update-notice"

func markListNoticeAsked(o *config.Options) {
	if !slices.Contains(o.NoticesSeen, listNoticeID) {
		o.NoticesSeen = append(slices.Clone(o.NoticesSeen), listNoticeID)
	}
}

// listNotice says whether to show that newer lists are out, or to offer the
// daily check. It never connects.
func listNotice(cfg *config.Config) (newer, ask bool) {
	if cfg == nil {
		return false, false
	}
	if !cfg.Options.UpdateNotice {
		return false, !slices.Contains(cfg.Options.NoticesSeen, listNoticeID)
	}
	_, newer = broker.NewerLists()
	return newer, false
}

// refreshListNotice runs from the scheduler's minute tick; CheckForNotice
// connects at most once a day.
func (s *Server) refreshListNotice(ctx context.Context) {
	cfg := s.getConfig()
	if cfg == nil || !cfg.Options.UpdateNotice {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := broker.CheckForNotice(ctx, s.brokerUpdateURL, time.Now()); err != nil {
		log.Printf("Warning: %v", err)
	}
}

// listChange is one changed address or link on the Settings page.
type listChange struct {
	Kind                   string // added, removed or changed
	Entry, Field, Was, Now string
}

const maxListChanges = 100

// listChanges are the template fields that show what an update changes.
func listChanges(all []dataset.Change) map[string]any {
	routes := dataset.Routes(all)
	rows := make([]listChange, 0, min(len(routes), maxListChanges))
	for _, c := range routes[:min(len(routes), maxListChanges)] {
		row := listChange{Kind: "changed", Entry: c.List + "/" + c.Entry, Field: c.Field, Was: dataset.Quote(c.Was), Now: dataset.Quote(c.Now)}
		switch {
		case c.Field != "":
		case c.Was == "":
			row.Kind, row.Was = "added", ""
		default:
			row.Kind, row.Now = "removed", ""
		}
		rows = append(rows, row)
	}
	return map[string]any{"ListChanges": rows, "ListChangesTotal": len(routes), "ListChangesMore": len(routes) - len(rows)}
}
