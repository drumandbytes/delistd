// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/email"
	"github.com/drumandbytes/delistd/internal/history"
	emailtmpl "github.com/drumandbytes/delistd/internal/template"
)

// selectBrokers returns the brokers named in args (unknown IDs error), else all
// matching the filters and in scope for country. Brokers without an email are kept; callers decide.
func selectBrokers(db *broker.BrokerDatabase, args, regions, categories, skip []string, country string) ([]broker.Broker, error) {
	if len(args) > 0 {
		out := make([]broker.Broker, 0, len(args))
		for _, id := range args {
			b := db.FindByID(id)
			if b == nil {
				return nil, fmt.Errorf("no broker with id %q (see `delistd list-brokers`)", id)
			}
			out = append(out, b.For(country))
		}
		return out, nil
	}

	return broker.ForCountry(db.Select(nil, regions, categories, nil, skip), country), nil
}

// letterFor is the letter a send to b gets right now: the configured request
// letter, or its follow-up (options.followup). store may be nil.
func letterFor(cfg *config.Config, store *history.Store, p config.NamedProfile, b broker.Broker) email.Letter {
	return email.ChooseLetter(store, cfg.Options.FollowUp, cfg.RequestTemplate(p.Country), p.ID, b, time.Now())
}

// manualSentRecord builds the history row for a request the user sent by hand.
func manualSentRecord(profileID string, b broker.Broker, templateName string, minimal bool) *history.Record {
	return &history.Record{
		ProfileID:  profileID,
		BrokerID:   b.ID,
		BrokerName: b.Name,
		Email:      b.Email,
		Template:   emailtmpl.ResolveName(templateName, b),
		Status:     history.StatusSent,
		SentAt:     time.Now(),
		SentMethod: "manual",
		Minimal:    minimal,
	}
}
