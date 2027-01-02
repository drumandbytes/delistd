// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/backend/memory"
	"github.com/emersion/go-imap/server"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/imaptest"
)

type imapFixture struct {
	*imaptest.Server
	cfg     config.InboxConfig
	brokers []broker.Broker
}

func newIMAPFixture(t *testing.T, move bool) *imapFixture {
	t.Helper()
	srv := imaptest.StartWith(t, imaptest.Options{Move: move})
	return &imapFixture{Server: srv, cfg: srv.Inbox, brokers: []broker.Broker{
		{ID: "acme", Name: "Acme", Email: "privacy@acme.example"},
		{ID: "globex", Name: "Globex", Website: "https://www.globex.example/privacy"},
	}}
}

func (f *imapFixture) connect(t *testing.T) *Monitor {
	t.Helper()
	m := NewMonitor(f.cfg, f.brokers)
	if err := m.Connect(context.Background()); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(func() { _ = m.Disconnect() })
	return m
}

func TestConnectErrors(t *testing.T) {
	f := newIMAPFixture(t, false)
	bad := f.cfg
	bad.Password = "wrong"
	if err := NewMonitor(bad, nil).Connect(context.Background()); err == nil || !strings.Contains(err.Error(), "failed to login") {
		t.Errorf("wrong password: %v", err)
	}
	locked := f.cfg
	locked.Password = "enc:v2:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=="
	if err := NewMonitor(locked, nil).Connect(context.Background()); !errors.Is(err, config.ErrLocked) {
		t.Errorf("passphrase-protected password with nobody to ask: %v", err)
	}
	nobody := f.cfg
	nobody.Port = 1
	if err := NewMonitor(nobody, nil).Connect(context.Background()); err == nil {
		t.Error("connected to a closed port")
	}
	if err := NewMonitor(f.cfg, nil).Disconnect(); err != nil {
		t.Errorf("Disconnect without a connection: %v", err)
	}
}

// A server without STARTTLS must never get the password.
func TestConnectRefusesPlaintextServer(t *testing.T) {
	srv := server.New(memory.New())
	srv.AllowInsecureAuth = true
	srv.ErrorLog = log.New(io.Discard, "", 0)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	_, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)

	err = NewMonitor(config.InboxConfig{Server: "127.0.0.1", Port: port, Email: "username", Password: "password"}, nil).Connect(context.Background())
	if err == nil || !strings.Contains(err.Error(), "does not offer STARTTLS") {
		t.Errorf("err = %v", err)
	}
}

func TestFetchBrokerAndBounceEmails(t *testing.T) {
	f := newIMAPFixture(t, false)
	f.Deliver(t, "INBOX", "Acme Privacy <privacy@acme.example>", "Re: Erasure request", "Your data has been deleted.")
	f.Deliver(t, "INBOX", "dpo@globex.example", "Your request", "Please use our form.")
	f.Deliver(t, "INBOX", "friend@example.com", "Lunch?", "Tomorrow?")
	f.Deliver(t, "INBOX", "Mail Delivery Subsystem <mailer-daemon@googlemail.com>", "Delivery Status Notification (Failure)",
		"Delivery to the following recipient failed permanently: gone@deadbroker.example")
	// a delay warning is not a dead address
	f.Deliver(t, "INBOX", "Mail Delivery Subsystem <mailer-daemon@googlemail.com>", "Delivery Status Notification (Delay)",
		"Delivery to the following recipient has been delayed: slow@acme.example. Gmail will retry for 46 more hours.")
	m := f.connect(t)

	emails, err := m.FetchBrokerEmails(context.Background(), 7)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Email{}
	for _, e := range emails {
		got[e.BrokerID] = e
	}
	if len(emails) != 2 || got["acme"].Body == "" || got["globex"].BrokerName != "Globex" {
		t.Fatalf("broker emails = %+v", emails)
	}
	if got["acme"].FromName != "Acme Privacy" || got["acme"].MessageID == "" {
		t.Errorf("acme envelope = %+v", got["acme"])
	}

	bounces, err := m.FetchBounceEmails(context.Background(), 7)
	if err != nil || len(bounces) != 1 {
		t.Fatalf("bounces = %+v, %v", bounces, err)
	}
	if got := ExtractBouncedRecipient(&bounces[0]); got != "gone@deadbroker.example" {
		t.Errorf("bounced recipient = %q", got)
	}

	if _, err := m.FetchBrokerEmailsFromFolder(context.Background(), "Nope", 7); err == nil {
		t.Error("fetching a missing folder should fail")
	}
	f.Mailbox(t, "Empty")
	if got, err := m.FetchBrokerEmailsFromFolder(context.Background(), "Empty", 7); err != nil || got != nil {
		t.Errorf("empty folder = %v, %v", got, err)
	}

}

