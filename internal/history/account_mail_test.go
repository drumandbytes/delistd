package history

import (
	"path/filepath"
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
	if got["kick"].ID != r.ID || got["kick"].ReplyType != "" || !got["kick"].ReplyAt.IsZero() {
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
	if got["kick"].ReplyType != "success" || got["kick"].ReplyAt.IsZero() {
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
	if got, _ = s.AccountRequests("a"); len(got) != 0 {
		t.Error("requests survived clearing the accounts")
	}
}
