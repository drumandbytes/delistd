// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package evidence

import (
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	emailtmpl "github.com/drumandbytes/delistd/internal/template"
)

func TestEmailCountriesEvidence(t *testing.T) {
	engine, err := emailtmpl.NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	db := &broker.BrokerDatabase{Brokers: []broker.Broker{{ID: "one", Name: "One", Email: "eu@one.example", EmailCountries: []string{"LV"}}}}
	sent := []history.Record{{BrokerID: "one", Email: "old@one.example", Status: history.StatusSent, SentAt: time.Now()}}
	for country, want := range map[string]string{"LV": "eu@one.example", "US": "old@one.example"} {
		got := Build(config.Profile{Country: country}, sent, nil, db, engine, time.Time{}, time.Now())
		if len(got.Brokers) != 1 || got.Brokers[0].BrokerEmail != want {
			t.Errorf("evidence for %s = %+v, want address %q", country, got.Brokers, want)
		}
	}
}
