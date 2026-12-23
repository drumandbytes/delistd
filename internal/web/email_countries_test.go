// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
)

func TestEmailCountriesWeb(t *testing.T) {
	for country, want := range map[string]string{"LV": "eu@one.example", "US": ""} {
		cfg := testConfig()
		cfg.Profiles[0].Country = country
		s := newTestServer(t, cfg)
		s.brokerDB.Store(&broker.BrokerDatabase{Brokers: []broker.Broker{{ID: "one", Name: "One", Email: "eu@one.example", OptOutURL: "https://one.example/optout", EmailCountries: []string{"LV"}}}})

		rows := s.listBrokers(cfg.Profiles[0].ID, brokerQuery{})
		if len(rows) != 1 || rows[0].Email != want {
			t.Errorf("list for %s = %+v, want email %q", country, rows, want)
		}
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/brokers/one/email", nil)
		r.Host = "127.0.0.1"
		s.setupRouter().ServeHTTP(w, r)
		if got := strings.Contains(w.Body.String(), "eu@one.example"); w.Code != 200 || got != (want != "") {
			t.Errorf("email page for %s: code %d, shows the address: %v", country, w.Code, got)
		}
	}
}