func TestNotConnectedErrors(t *testing.T) {
	m := NewMonitor(config.InboxConfig{}, nil)
	if _, err := m.FetchBrokerEmails(context.Background(), 1); err == nil {
		t.Error("FetchBrokerEmails")
	}
	if err := m.WatchForNewEmails(context.Background(), func(Email) {}); err == nil {
		t.Error("WatchForNewEmails")
	}
	if err := m.EnsureFolderExists("x"); err == nil {
		t.Error("EnsureFolderExists")
	}
	if err := m.ArchiveEmails([]uint32{1}, "x"); err == nil {
		t.Error("ArchiveEmails")
	}
}

func TestEnsureFolderExists(t *testing.T) {
	f := newIMAPFixture(t, false)
	m := f.connect(t)
	if err := m.EnsureFolderExists("Delistd"); err != nil {
		t.Fatal(err)
	}
	if err := m.EnsureFolderExists("delistd"); err != nil { // case-insensitive match, no duplicate
		t.Fatal(err)
	}
	if boxes := f.MailboxNames(t); len(boxes) != 2 {
		t.Errorf("mailboxes = %d, want INBOX + Delistd", len(boxes))
	}
}

// ScanAndStore end to end: classify, store under the profile that emailed
// the broker, then archive (MOVE when offered, COPY+EXPUNGE otherwise).
func TestScanAndStoreArchives(t *testing.T) {
	for _, move := range []bool{true, false} {
		t.Run(fmt.Sprintf("move=%v", move), func(t *testing.T) {
			f := newIMAPFixture(t, move)
			f.cfg.AutoArchive = true
			f.Deliver(t, "INBOX", "privacy@acme.example", "Re: Erasure request", "We have deleted your personal data from our systems.")
			f.Deliver(t, "INBOX", "dpo@globex.example", "Action required", "Please complete our opt-out form at https://www.globex.example/optout")
			before := f.Count(t, "INBOX")
			m := f.connect(t)

			store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = store.Close() }()
			if err := store.Add(&history.Record{ProfileID: "jane", BrokerID: "acme", BrokerName: "Acme", Email: "privacy@acme.example",
				Template: "gdpr", Status: history.StatusSent, SentAt: time.Now()}); err != nil {
				t.Fatal(err)
			}

			res, err := m.ScanAndStore(context.Background(), store, ScanOptions{Days: 7, IncludeArchive: true})
			if err != nil {
				t.Fatal(err)
			}
			if res.Summary.Total != 2 || len(res.New) != 2 || res.Archived != 2 || res.Summary.Success != 1 || res.Summary.FormRequired != 1 {
				t.Fatalf("result = %+v", res)
			}
			if f.Count(t, "INBOX") != before-2 || f.Count(t, "Delistd") != 2 {
				t.Errorf("INBOX %d (was %d), Delistd %d", f.Count(t, "INBOX"), before, f.Count(t, "Delistd"))
			}
			if jane, _ := store.GetBrokerResponses("jane", "", false, 10); len(jane) != 1 || jane[0].BrokerID != "acme" {
				t.Errorf("acme reply not attributed to jane: %+v", jane)
			}

			// A rescan reads the archive folder and finds the same replies again.
			res, err = m.ScanAndStore(context.Background(), store, ScanOptions{Days: 7, IncludeArchive: true, Reclassify: true})
			if err != nil || res.Updated != 2 || len(res.New) != 0 {
				t.Errorf("rescan = %+v, %v", res, err)
			}
		})
	}
}

// A reply that could not be stored stays in INBOX for the next scan.
func TestScanAndStoreKeepsUnstoredInInbox(t *testing.T) {
	f := newIMAPFixture(t, false)
	f.cfg.AutoArchive = true
	f.Deliver(t, "INBOX", "privacy@acme.example", "Re: Erasure request", "We have deleted your personal data from our systems.")
	before := f.Count(t, "INBOX")
	m := f.connect(t)
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	_ = store.Close()
	res, err := m.ScanAndStore(context.Background(), store, ScanOptions{Days: 7})
	if err != nil || res.Archived != 0 || f.Count(t, "INBOX") != before {
		t.Errorf("result %+v, %v; INBOX %d, was %d", res, err, f.Count(t, "INBOX"), before)
	}
}

