// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/history"
)

type storedLink = history.StoredLink

// storedLinksFor is history.StoredLinks: the links a command should act on.
func storedLinksFor(store *history.Store, profileID, replyType, direct, brokerID string, pending bool,
	doneAt history.PipelineStatus, urlOf func(history.BrokerResponse) string, noneForBroker string) ([]storedLink, error) {
	return store.StoredLinks(profileID, replyType, direct, brokerID, pending, doneAt, urlOf, noneForBroker)
}

// domainsFor is the allowlist for one stored link: its own broker's domains.
// A link typed on the command line has no broker and may go to any known one.
func domainsFor(db *broker.BrokerDatabase, brokerID string) []string {
	var out []string
	for _, b := range db.Brokers {
		if brokerID == "" || b.ID == brokerID {
			out = append(out, b.Domains()...)
		}
	}
	return out
}
