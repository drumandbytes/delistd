// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package bounces

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/imaptest"
	"github.com/drumandbytes/delistd/internal/testenv"
)

func testBrokers() *broker.BrokerDatabase {
	return &broker.BrokerDatabase{Brokers: []broker.Broker{
		{ID: "acme", Name: "Acme", Email: "privacy@acme.example", Region: "us"},
		{ID: "globex", Name: "Globex", Email: "dpo@globex.example", Region: "eu"},
	}}
}

func deliverNDR(t *testing.T, srv *imaptest.Server, addr string) {
	t.Helper()
	srv.DeliverWithHeaders(t, "INBOX", "Mail Delivery Subsystem <mailer-daemon@mx.example>", "Delivery Status Notification (Failure)",
		"Delivery to the following recipient failed permanently: "+addr, time.Now(), "Authentication-Results: mx.example; dmarc=pass header.from=mx.example")
}

// A bounce nobody vouched for must never get a working address dead-listed.
func TestScanDoesNotTrustUnauthenticatedBounces(t *testing.T) {
	srv := imaptest.StartWith(t, imaptest.Options{})
	srv.Deliver(t, "INBOX", "Mail Delivery Subsystem <mailer-daemon@mx.example>", "Delivery Status Notification (Failure)",
		"Delivery to the following recipient failed permanently: privacy@acme.example")
	rep, err := Scan(context.Background(), []config.InboxConfig{srv.Inbox}, testBrokers(), map[string]bool{"acme": true}, 30)
	if err != nil || len(rep.Items) != 1 || rep.Items[0].Kind != Unverified || len(rep.Dead()) != 0 {
		t.Fatalf("%+v %v", rep, err)
	}
}

// An ordinary MTA's NDR has no Authentication-Results, but it quotes the
// Message-ID of the mail we sent; --include-unverified accepts the rest.
func TestScanVerifiesBounceByQuotedMessageID(t *testing.T) {
	srv := imaptest.StartWith(t, imaptest.Options{})
	ndr := func(id string) {
		srv.Deliver(t, "INBOX", "Mail Delivery Subsystem <mailer-daemon@mx.example>", "Delivery Status Notification (Failure)",
			"Delivery to the following recipient failed permanently: privacy@acme.example\r\n\r\nMessage-ID: "+id+"\r\nSubject: Erasure request")
	}
	ndr("<ours-1@delistd.example>")
	ours := func(brokerID string, ids []string) bool {
		return brokerID == "acme" && len(ids) == 1 && ids[0] == "<ours-1@delistd.example>"
	}
	sent := map[string]bool{"acme": true}
	rep, err := Scan(context.Background(), []config.InboxConfig{srv.Inbox}, testBrokers(), sent, 30, WithSentLookup(ours))
	if err != nil || len(rep.Dead()) != 1 {
		t.Fatalf("quoted id of our mail should verify: %+v %v", rep, err)
	}
	// a forger who has not seen our mail cannot quote its id
	forged := imaptest.StartWith(t, imaptest.Options{})
	forged.Deliver(t, "INBOX", "Mail Delivery Subsystem <mailer-daemon@mx.example>", "Delivery Status Notification (Failure)",
		"Delivery to the following recipient failed permanently: privacy@acme.example\r\n\r\nMessage-ID: <guess@evil.example>")
	rep, err = Scan(context.Background(), []config.InboxConfig{forged.Inbox}, testBrokers(), sent, 30, WithSentLookup(ours))
	if err != nil || len(rep.Dead()) != 0 || rep.Items[0].Kind != Unverified {
		t.Fatalf("unknown id verified: %+v %v", rep, err)
	}
	rep, err = Scan(context.Background(), []config.InboxConfig{forged.Inbox}, testBrokers(), sent, 30, IncludeUnverified())
	if err != nil || len(rep.Dead()) != 1 {
		t.Fatalf("--include-unverified: %+v %v", rep, err)
	}
}

