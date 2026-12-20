// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package mcpserver

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/imaptest"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

func scanWithInbox(t *testing.T, mutate func(*config.InboxConfig)) error {
	t.Helper()
	s := testService(t)
	srv := imaptest.StartWith(t, imaptest.Options{Move: false})
	cfg, err := config.Load(s.opts.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Inbox = srv.Inbox
	mutate(&cfg.Inbox)
	if err := config.Save(s.opts.ConfigPath, cfg); err != nil {
		t.Fatal(err)
	}
	_, err = s.scan(context.Background(), emptyInput{})
	return err
}

func TestScanReportsConnectionAndFetchFailuresWithoutDetails(t *testing.T) {
	err := scanWithInbox(t, func(c *config.InboxConfig) { c.Password = "wrong-password" })
	if err == nil || err.Error() != "inbox connection failed; check Delistd's mail settings" {
		t.Errorf("bad password: %v", err)
	}
	err = scanWithInbox(t, func(c *config.InboxConfig) { c.Folder = "NoSuchFolder" })
	if err == nil || err.Error() != "could not fetch broker replies" {
		t.Errorf("missing folder: %v", err)
	}
}

func TestScanWithoutInboxAsksForSettings(t *testing.T) {
	s := testService(t)
	if _, err := s.scan(context.Background(), emptyInput{}); err == nil || !strings.Contains(err.Error(), "Inbox Monitoring") {
		t.Errorf("no inbox: %v", err)
	}
}

// The demo never reaches a relay: an approved broker gets a note, nothing is sent.
func TestDemoSendNeverSends(t *testing.T) {
	relay := smtptest.Start(t)
	s := smtpService(t, relay)
	id := beginTestBatch(t, s, prepareInput{BrokerIDs: []string{"one"}})
	s.demo = &demoState{}
	out, err := s.send(context.Background(), sendInput{id, "one"})
	if err != nil || out["outcome"] != "demo" || out["sent"] != false {
		t.Fatalf("demo send: %+v, %v", out, err)
	}
	if len(relay.Recipients()) != 0 {
		t.Fatal("demo sent mail")
	}
	if _, err := s.send(context.Background(), sendInput{id, "two"}); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Errorf("demo must still enforce batch scope: %v", err)
	}
}

// A privacy platform answers from its own domain. scan_inbox attributes the
// reply that quotes our Message-ID; list_unmatched_replies only lists the one
// that quotes nothing, and changes nothing.
func TestScanThreadsAndListsUnmatched(t *testing.T) {
	s := testService(t)
	srv := imaptest.StartWith(t, imaptest.Options{Move: false})
	cfg, err := config.Load(s.opts.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Inbox = srv.Inbox
	if err := config.Save(s.opts.ConfigPath, cfg); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	srv.DeliverWithHeaders(t, "INBOX", "noreply@m.onetrust.example", "Your request", "We have deleted your personal data from our systems.", now,
		"Message-ID: <threaded@onetrust.example>", "In-Reply-To: <sent-1@delistd.example>")
	srv.DeliverWithHeaders(t, "INBOX", "noreply@onetrust.com", "Privacy request received", "Thanks, we are looking into it.", now,
		"Message-ID: <loose@onetrust.com>")
	if err := s.store.Add(&history.Record{ProfileID: "alice", BrokerID: "one", BrokerName: "One", Email: "privacy@one.example",
		Template: "gdpr", Status: history.StatusSent, SentAt: now.Add(-time.Hour), MessageID: "<sent-1@delistd.example>"}); err != nil {
		t.Fatal(err)
	}

	out, err := s.listUnmatched(context.Background(), emptyInput{})
	if err != nil {
		t.Fatal(err)
	}
	list, _ := out["unmatched"].([]map[string]any)
	if len(list) != 1 || list[0]["message_id"] != "<loose@onetrust.com>" {
		t.Fatalf("unmatched = %+v", out)
	}
	if got, _ := s.store.GetBrokerResponses("alice", "", false, 10); len(got) != 0 {
		t.Fatalf("listing stored %d replies", len(got))
	}

	out, err = s.scan(context.Background(), emptyInput{})
	if err != nil || out["new_replies"] != 1 {
		t.Fatalf("scan = %+v, %v", out, err)
	}
	got, _ := s.store.GetBrokerResponses("alice", "", false, 10)
	if len(got) != 1 || got[0].BrokerID != "one" {
		t.Fatalf("stored = %+v", got)
	}
}
