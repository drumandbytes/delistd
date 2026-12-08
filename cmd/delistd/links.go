package main

import (
	"fmt"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/history"
)

// storedLink is a link a broker's reply carried, and the broker it came from.
type storedLink struct {
	BrokerID string
	URL      string
}

// storedLinksFor picks the links a command should act on: the one it was
// given, one broker's newest from the stored replies of that type, or all of
// them. The command needs at least one of direct, brokerID and pending.
// With pending, brokers whose latest stage is already doneAt or later are
// skipped, and a URL carried by several replies is returned once.
func storedLinksFor(store *history.Store, profileID, replyType, direct, brokerID string, pending bool,
	doneAt history.PipelineStatus, urlOf func(history.BrokerResponse) string, noneForBroker string) ([]storedLink, error) {
	if direct != "" {
		return []storedLink{{BrokerID: brokerID, URL: direct}}, nil
	}
	if brokerID == "" && !pending {
		return nil, fmt.Errorf("please specify --url, --broker, or --pending")
	}
	replies, err := store.GetBrokerResponses(profileID, replyType, false, 100)
	if err != nil {
		return nil, fmt.Errorf("failed to get broker responses: %w", err)
	}
	done := map[string]bool{}
	if pending && brokerID == "" {
		latest, err := store.LatestRequests(profileID)
		if err != nil {
			return nil, err
		}
		for _, l := range latest {
			if history.PipelineRank(l.PipelineStatus) >= history.PipelineRank(doneAt) {
				done[l.BrokerID] = true
			}
		}
	}
	var links []storedLink
	seen := map[storedLink]bool{}
	for _, r := range replies {
		u := urlOf(r)
		if u == "" || (brokerID != "" && r.BrokerID != brokerID) || done[r.BrokerID] {
			continue
		}
		if l := (storedLink{r.BrokerID, u}); seen[l] {
			continue
		} else {
			seen[l] = true
		}
		links = append(links, storedLink{BrokerID: r.BrokerID, URL: u})
		if brokerID != "" {
			break // the newest reply for that broker is the one to use
		}
	}
	if brokerID != "" && len(links) == 0 {
		return nil, fmt.Errorf("%s: %s", noneForBroker, brokerID)
	}
	return links, nil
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
