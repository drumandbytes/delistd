// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package mcpserver

import (
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
)

// The same form must never reach an agent twice: a pending task, a reply that
// links to it and a form-only broker entry collapse to one task, and a
// completed task still hides the reply and broker entry that point at its URL.
func TestTasksDeduplicateByBrokerAndURL(t *testing.T) {
	s := testService(t)
	const formURL = "https://8.8.8.8/form"
	db := &broker.BrokerDatabase{Brokers: []broker.Broker{
		{ID: "formonly", Name: "Form Only", OptOutURL: formURL},
		{ID: "emailed", Name: "Emailed", Email: "privacy@emailed.example", OptOutURL: "https://8.8.8.8/other"},
		{ID: "usonly", Name: "US Only", OptOutURL: "https://8.8.8.8/us", Countries: []string{"US"}},
		{ID: "done", Name: "Done", OptOutURL: "https://8.8.8.8/done"},
	}}
	now := time.Now()
	if err := s.store.AddPendingTask(&history.PendingTask{ProfileID: "alice", BrokerID: "formonly", BrokerName: "Form Only", TaskType: history.TaskManualForm, FormURL: formURL, Status: "pending"}); err != nil {
		t.Fatal(err)
	}
	completed := &history.PendingTask{ProfileID: "alice", BrokerID: "done", BrokerName: "Done", TaskType: history.TaskManualForm, FormURL: "https://8.8.8.8/done", Status: "pending"}
	if err := s.store.AddPendingTask(completed); err != nil {
		t.Fatal(err)
	}
	if err := s.store.CompletePendingTask(completed.ID, "alice", "completed"); err != nil {
		t.Fatal(err)
	}
	for _, r := range []history.BrokerResponse{
		{ProfileID: "alice", BrokerID: "formonly", BrokerName: "Form Only", ResponseType: "form_required", FormURL: formURL, ReceivedAt: now},
		{ProfileID: "alice", BrokerID: "done", BrokerName: "Done", ResponseType: "form_required", FormURL: "https://8.8.8.8/done", ReceivedAt: now},
		{ProfileID: "alice", BrokerID: "other", BrokerName: "Other", ResponseType: "form_required", FormURL: "https://8.8.8.8/reply-only", ReceivedAt: now},
		{ProfileID: "alice", BrokerID: "nolink", BrokerName: "No Link", ResponseType: "other", ReceivedAt: now},
	} {
		if err := s.store.AddBrokerResponse(&r); err != nil {
			t.Fatal(err)
		}
	}

	got, err := s.tasks(config.NamedProfile{ID: "alice", Profile: config.Profile{Country: "DE"}}, db)
	if err != nil {
		t.Fatal(err)
	}
	urls := map[string]int{}
	for _, tk := range got {
		urls[tk.URL]++
	}
	for _, tc := range []struct {
		url  string
		want int
	}{
		{formURL, 1},                      // pending + reply + broker entry
		{"https://8.8.8.8/reply-only", 1}, // only a reply links it
		{"https://8.8.8.8/done", 0},       // completed: neither the reply nor the broker re-offers it
		{"https://8.8.8.8/other", 0},      // the broker has an email address: no form task
		{"https://8.8.8.8/us", 0},         // does not apply in DE
	} {
		if urls[tc.url] != tc.want {
			t.Errorf("%s offered %d times, want %d (all: %v)", tc.url, urls[tc.url], tc.want, urls)
		}
	}
	if len(got) != 2 {
		t.Errorf("got %d tasks, want 2: %+v", len(got), got)
	}
}
