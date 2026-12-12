// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
)

func scanStore(t *testing.T, platform, to string) *history.Store {
	t.Helper()
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if err := store.AddAccountRequest(&history.AccountRequest{ProfileID: "jane", PlatformID: platform, To: to, Subject: "s", Body: "b",
		Method: history.AccountMailSMTP, Status: "sent", SentAt: time.Now().Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	return store
}

// One scan reads the folder once, and both the broker reply and the account
// reply come out of that single pass.
func TestScanAndStoreFetchesOnceForBrokersAndAccounts(t *testing.T) {
	f := newIMAPFixture(t, true)
	f.Deliver(t, "INBOX", "privacy@acme.example", "Re: Erasure request", "Your data has been deleted.")
	f.Deliver(t, "INBOX", "support@kick.com", "Re: Account deletion request", "We have deleted your account and all data.")
	f.Deliver(t, "INBOX", "friend@other.example", "Lunch?", "Noon?")
	m := f.connect(t)
	store := scanStore(t, "kick", "support@kick.com")

	res, err := m.ScanAndStore(context.Background(), store, ScanOptions{Days: 7})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Searches(); got != 1 {
		t.Errorf("searches = %d, want 1", got)
	}
	if len(res.New) != 1 || res.New[0].Email.BrokerID != "acme" || res.AccountReplies != 1 {
		t.Fatalf("res = %+v", res)
	}
	if got, _ := store.AccountRequests("jane"); got["kick"].ReplyType == "" {
		t.Errorf("account reply not recorded: %+v", got["kick"])
	}
	// account reply moved (default mode); the broker reply stays without AutoArchive
	if f.Count(t, "Delistd") != 1 || f.Count(t, "INBOX") != 3-1+1 { // +1: the memory backend's sample message
		t.Errorf("Delistd %d, INBOX %d", f.Count(t, "Delistd"), f.Count(t, "INBOX"))
	}
}

func TestScanAndStoreWithoutAccountRequestsFetchesOnce(t *testing.T) {
	f := newIMAPFixture(t, true)
	f.Deliver(t, "INBOX", "privacy@acme.example", "Re: Erasure request", "Your data has been deleted.")
	m := f.connect(t)
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	res, err := m.ScanAndStore(context.Background(), store, ScanOptions{Days: 7})
	if err != nil || len(res.New) != 1 || res.AccountReplies != 0 || f.Searches() != 1 {
		t.Fatalf("res %+v, err %v, searches %d", res, err, f.Searches())
	}
}

// A mail that answers both a broker request and an account request is stored
// for both when it stays in the inbox. With AutoArchive the broker step moves
// it first and the account scan never saw it afterwards; that is unchanged.
func TestScanAndStoreMailMatchingBrokerAndAccount(t *testing.T) {
	for _, auto := range []bool{false, true} {
		f := newIMAPFixture(t, true)
		f.cfg.AutoArchive = auto
		f.Deliver(t, "INBOX", "privacy@acme.example", "Re: Account deletion request", "We have deleted your account and all data.")
		f.Deliver(t, "INBOX", "support@kick.com", "Re: Account deletion request", "We have deleted your account and all data.")
		m := f.connect(t)
		store := scanStore(t, "acme-account", "privacy@acme.example")

		res, err := m.ScanAndStore(context.Background(), store, ScanOptions{Days: 7})
		if err != nil || len(res.New) != 1 {
			t.Fatalf("auto=%v: res %+v, err %v", auto, res, err)
		}
		wantAcct := 1
		if auto {
			wantAcct = 0
		}
		if res.AccountReplies != wantAcct || f.Searches() != 1 {
			t.Errorf("auto=%v: account replies %d (want %d), searches %d", auto, res.AccountReplies, wantAcct, f.Searches())
		}
		// auto: archived once by the broker step; else moved once by the account tidy. Never twice.
		if f.Count(t, "Delistd") != 1 {
			t.Errorf("auto=%v: Delistd has %d, want 1", auto, f.Count(t, "Delistd"))
		}
	}
}

// The archive folder is read for broker replies only; an account-looking reply
// that sits there is not stored as an account reply.
func TestScanAndStoreArchiveFolderIsNotScannedForAccountReplies(t *testing.T) {
	f := newIMAPFixture(t, true)
	f.Deliver(t, "Delistd", "support@kick.com", "Re: Account deletion request", "We have deleted your account and all data.")
	f.Deliver(t, "Delistd", "privacy@acme.example", "Re: Erasure request", "Your data has been deleted.")
	m := f.connect(t)
	store := scanStore(t, "kick", "support@kick.com")

	res, err := m.ScanAndStore(context.Background(), store, ScanOptions{Days: 7, IncludeArchive: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.AccountReplies != 0 || len(res.New) != 1 || res.New[0].Email.BrokerID != "acme" {
		t.Errorf("res = %+v", res)
	}
	if got, _ := store.AccountRequests("jane"); got["kick"].ReplyType != "" {
		t.Errorf("archive mail stored as account reply: %+v", got["kick"])
	}
	if f.Searches() != 2 {
		t.Errorf("searches = %d, want 2 (inbox + archive)", f.Searches())
	}
}
