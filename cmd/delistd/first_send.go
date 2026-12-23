// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/template"
)

// printFirstSendNotice says what a profile's first send does. It only prints:
// send also runs unattended, so it must never wait for an answer.
func printFirstSendNotice(cfg *config.Config, p config.NamedProfile, brokers []broker.Broker, store *history.Store) {
	if n, err := store.CountSentSince(p.ID, time.Time{}); err != nil || n > 0 {
		return
	}
	emailed := 0
	for _, b := range brokers {
		if b.Email != "" {
			emailed++
		}
	}
	fields := template.LetterFields(p.Profile, cfg.RequestTemplate(p.Country), cfg.Options.MinimalDetails)
	verb := "emails"
	if cfg.Options.DryRun {
		verb = "would email"
	}
	fmt.Printf(`ℹ️  First send for this profile.
   Delistd does not know which companies hold your data. It %s every company
   in scope (%d this run) and many will reply that they hold nothing about you.
   Each letter carries: %s.
   Sent mail cannot be recalled. Some replies will need you (confirmation links,
   forms, ID requests): see 'delistd pipeline'.
   Narrow the scope with --region, --category, --broker or --list verified, or
   options.regions in the config. Preview with --dry-run.

`, verb, emailed, strings.Join(fields, ", "))
}