// The usual NDR names the address and the original only in its report parts.
func TestScanVerifiesBounceByAttachedOriginal(t *testing.T) {
	srv := imaptest.StartWith(t, imaptest.Options{})
	for _, id := range []string{"<ours-1@delistd.example>", "<guess@evil.example>"} {
		raw := "From: Mail Delivery Subsystem <mailer-daemon@mx.example>\r\nSubject: Undeliverable\r\nDate: " + time.Now().Format(time.RFC1123Z) +
			"\r\nMIME-Version: 1.0\r\nContent-Type: multipart/report; report-type=delivery-status; boundary=B\r\n\r\n--B\r\nContent-Type: text/plain\r\n\r\nDelivery failed.\r\n" +
			"--B\r\nContent-Type: message/delivery-status\r\n\r\nReporting-MTA: dns; mx.example\r\n\r\nFinal-Recipient: rfc822; privacy@acme.example\r\nAction: failed\r\n" +
			"\r\n--B\r\nContent-Type: message/rfc822\r\n\r\nMessage-ID: " + id + "\r\nSubject: Erasure request\r\n\r\nHello\r\n--B--\r\n"
		if err := srv.Mailbox(t, "INBOX").CreateMessage(nil, time.Now(), strings.NewReader(raw)); err != nil {
			t.Fatal(err)
		}
	}
	ours := func(brokerID string, ids []string) bool {
		return brokerID == "acme" && slices.Contains(ids, "<ours-1@delistd.example>")
	}
	rep, err := Scan(context.Background(), []config.InboxConfig{srv.Inbox}, testBrokers(), map[string]bool{"acme": true}, 30, WithSentLookup(ours))
	if err != nil || len(rep.Items) != 2 || rep.Items[0].Kind != Dead || rep.Items[1].Kind != Unverified {
		t.Fatalf("want ours dead and the forged one unverified: %+v %v", rep, err)
	}
}

func TestScanSortsBounces(t *testing.T) {
	srv := imaptest.StartWith(t, imaptest.Options{Move: false})
	srv.Inbox.AuthServerID = "mx.example" // 127.0.0.1 has no domain of its own
	deliverNDR(t, srv, "privacy@acme.example")
	deliverNDR(t, srv, "privacy@acme.example") // the same address twice
	deliverNDR(t, srv, "dpo@globex.example")   // never emailed
	deliverNDR(t, srv, "nobody@unknown.example")
	srv.Deliver(t, "INBOX", "postmaster@mx.example", "Undeliverable", "sorry")

	rep, err := Scan(context.Background(), []config.InboxConfig{srv.Inbox}, testBrokers(), map[string]bool{"acme": true}, 30)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Total != 5 {
		t.Fatalf("total = %d, want 5", rep.Total)
	}
	counts := map[Kind]int{}
	for _, it := range rep.Items {
		counts[it.Kind]++
	}
	if counts[Dead] != 2 || counts[NeverSent] != 1 || counts[NotInList] != 1 || counts[NoRecipient] != 1 {
		t.Errorf("kinds = %v", counts)
	}
	if dead := rep.Dead(); len(dead) != 1 || dead[0].Email != "privacy@acme.example" {
		t.Errorf("Dead() = %+v (want the duplicate collapsed)", dead)
	}
}

func TestScanFailsWhenInboxUnreachable(t *testing.T) {
	_, err := Scan(context.Background(), []config.InboxConfig{{Enabled: true, Server: "127.0.0.1", Port: 1, Email: "a", Password: "p"}}, testBrokers(), nil, 30)
	if err == nil || !strings.Contains(err.Error(), "failed to connect") {
		t.Errorf("err = %v", err)
	}
}

func TestClearEditsTheMaintainedListAndKeepsABackup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "brokers.yaml")
	if err := testBrokers().Save(path); err != nil {
		t.Fatal(err)
	}
	dead := []Item{{Kind: Dead, Email: "privacy@acme.example", Subject: "bounce", Broker: testBrokers().Brokers[0]}}
	cleared, err := Clear(path, dead)
	if err != nil || len(cleared) != 1 {
		t.Fatalf("Clear = %v, %v", cleared, err)
	}
	db, _ := broker.LoadFromFile(path)
	if acme := db.FindByID("acme"); acme.Email != "" || !strings.Contains(acme.Notes, "undeliverable") {
		t.Errorf("acme = %+v", acme)
	}
	if again, _ := Clear(path, dead); len(again) != 0 {
		t.Error("an already cleared address must not be cleared twice")
	}
	if _, err := Clear(filepath.Join(t.TempDir(), "missing.yaml"), dead); err == nil {
		t.Error("a missing list must be an error")
	}
}

