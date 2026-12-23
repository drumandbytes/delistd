// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package mcpserver

import (
	"context"
	"testing"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
)

func TestEmailCountriesMCP(t *testing.T) {
	for country, mailable := range map[string]bool{"LV": true, "US": false} {
		s := testService(t)
		cfg, err := config.Load(s.opts.ConfigPath)
		if err != nil {
			t.Fatal(err)
		}
		cfg.Profiles[0].Country = country
		db := &broker.BrokerDatabase{Brokers: []broker.Broker{{ID: "one", Name: "One", Email: "eu@one.example", Website: "https://8.8.8.8", OptOutURL: "https://8.8.8.8/form", Region: "us", EmailCountries: []string{"LV"}}}}
		if err := db.Save(cfg.Options.BrokerFile); err != nil {
			t.Fatal(err)
		}
		if err := config.Save(s.opts.ConfigPath, cfg); err != nil {
			t.Fatal(err)
		}
		if _, err := s.prepare(context.Background(), prepareInput{BrokerIDs: []string{"one"}}); (err == nil) != mailable {
			t.Errorf("prepare for %s: %v, want mailable %v", country, err, mailable)
		}
		tasks, err := s.listTasks(context.Background(), listInput{})
		if err != nil || (tasks["total"] == 0) != mailable {
			t.Errorf("tasks for %s: %v %v", country, tasks["total"], err)
		}
	}
}
