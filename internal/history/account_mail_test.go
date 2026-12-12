// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAccountMail(t *testing.T) {
	s, err := NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().Truncate(time.Second)

	must(s.SetAccountLogin("a", "kick", "jane"))
	must(s.SetAccountLogin("b", "kick", "other"))
	l, _ := s.AccountLogins("a")
	if l["kick"] != "jane" || len(l) != 1 {
		t.Errorf("logins = %v", l)
	}
	must(s.SetAccountLogin("a", "kick", ""))
	if l, _ = s.AccountLogins("a"); len(l) != 0 {
		t.Errorf("login not cleared: %v", l)
	}

	r := &AccountRequest{ProfileID: "a", PlatformID: "kick", To: "support@kick.com", Subject: "s", Body: "b",
		MessageID: "<m1@x>", Method: AccountMailSMTP, Status: "sent", SentAt: now}
	must(s.AddAccountRequest(r))
	got, err := s.AccountRequests("a")
	must(err)
	if got["kick"].ID != r.ID || got["kick"].ReplyType != "" {
		t.Fatalf("waiting request = %+v", got["kick"])
	}
	if n, _ := s.CountSentSince("a", now.Add(-time.Hour)); n != 1 {
		t.Errorf("CountSentSince = %d, want the account email counted", n)
	}
	if n, _ := s.CountSentSince("b", now.Add(-time.Hour)); n != 0 {
		t.Errorf("other profile counted %d", n)
	}

	p := &AccountReply{RequestID: r.ID, MessageID: "<r1@kick.com>", From: "support@kick.com", Subject: "Re", Body: "done",
		Type: "success", ReceivedAt: now.Add(time.Hour)}
	if ok, err := s.AddAccountReplyIfNew(p); err != nil || !ok {
		t.Fatalf("first reply: %v %v", ok, err)
	}
	if ok, _ := s.AddAccountReplyIfNew(p); ok {
		t.Error("duplicate reply stored")
	}
	got, _ = s.AccountRequests("a")
	if got["kick"].ReplyType != "success" {
		t.Errorf("reply not visible: %+v", got["kick"])
	}
	if rs, _ := s.AccountReplies("a", "kick"); len(rs) != 1 || rs[0].Body != "done" {
		t.Errorf("replies = %+v", rs)
	}
	if list, _ := s.SentAccountRequestsSince(now.Add(-time.Hour)); len(list) != 1 {
		t.Errorf("SentAccountRequestsSince = %d", len(list))
	}

	must(s.SetAccountMark("a", "kick", AccountHave))
	if _, err := s.DeleteAccountMarks("a"); err != nil {
		t.Fatal(err)
	}
	if m, _ := s.AccountMarks("a"); len(m) != 0 {
		t.Error("marks survived clearing")
	}
	if got, _ = s.AccountRequests("a"); len(got) != 1 {
		t.Error("clearing marks must keep requests, they carry the cooldown")
	}
}

func TestSentAccountRequestsIgnoresFailedRetry(t *testing.T) {
	s, err := NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	now := time.Now()
	ok := &AccountRequest{ProfileID: "a", PlatformID: "kick", To: "x@kick.com", Subject: "s", Body: "b", Method: AccountMailSMTP, Status: "sent", SentAt: now}
	bad := &AccountRequest{ProfileID: "a", PlatformID: "kick", To: "x@kick.com", Subject: "s", Body: "b", Method: AccountMailSMTP, Status: "failed", SentAt: now.Add(time.Minute)}
	for _, r := range []*AccountRequest{ok, bad} {
		if err := s.AddAccountRequest(r); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.AddAccountReplyIfNew(&AccountReply{RequestID: ok.ID, MessageID: "m", Type: "rejected", ReceivedAt: now}); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.AccountRequests("a"); got["kick"].Status != "failed" {
		t.Errorf("latest = %+v", got["kick"])
	}
	if got, _ := s.SentAccountRequests("a"); got["kick"].ID != ok.ID {
		t.Errorf("latest sent = %+v", got["kick"])
	}
	if rs, _ := s.AccountReplies("a", "kick"); len(rs) != 1 {
		t.Errorf("replies vanished after a failed retry: %+v", rs)
	}
}

func TestSetAccountLoginRejectsBadInput(t *testing.T) {
	s, err := NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	for _, l := range []string{"a\nb", "a\rb", strings.Repeat("x", 201)} {
		if err := s.SetAccountLogin("a", "kick", l); !errors.Is(err, ErrBadAccountLogin) {
			t.Errorf("%q: %v", l, err)
		}
	}
}
