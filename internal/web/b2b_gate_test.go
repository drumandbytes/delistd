// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
)

func TestB2BBrokersAreOptIn(t *testing.T) {
	cfg := testConfig()
	s := newTestServer(t, cfg)
	s.brokers().Brokers = []broker.Broker{
		{ID: "acme", Name: "Acme", Email: "privacy@acme.example", Region: "eu", Category: "marketing"},
		{ID: "work-one", Name: "Work One", Email: "dsar@work.example", Region: "global", Category: "marketing", B2B: true},
	}
	check := func(name string, q brokerQuery, want int) {
		t.Helper()
		if n := len(s.listBrokers("default", q)); n != want {
			t.Errorf("%s: %d brokers, want %d", name, n, want)
		}
	}
	check("default", brokerQuery{}, 1)
	check("its own category", brokerQuery{Category: "marketing"}, 1)
	check("excluded shown", brokerQuery{ShowExcluded: true}, 2)
	check("b2b filter", brokerQuery{Category: "b2b"}, 1)
	check("explicit id", brokerQuery{Only: []string{"work-one"}}, 1)
	if n := s.brokerTotal(); n != 1 {
		t.Errorf("brokerTotal = %d, want 1", n)
	}
	if cats := s.categoryFilters(); !slices.Contains(cats, "b2b") {
		t.Errorf("category filter lacks b2b: %v", cats)
	}
	body := serve(s, sessionRequest(t, s, http.MethodGet, "/api/brokers?category=b2b", nil)).Body.String()
	if !strings.Contains(body, ">B2B</span>") {
		t.Errorf("row lacks the B2B label:\n%s", body)
	}

	cfg.Options.B2B = true
	s.config.Store(cfg)
	check("opted in", brokerQuery{}, 2)
	if n := s.brokerTotal(); n != 2 {
		t.Errorf("opted in: brokerTotal = %d, want 2", n)
	}
}

func TestHandleSettingsOptionsB2B(t *testing.T) {
	s := newTestServer(t, testConfig())
	s.configPath = filepath.Join(t.TempDir(), "config.yaml")
	form := validOptions()
	form.Set("b2b", "1")
	postOptions(t, s, form)
	if !s.getConfig().Options.B2B {
		t.Fatal("b2b not saved")
	}
	postOptions(t, s, validOptions())
	if s.getConfig().Options.B2B {
		t.Error("unticking did not clear b2b")
	}
}

func TestSetupWizardB2B(t *testing.T) {
	for _, tick := range []bool{true, false} {
		c, s := newWizardClient(t)
		if page := c.get("/setup/profile"); strings.Contains(page, `name="b2b" value="1" class="mt-1" checked`) {
			t.Error("the B2B question must start unticked")
		}
		form := url.Values{"first_name": {"Ada"}, "last_name": {"Lovelace"}, "email": {"ada@example.com"}, "country": {"Latvia"}}
		if tick {
			form.Set("b2b", "1")
		}
		c.post("/setup/profile", form)
		if page := c.get("/setup/profile"); strings.Contains(page, `name="b2b" value="1" class="mt-1" checked`) != tick {
			t.Errorf("going back lost the answer %v", tick)
		}
		c.post("/setup/email", url.Values{"manual": {"1"}})
		c.get("/setup/complete")
		cfg := s.getConfig()
		if cfg == nil || cfg.Options.B2B != tick {
			t.Errorf("ticked %v: saved config = %+v", tick, cfg)
		}
	}
}