func TestScanAndStoreFetchError(t *testing.T) {
	f := newIMAPFixture(t, false)
	f.cfg.Folder = "Missing"
	m := f.connect(t)
	store, _ := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	defer func() { _ = store.Close() }()
	if _, err := m.ScanAndStore(context.Background(), store, ScanOptions{Days: 7}); err == nil {
		t.Error("expected an error for a missing folder")
	}
}

func TestArchiveEmailsNothingToDo(t *testing.T) {
	f := newIMAPFixture(t, false)
	m := f.connect(t)
	if err := m.ArchiveEmails(nil, "Delistd"); err != nil {
		t.Errorf("empty archive: %v", err)
	}
	if err := m.ArchiveEmails([]uint32{6}, "NoSuchFolder"); err == nil {
		t.Error("archiving into a missing folder should fail")
	}
}

// Without UID EXPUNGE (go-imap v1.2.1) a plain EXPUNGE removes every \Deleted
// message in the mailbox. Mail another client already flagged must survive:
// the archive step refuses to expunge, unflags our message and reports it.
func TestArchiveEmailsKeepsOtherFlaggedMailWithoutUIDPlus(t *testing.T) {
	f := newIMAPFixture(t, false) // no MOVE: COPY + \Deleted + EXPUNGE
	f.Deliver(t, "INBOX", "privacy@acme.example", "Re: first", "first")
	f.Deliver(t, "INBOX", "privacy@acme.example", "Re: second", "second")
	f.Mailbox(t, "Delistd") // the archive folder must exist for COPY

	inbox := f.Mailbox(t, "INBOX")
	n := len(inbox.Messages)
	stray, ours := inbox.Messages[n-2], inbox.Messages[n-1]
	stray.Flags = append(stray.Flags, imap.DeletedFlag)
	before := f.Count(t, "INBOX")

	m := f.connect(t)
	err := m.ArchiveEmails([]uint32{ours.Uid}, "Delistd")
	if err == nil || !strings.Contains(err.Error(), "not expunging") {
		t.Fatalf("want a not-expunging error, got %v", err)
	}
	if got := f.Count(t, "INBOX"); got != before {
		t.Errorf("INBOX has %d messages, want %d: nothing may be expunged", got, before)
	}
	if slices.Contains(ours.Flags, imap.DeletedFlag) {
		t.Error("our message was left flagged \\Deleted")
	}
	if !slices.Contains(stray.Flags, imap.DeletedFlag) {
		t.Error("the other client's flag was touched")
	}
}

