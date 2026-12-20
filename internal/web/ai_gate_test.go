// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
)

func TestAIProvidersAreOptIn(t *testing.T) {
	cfg := testConfig()
	s := newTestServer(t, cfg)
	s.brokers().Brokers = []broker.Broker{
		{ID: "acme", Name: "Acme", Email: "privacy@acme.example", Region: "eu"},
		{ID: "ai-one", Name: "Ai One", Email: "dsar@ai.example", Region: "global", Category: "ai-provider"},
	}
	ids := func(q brokerQuery) int { return len(s.listBrokers("default", q)) }

	if n := ids(brokerQuery{}); n != 1 {
		t.Errorf("default list has %d brokers, want 1 (AI providers hidden)", n)
	}
	if n := ids(brokerQuery{ShowExcluded: true}); n != 2 {
		t.Errorf("with excluded shown: %d, want 2", n)
	}
	if n := s.brokerTotal(); n != 1 {
		t.Errorf("brokerTotal = %d, want 1", n)
	}
	if st := s.getStats("default"); st.TotalBrokers != 1 {
		t.Errorf("stats total = %d", st.TotalBrokers)
	}
	if n := ids(brokerQuery{Category: "ai-provider"}); n != 1 {
		t.Errorf("explicit category filter: %d, want 1", n)
	}
	if n := ids(brokerQuery{Only: []string{"ai-one"}}); n != 1 {
		t.Errorf("explicit id: %d, want 1", n)
	}

	cfg.Options.AIProviders = true
	s.config.Store(cfg)
	if n := ids(brokerQuery{}); n != 2 || s.brokerTotal() != 2 {
		t.Errorf("opted in: list %d total %d, want 2", n, s.brokerTotal())
	}
}