func TestClearWithoutAListRecordsTheDeadAddress(t *testing.T) {
	testenv.SetHome(t, t.TempDir())
	// A broker from the shipped list, so Clear finds it by email.
	shipped, err := broker.Load("")
	if err != nil {
		t.Fatal(err)
	}
	var target broker.Broker
	for _, b := range shipped.Brokers {
		if b.Email != "" {
			target = b
			break
		}
	}
	cleared, err := Clear("", []Item{{Kind: Dead, Email: target.Email, Subject: "bounce", Broker: target}})
	if err != nil || len(cleared) != 1 {
		t.Fatalf("Clear = %v, %v", cleared, err)
	}
	if local, _ := broker.LoadLocal(); len(local.Brokers) != 0 {
		t.Errorf("Clear must not pin a copy of the entry, got %+v", local.Brokers)
	}
	db, err := broker.Load("")
	if err != nil {
		t.Fatal(err)
	}
	if b := db.FindByID(target.ID); b.Email != "" || !strings.Contains(b.Notes, "undeliverable") {
		t.Errorf("dead address not applied on load: %+v", b)
	}
	if again, _ := Clear("", []Item{{Kind: Dead, Email: target.Email, Subject: "bounce"}}); len(again) != 0 {
		t.Error("an already cleared address must not be cleared twice")
	}
}

func TestEverSentCoversEveryProfile(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	for profile, id := range map[string]string{"a": "acme", "b": "globex"} {
		if err := store.Add(&history.Record{ProfileID: profile, BrokerID: id, BrokerName: id, Email: id + "@x.example", Template: "gdpr", Status: history.StatusSent, SentAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	cfg := &config.Config{Profiles: []config.NamedProfile{{ID: "a"}, {ID: "b"}}}
	got := EverSent(cfg, store)
	if !got["acme"] || !got["globex"] || len(got) != 2 {
		t.Errorf("EverSent = %v", got)
	}
	_ = store.Close()
	if got := EverSent(cfg, store); len(got) != 0 {
		t.Errorf("a broken store must yield nothing, got %v", got)
	}
}

func skipWithoutPermissions(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permissions and a non-root user")
	}
}

func TestClearReportsSaveFailures(t *testing.T) {
	skipWithoutPermissions(t)
	shipped, err := broker.Load("")
	if err != nil {
		t.Fatal(err)
	}
	var target broker.Broker
	for _, b := range shipped.Brokers {
		if b.Email != "" {
			target = b
			break
		}
	}
	dead := []Item{{Kind: Dead, Email: target.Email, Subject: "bounce", Broker: target}}

	// The user's own entries can't be written: their folder is read-only.
	home := t.TempDir()
	delistdDir := filepath.Join(home, ".delistd")
	if err := os.MkdirAll(delistdDir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(delistdDir, 0o700) }) //nolint:gosec // test fixture
	testenv.SetHome(t, home)
	if _, err := Clear("", dead); err == nil || !strings.Contains(err.Error(), "failed to save") {
		t.Errorf("unwritable user entries: %v", err)
	}

	// The maintained list can't be saved: its directory is read-only.
	dir := t.TempDir()
	path := filepath.Join(dir, "brokers.yaml")
	if err := testBrokers().Save(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil { //nolint:gosec // test fixture
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) }) //nolint:gosec // test fixture
	item := Item{Kind: Dead, Email: "privacy@acme.example", Subject: "bounce", Broker: testBrokers().Brokers[0]}
	if _, err := Clear(path, []Item{item}); err == nil {
		t.Error("a read-only directory must fail the save")
	}
}
