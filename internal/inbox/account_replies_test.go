// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
)

func accountStore(t *testing.T) *history.Store {
	t.Helper()
	s, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func sentKick(t *testing.T, s *history.Store) *accountMatcher {
	t.Helper()
	req := &history.AccountRequest{ProfileID: "jane", PlatformID: "kick", To: "support@kick.com", Subject: "s", Body: "b",
		MessageID: "<abc@delistd>", Method: history.AccountMailSMTP, Status: "sent", SentAt: time.Now().Add(-time.Hour)}
	if err := s.AddAccountRequest(req); err != nil {
		t.Fatal(err)
	}
	m, err := loadAccountMatcher(s, 7)
	if err != nil || m == nil {
		t.Fatalf("loadAccountMatcher: %v, %v", m, err)
	}
	return m
}

func TestLoadAccountMatcherErrorsOnClosedStore(t *testing.T) {
	s := accountStore(t)
	_ = s.Close()
	if m, err := loadAccountMatcher(s, 7); err == nil || m != nil {
		t.Errorf("closed store: %v, %v", m, err)
	}
	mon := NewMonitor(config.InboxConfig{}, nil)
	if n, err := mon.ScanAccountReplies(context.Background(), s, 7); err == nil || n != 0 {
		t.Errorf("ScanAccountReplies on closed store: %d, %v", n, err)
	}
}

func TestScanAccountRepliesFetchErrorWhenNotConnected(t *testing.T) {
	s := accountStore(t)
	sentKick(t, s)
	m := NewMonitor(config.InboxConfig{}, nil)
	if n, err := m.ScanAccountReplies(context.Background(), s, 7); err == nil || n != 0 {
		t.Errorf("want fetch error, got %d, %v", n, err)
	}
}

func TestRecordAccountRepliesBranches(t *testing.T) {
	s := accountStore(t)
	matcher := sentKick(t, s)
	m := NewMonitor(config.InboxConfig{AccountReplies: config.AccountRepliesLeave}, nil)
	now := time.Now()
	emails := []Email{
		{From: "x@other.example", FromDomain: "other.example", Subject: "hi", Body: "unrelated", ReceivedAt: now},
		// threaded, HTML-only body, no Message-ID: stored under the hash key
		{UID: 7, InReplyTo: "<abc@delistd>", From: "tickets@zendesk.example", FromDomain: "zendesk.example", Subject: "Re: deletion",
			HTMLBody: "<p>We have deleted your account.</p>", ReceivedAt: now},
	}
	if n := m.recordAccountReplies(s, matcher, emails); n != 1 {
		t.Fatalf("fresh = %d, want 1", n)
	}
	got, err := s.AccountReplies("jane", "kick")
	if err != nil || len(got) != 1 {
		t.Fatalf("replies: %v, %v", got, err)
	}
	if got[0].Body != "<p>We have deleted your account.</p>" {
		t.Errorf("body = %q, want the HTML fallback", got[0].Body)
	}
	if !strings.HasPrefix(got[0].MessageID, "sha256:") {
		t.Errorf("message id = %q, want sha256 key", got[0].MessageID)
	}
	if n := m.recordAccountReplies(s, matcher, emails); n != 0 {
		t.Errorf("replay stored %d again", n)
	}
}

func TestRecordAccountRepliesStoreFailureAndTidyFailure(t *testing.T) {
	s := accountStore(t)
	matcher := sentKick(t, s)
	m := NewMonitor(config.InboxConfig{ArchiveFolder: "Delistd"}, nil) // default mode archives; not connected, so tidy fails
	e := Email{UID: 3, MessageID: "<r1@kick>", InReplyTo: "<abc@delistd>", From: "t@z.example", FromDomain: "z.example",
		Subject: "Re", Body: "deleted your account", ReceivedAt: time.Now()}
	// the tidy error is logged; the reply is still counted and stored
	if n := m.recordAccountReplies(s, matcher, []Email{e}); n != 1 {
		t.Fatalf("fresh = %d, want 1", n)
	}
	if got, _ := s.AccountReplies("jane", "kick"); len(got) != 1 {
		t.Fatalf("reply not stored: %v", got)
	}
	_ = s.Close()
	e.MessageID = "<r2@kick>"
	if n := m.recordAccountReplies(s, matcher, []Email{e}); n != 0 {
		t.Errorf("closed store counted %d", n)
	}
}

func TestTidyAccountRepliesModesWithoutServer(t *testing.T) {
	leave := NewMonitor(config.InboxConfig{AccountReplies: config.AccountRepliesLeave}, nil)
	if err := leave.tidyAccountReplies([]uint32{1}); err != nil {
		t.Errorf("leave: %v", err)
	}
	// never connected: an error, not a nil dereference, in every mode
	for _, mode := range []string{"", config.AccountRepliesRead, config.AccountRepliesLabel} {
		m := NewMonitor(config.InboxConfig{AccountReplies: mode, ArchiveFolder: "Delistd"}, nil)
		if err := m.tidyAccountReplies([]uint32{1}); err == nil {
			t.Errorf("mode %q without a connection: want error", mode)
		}
	}
}