// With nothing else flagged, archiving by COPY and EXPUNGE stays quiet.
func TestArchiveEmailsWithoutStrayFlagsDoesNotWarn(t *testing.T) {
	f := newIMAPFixture(t, false)
	f.Deliver(t, "INBOX", "privacy@acme.example", "Re: only", "only")
	f.Mailbox(t, "Delistd")
	inbox := f.Mailbox(t, "INBOX")
	ours := inbox.Messages[len(inbox.Messages)-1]

	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	if err := f.connect(t).ArchiveEmails([]uint32{ours.Uid}, "Delistd"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(logs.String(), "WARNING") {
		t.Errorf("unexpected warning:\n%s", logs.String())
	}
}

// With UIDPLUS the expunge is scoped to our UIDs, so mail another client
// flagged \Deleted survives and nothing warns.
func TestArchiveEmailsWithUIDPlusLeavesOtherFlaggedMailAlone(t *testing.T) {
	srv := imaptest.StartWith(t, imaptest.Options{UIDPlus: true})
	f := &imapFixture{Server: srv, cfg: srv.Inbox, brokers: []broker.Broker{{ID: "acme", Name: "Acme", Email: "privacy@acme.example"}}}
	f.Deliver(t, "INBOX", "privacy@acme.example", "Re: first", "first")
	f.Deliver(t, "INBOX", "privacy@acme.example", "Re: second", "second")
	f.Mailbox(t, "Delistd")

	inbox := f.Mailbox(t, "INBOX")
	n := len(inbox.Messages)
	stray, ours := inbox.Messages[n-2], inbox.Messages[n-1]
	stray.Flags = append(stray.Flags, imap.DeletedFlag)
	before := f.Count(t, "INBOX")

	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	if err := f.connect(t).ArchiveEmails([]uint32{ours.Uid}, "Delistd"); err != nil {
		t.Fatal(err)
	}
	if got := f.Count(t, "INBOX"); got != before-1 {
		t.Errorf("INBOX has %d messages, want %d (the stray flagged one must stay)", got, before-1)
	}
	if strings.Contains(logs.String(), "WARNING") {
		t.Errorf("unexpected warning:\n%s", logs.String())
	}
}

// A connection the server dropped must surface as errors from every
// operation, never as an empty mailbox.
func TestOperationsFailWhenTheConnectionIsGone(t *testing.T) {
	f := newIMAPFixture(t, false)
	f.Deliver(t, "INBOX", "privacy@acme.example", "Re: x", "x")
	m := f.connect(t)
	if err := m.client.Terminate(); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	calls := map[string]func() error{
		"FetchBrokerEmails":           func() error { _, err := m.FetchBrokerEmails(ctx, 7); return err },
		"FetchBrokerEmailsFromFolder": func() error { _, err := m.FetchBrokerEmailsFromFolder(ctx, "INBOX", 7); return err },
		"FetchBounceEmails":           func() error { _, err := m.FetchBounceEmails(ctx, 7); return err },
		"EnsureFolderExists":          func() error { return m.EnsureFolderExists("Delistd") },
		"ArchiveEmails":               func() error { return m.ArchiveEmails([]uint32{1}, "Delistd") },
		"deletedUIDsBesides":          func() error { _, err := m.deletedUIDsBesides([]uint32{1}); return err },
		"WatchForNewEmails":           func() error { return m.WatchForNewEmails(ctx, func(Email) {}) },
	}
	for name, call := range calls {
		if err := call(); err == nil {
			t.Errorf("%s succeeded on a dead connection", name)
		}
	}
}

// A helpdesk or privacy platform answers for the broker from its own domain.
// The reply is attributed through the Message-ID it quotes, filed under the
// profile that sent that request, and archived, but a "success" from an
// unauthenticated foreign domain is held for review.
func TestScanAndStoreMatchesReplyByThread(t *testing.T) {
	f := newIMAPFixture(t, true)
	f.cfg.AutoArchive = true
	now := time.Now()
	f.DeliverWithHeaders(t, "INBOX", "noreply@m.onetrust.example", "Your request", "We have deleted your personal data from our systems.", now,
		"In-Reply-To: <SENT-1@delistd.example>")
	f.DeliverWithHeaders(t, "INBOX", "noreply@m.onetrust.example", "Newsletter", "We have deleted your personal data from our systems.", now,
		"In-Reply-To: <unrelated@elsewhere.example>")
	f.DeliverWithHeaders(t, "INBOX", "noreply@m.onetrust.example", "Thread via References", "Please complete our opt-out form at https://www.globex.example/optout", now,
		"References: <other@x> <sent-2@delistd.example>")
	before := f.Count(t, "INBOX")
	m := f.connect(t)

	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	for _, r := range []history.Record{
		{ProfileID: "jane", BrokerID: "acme", BrokerName: "Acme", Email: "privacy@acme.example", MessageID: "<sent-1@delistd.example>"},
		{ProfileID: "jane", BrokerID: "globex", BrokerName: "Globex", Email: "dpo@globex.example", MessageID: "<sent-2@delistd.example>"},
	} {
		r.Template, r.Status, r.SentAt = "gdpr", history.StatusSent, now.Add(-time.Hour)
		if err := store.Add(&r); err != nil {
			t.Fatal(err)
		}
	}

	res, err := m.ScanAndStore(context.Background(), store, ScanOptions{Days: 7})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary.Total != 2 || res.Archived != 2 {
		t.Fatalf("result = %+v", res)
	}
	got, _ := store.GetBrokerResponses("jane", "", false, 10)
	byBroker := map[string]history.BrokerResponse{}
	for _, r := range got {
		byBroker[r.BrokerID] = r
	}
	if len(byBroker) != 2 || byBroker["acme"].BrokerID == "" || byBroker["globex"].BrokerID == "" {
		t.Fatalf("responses = %+v", got)
	}
	// the unrelated mail from the same foreign sender stays in INBOX, unrecorded
	if f.Count(t, "INBOX") != before-2 {
		t.Errorf("INBOX has %d messages, was %d, want 2 archived", f.Count(t, "INBOX"), before)
	}
	// success from a foreign, unauthenticated sender is not trusted
	if !byBroker["acme"].NeedsReview {
		t.Errorf("foreign-domain success was trusted: %+v", byBroker["acme"])
	}
}

// Mail from a privacy platform that quotes nothing of ours is offered to a
// person, attached to a broker by hand, and from then on its thread matches.
func TestUnmatchedListAndAttach(t *testing.T) {
	f := newIMAPFixture(t, true)
	f.cfg.AutoArchive = true
	now := time.Now()
	f.DeliverWithHeaders(t, "INBOX", "noreply@m.onetrust.example", "Your request", "We have deleted your personal data from our systems.", now,
		"Message-ID: <reply-1@onetrust.example>")
	f.DeliverWithHeaders(t, "INBOX", "friend@gmail.com", "Lunch?", "Are you free?", now)
	f.DeliverWithHeaders(t, "INBOX", "noreply@onetrust.com", "Your request", "Thanks, we are looking into it.", now,
		"Message-ID: <reply-2@onetrust.com>")
	before := f.Count(t, "INBOX")
	m := f.connect(t)

	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	if err := store.Add(&history.Record{ProfileID: "jane", BrokerID: "acme", BrokerName: "Acme", Email: "privacy@acme.example",
		Template: "gdpr", Status: history.StatusSent, SentAt: now.Add(-time.Hour), MessageID: "<sent-1@delistd.example>"}); err != nil {
		t.Fatal(err)
	}

	list, err := m.Unmatched(context.Background(), store, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("want the two privacy-looking mails, got %d: %+v", len(list), list)
	}
	if f.Count(t, "INBOX") != before {
		t.Error("listing moved mail")
	}
	if got, _ := store.GetBrokerResponses("jane", "", false, 10); len(got) != 0 {
		t.Errorf("listing stored %d replies", len(got))
	}

	c, err := m.AttachReply(context.Background(), store, 7, "reply-2@onetrust.com", "acme")
	if err != nil {
		t.Fatalf("attach: %v", err)
	}
	got, _ := store.GetBrokerResponses("jane", "", false, 10)
	if len(got) != 1 || got[0].BrokerID != "acme" {
		t.Fatalf("stored = %+v (classified %s)", got, c.Type)
	}
	if f.Count(t, "INBOX") != before-1 {
		t.Errorf("INBOX %d, was %d: attached mail not archived", f.Count(t, "INBOX"), before)
	}
	if _, err := m.AttachReply(context.Background(), store, 7, "nope@x", "acme"); !errors.Is(err, ErrNoSuchReply) {
		t.Errorf("attaching a message that does not exist: %v", err)
	}
	if _, err := m.AttachReply(context.Background(), store, 7, "reply-1@onetrust.example", "no-such-broker"); err == nil {
		t.Error("attached to an unknown broker")
	}
	// a success the person vouched for is pinned, so a rescan cannot hold it back again
	if c, err := m.AttachReply(context.Background(), store, 7, "reply-1@onetrust.example", "acme"); err != nil || c.Type != ResponseSuccess {
		t.Fatalf("attach success: %s, %v", c.Type, err)
	}
	all, _ := store.GetBrokerResponses("jane", "", false, 10)
	for _, r := range all {
		if r.ResponseType == "success" && (!r.Reviewed || r.NeedsReview || r.Unverified) {
			t.Errorf("attached success not pinned: %+v", r)
		}
	}

	// the platform's next mail replies to the attached one, and finds the broker
	threads, _ := store.BrokersByMessageID()
	if threads["reply-2@onetrust.com"].ID != "acme" {
		t.Errorf("attached reply's id not in the thread map: %v", threads)
	}
}

// A copy of a sent letter (options.bcc_self) arrives From the user. It must not
// be stored as a reply when the user's own domain is also a broker's.
func TestOwnMailIsNotAReply(t *testing.T) {
	for _, tc := range []struct {
		name string
		own  []string
		want int
	}{
		{"own address", []string{"Me@mydomain.example"}, 0},
		{"control: someone else on the domain", nil, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newIMAPFixture(t, false)
			store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = store.Close() })
			now := time.Now()
			if err := store.AddAccountRequest(&history.AccountRequest{ProfileID: "default", PlatformID: "svc", To: "help@mydomain.example", Status: "sent", SentAt: now.Add(-time.Hour)}); err != nil {
				t.Fatal(err)
			}
			f.DeliverWithHeaders(t, "INBOX", "Me <me@mydomain.example>", "Data erasure request", "We have deleted your personal data from our systems.", now,
				"Message-ID: <copy@mydomain.example>")
			m := NewMonitor(f.cfg, []broker.Broker{{ID: "mine", Name: "Mine", Email: "privacy@mydomain.example"}}, tc.own...)
			if err := m.Connect(context.Background()); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = m.Disconnect() })
			res, err := m.ScanAndStore(context.Background(), store, ScanOptions{Days: 7})
			if err != nil || len(res.New) != tc.want {
				t.Errorf("stored %d replies, want %d (%v)", len(res.New), tc.want, err)
			}
			if tc.want == 0 {
				if res.AccountReplies != 0 {
					t.Errorf("the copy counted as %d account replies", res.AccountReplies)
				}
				if un, err := m.Unmatched(context.Background(), store, 7); err != nil || len(un) != 0 {
					t.Errorf("the copy is offered as an unmatched reply: %+v %v", un, err)
				}
			}
		})
	}
}

