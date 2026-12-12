// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package mcpserver

import (
	"context"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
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
	if err != nil || out["demo"] != true || out["sent"] != false {
		t.Fatalf("demo send: %+v, %v", out, err)
	}
	if len(relay.Recipients()) != 0 {
		t.Fatal("demo sent mail")
	}
	if _, err := s.send(context.Background(), sendInput{id, "two"}); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Errorf("demo must still enforce batch scope: %v", err)
	}
}
