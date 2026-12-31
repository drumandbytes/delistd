// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Command try-snapshot builds the static click-through behind delistd.dev/try.
// It is a one-off tool for the demo site, not part of the shipped binary.
//
// Run scripts/try-snapshot/run.sh to rebuild site/static/try.
//
// seed writes a config and history.db for a fictional person, with fictional
// brokers for every reply, so nothing real is attributed to a real company.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: try-snapshot seed <dir> | capture <base-url> <out-dir>")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "seed":
		err = seed(os.Args[2])
	case "capture":
		if len(os.Args) < 4 {
			err = fmt.Errorf("capture needs <base-url> <out-dir>")
		} else {
			err = capture(os.Args[2], os.Args[3])
		}
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "try-snapshot:", err)
		os.Exit(1)
	}
}

// sentCount is how many real-list brokers the demo account has already emailed.
const sentCount = 60

type fake struct{ ID, Name, Category, Region string }

var fakes = []fake{
	{"example-people-search", "Example People Search", "people-search", "us"},
	{"sample-background-checks", "Sample Background Checks", "background-check", "us"},
	{"demo-marketing-data", "Demo Marketing Data", "marketing", "eu"},
	{"placeholder-lookup", "Placeholder Lookup", "people-search", "global"},
	{"mock-credit-leads", "Mock Credit Leads", "marketing", "us"},
	{"test-address-finder", "Test Address Finder", "people-search", "eu"},
	{"fictional-id-verify", "Fictional ID Verify", "requires-id", "global"},
	{"harbor-contact-graph", "Harbor Contact Graph", "marketing", "global"},
}

func seed(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	db, err := broker.LoadList("", "", "")
	if err != nil {
		return err
	}
	real := db.Brokers
	all := append([]broker.Broker(nil), real...)
	for _, f := range fakes {
		all = append(all, broker.Broker{ID: f.ID, Name: f.Name, Email: "privacy@" + f.ID + ".example.invalid", Website: "https://" + f.ID + ".example.invalid", Region: f.Region, Category: f.Category})
	}
	brokerPath := filepath.Join(dir, "brokers.yaml")
	if err := (&broker.BrokerDatabase{Brokers: all}).Save(brokerPath); err != nil {
		return err
	}
	enabled := true
	cfg := &config.Config{
		Profiles: []config.NamedProfile{{ID: "default", Profile: config.Profile{FirstName: "Alex", LastName: "Example", Email: "alex.example@example.invalid", Country: "DE", City: "Berlin"}}},
		Email:    config.EmailConfig{From: "alex.example@example.invalid", SMTP: config.SMTPConfig{Host: "smtp.example.invalid", Port: 587, Username: "alex.example@example.invalid"}},
		Inbox:    config.InboxConfig{Enabled: true, Server: "imap.example.invalid", Port: 993, Email: "alex.example@example.invalid", Folder: "INBOX"},
		Options:  config.Options{Template: "gdpr", BrokerFile: brokerPath, DailySendLimit: 50, NoticesSeen: []string{"update-notice"}},
		Social:   config.SocialPrefs{Enabled: &enabled},
	}
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := config.Save(cfgPath, cfg); err != nil {
		return err
	}
	st, err := history.NewStore(history.DBPathFor(cfgPath))
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()

	now := time.Now()
	add := func(id, name, email string, daysAgo int, status history.Status) error {
		return st.Add(&history.Record{ProfileID: "default", BrokerID: id, BrokerName: name, Email: email, Template: "gdpr", Status: status, SentAt: now.AddDate(0, 0, -daysAgo).Add(-time.Duration(len(id)) * time.Minute), SentMethod: "smtp"})
	}
	for i, b := range real {
		if i >= sentCount {
			break
		}
		if err := add(b.ID, b.Name, b.Email, 9+i%6, history.StatusSent); err != nil {
			return err
		}
		stage := history.PipelineAwaitingResponse
		if i%3 == 0 {
			stage = history.PipelineEmailSent
		}
		if err := st.UpdatePipelineStatus("default", b.ID, stage); err != nil {
			return err
		}
	}
	for i, f := range fakes {
		if err := add(f.ID, f.Name, "privacy@"+f.ID+".example.invalid", 8-i%3, history.StatusSent); err != nil {
			return err
		}
	}
	replies := []struct {
		f                                  fake
		kind, subject, body, form, confirm string
		review                             bool
		days                               int
	}{
		{fakes[0], "success", "Re: Erasure request", "Your data has been deleted from our systems.", "", "", false, 5},
		{fakes[1], "no_data_held", "Re: Erasure request", "We found no records matching your details.", "", "", false, 5},
		{fakes[2], "confirmation_required", "Please confirm your request", "Click the link to confirm your removal request.", "", "https://demo-marketing-data.example.invalid/confirm/abc123", false, 4},
		{fakes[3], "form_required", "Use our removal form", "We only accept removal requests through our web form.", "https://placeholder-lookup.example.invalid/optout", "", false, 4},
		{fakes[4], "rejected", "Re: Erasure request", "We cannot process this request without an account.", "", "", true, 3},
		{fakes[6], "unknown", "Re: Your message", "Thanks for contacting us. A specialist will follow up.", "", "", true, 2},
	}
	for _, r := range replies {
		err := st.AddBrokerResponse(&history.BrokerResponse{ProfileID: "default", BrokerID: r.f.ID, BrokerName: r.f.Name, ResponseType: r.kind, EmailFrom: "privacy@" + r.f.ID + ".example.invalid", EmailSubject: r.subject, EmailBody: r.body, FormURL: r.form, ConfirmURL: r.confirm, Confidence: 0.92, NeedsReview: r.review, ReceivedAt: now.AddDate(0, 0, -r.days), ProcessedAt: now.AddDate(0, 0, -r.days), CreatedAt: now.AddDate(0, 0, -r.days)})
		if err != nil {
			return err
		}
	}
	stages := map[string]history.PipelineStatus{
		fakes[0].ID: history.PipelineConfirmed, fakes[1].ID: history.PipelineNoData, fakes[2].ID: history.PipelineAwaitingConfirmation,
		fakes[3].ID: history.PipelineFormRequired, fakes[4].ID: history.PipelineRejected, fakes[5].ID: history.PipelineAwaitingResponse,
		fakes[6].ID: history.PipelineAwaitingResponse, fakes[7].ID: history.PipelineAwaitingResponse,
	}
	for id, status := range stages {
		if err := st.UpdatePipelineStatus("default", id, status); err != nil {
			return err
		}
	}
	for _, id := range []string{"facebook", "pinterest", "telegram", "x", "snapchat"} {
		if err := st.SetAccountMark("default", id, history.AccountDeleted); err != nil {
			return err
		}
	}
	for _, id := range []string{"instagram", "linkedin", "reddit"} {
		if err := st.SetAccountMark("default", id, history.AccountHave); err != nil {
			return err
		}
	}
	f := fakes[3]
	if err := st.AddPendingTask(&history.PendingTask{ProfileID: "default", BrokerID: f.ID, BrokerName: f.Name, TaskType: history.TaskManualForm, FormURL: "https://" + f.ID + ".example.invalid/optout", Status: "pending", CreatedAt: now.AddDate(0, 0, -4), Actor: "human"}); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "seeded %s\n", dir)
	return nil
}