// The mail server may take the copy and bounce it later. That bounce quotes the
// request, but the broker received it.
func TestBounceOfOwnCopyIsNotTheBrokers(t *testing.T) {
	const own, acme = "me@mydomain.example", "privacy@acme.example"
	gmail := func(to string) string {
		return "Address not found\nYour message wasn't delivered to " + to + " because the address couldn't be found."
	}
	status := func(to ...string) string {
		b := "--x\r\nContent-Type: text/plain\r\n\r\nYour message from <" + own + "> was undeliverable. Delivery failed.\r\n--x\r\nContent-Type: message/delivery-status\r\n\r\nReporting-MTA: dns; mx.example\r\n"
		for _, a := range to {
			b += "\r\nFinal-Recipient: rfc822; " + a + "\r\nAction: failed\r\nStatus: 5.7.1\r\n"
		}
		return b + "--x--\r\n"
	}
	for _, tc := range []struct {
		name, body string
		multipart  bool
		want       int
	}{
		{"text, own copy", gmail(own), false, 0},
		{"text, broker", gmail(acme), false, 1},
		{"text, broker, naming the sender first", "Your message from " + own + " to " + acme + " could not be delivered.", false, 1},
		{"status part, own copy", status(own), true, 0},
		{"status part, broker", status(acme), true, 1},
		{"status part, both failed", status(own, acme), true, 1},
	} {
		for _, kind := range []string{"broker", "account"} {
			t.Run(tc.name+"/"+kind, func(t *testing.T) {
				f := newIMAPFixture(t, false)
				store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = store.Close() })
				now := time.Now()
				if kind == "broker" {
					err = store.Add(&history.Record{ProfileID: "default", BrokerID: "acme", BrokerName: "Acme", Email: acme,
						MessageID: "<req@mydomain.example>", Status: history.StatusSent, SentAt: now.Add(-time.Hour)})
				} else {
					err = store.AddAccountRequest(&history.AccountRequest{ProfileID: "default", PlatformID: "svc", To: acme,
						MessageID: "<req@mydomain.example>", Status: "sent", SentAt: now.Add(-time.Hour)})
				}
				if err != nil {
					t.Fatal(err)
				}
				contentType := "text/plain; charset=utf-8"
				if tc.multipart {
					contentType = "multipart/report; report-type=delivery-status; boundary=x"
				}
				raw := "In-Reply-To: <req@mydomain.example>\r\nReferences: <req@mydomain.example>\r\nFrom: Mail Delivery Subsystem <mailer-daemon@mx.example>\r\nTo: " + own +
					"\r\nSubject: Delivery Status Notification (Failure)\r\nDate: " + now.Format(time.RFC1123Z) + "\r\nMessage-ID: <b@mx.example>\r\nMIME-Version: 1.0\r\nContent-Type: " + contentType + "\r\n\r\n" + tc.body
				if err := f.Mailbox(t, "INBOX").CreateMessage(nil, now, strings.NewReader(raw)); err != nil {
					t.Fatal(err)
				}
				m := NewMonitor(f.cfg, f.brokers, own)
				if err := m.Connect(context.Background()); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = m.Disconnect() })
				res, err := m.ScanAndStore(context.Background(), store, ScanOptions{Days: 7})
				got := len(res.New)
				if kind == "account" {
					got = res.AccountReplies
				}
				if err != nil || got != tc.want {
					t.Errorf("stored %d bounces, want %d (%v)", got, tc.want, err)
				}
			})
		}
	}
}
