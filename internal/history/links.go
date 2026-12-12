// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import "fmt"

// StoredLink is a link a broker's reply carried, and the broker it came from.
type StoredLink struct {
	BrokerID string
	URL      string
}

// StoredLinks picks the links a command should act on: the one it was
// given, one broker's newest from the stored replies of that type, or all of
// them. The command needs at least one of direct, brokerID and pending.
// With pending, brokers whose latest stage is already doneAt or later are
// skipped, and a URL carried by several replies is returned once.
func (s *Store) StoredLinks(profileID, replyType, direct, brokerID string, pending bool,
	doneAt PipelineStatus, urlOf func(BrokerResponse) string, noneForBroker string) ([]StoredLink, error) {
	if direct != "" {
		return []StoredLink{{BrokerID: brokerID, URL: direct}}, nil
	}
	if brokerID == "" && !pending {
		return nil, fmt.Errorf("please specify --url, --broker, or --pending")
	}
	replies, err := s.GetBrokerResponses(profileID, replyType, false, 100)
	if err != nil {
		return nil, fmt.Errorf("failed to get broker responses: %w", err)
	}
	done := map[string]bool{}
	if pending && brokerID == "" {
		latest, err := s.LatestRequests(profileID)
		if err != nil {
			return nil, err
		}
		for _, l := range latest {
			if PipelineRank(l.PipelineStatus) >= PipelineRank(doneAt) {
				done[l.BrokerID] = true
			}
		}
	}
	var links []StoredLink
	seen := map[StoredLink]bool{}
	for _, r := range replies {
		u := urlOf(r)
		if u == "" || (brokerID != "" && r.BrokerID != brokerID) || done[r.BrokerID] {
			continue
		}
		if l := (StoredLink{r.BrokerID, u}); seen[l] {
			continue
		} else {
			seen[l] = true
		}
		links = append(links, StoredLink{BrokerID: r.BrokerID, URL: u})
		if brokerID != "" {
			break // the newest reply for that broker is the one to use
		}
	}
	if brokerID != "" && len(links) == 0 {
		return nil, fmt.Errorf("%s: %s", noneForBroker, brokerID)
	}
	return links, nil
}
