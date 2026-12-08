package inbox

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
)

func TestRecordReply(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	if err := store.Add(&history.Record{ProfileID: "jane", BrokerID: "acme", BrokerName: "Acme", Email: "privacy@acme.example", Template: "gdpr", Status: history.StatusSent, SentAt: time.Date(2026, 8, 31, 10, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}

	reply := &Email{
		From: "privacy@acme.example", BrokerID: "acme", BrokerName: "Acme",
		Subject:     "Re: Erasure request",
		Body:        "We have deleted your personal data from our systems.",
		ReceivedAt:  time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC),
		AuthResults: "mx.example; dmarc=pass header.from=acme.example",
	}

	_, outcome, err := RecordReply(store, reply, false)
	if err != nil || outcome != ReplyNew {
		t.Fatalf("first record: outcome %v, err %v; want ReplyNew", outcome, err)
	}
	reqs, err := store.GetAllRequests("jane")
	if err != nil || len(reqs) != 1 || reqs[0].PipelineStatus != history.PipelineConfirmed {
		t.Fatalf("pipeline status not advanced by a new reply: %+v (%v)", reqs, err)
	}

	if _, outcome, _ := RecordReply(store, reply, false); outcome != ReplySeen {
		t.Fatalf("second scan: outcome %v, want ReplySeen", outcome)
	}
	if _, outcome, _ := RecordReply(store, reply, true); outcome != ReplyUpdated {
		t.Fatalf("reclassify: outcome %v, want ReplyUpdated", outcome)
	}
	all, _ := store.GetAllBrokerResponses()
	if len(all) != 1 || all[0].ProfileID != "jane" || all[0].EmailBody == "" {
		t.Fatalf("want one stored reply attributed to jane with its body, got %+v", all)
	}
}

// A reclassify scan must not fold a new reply into an older one that merely
// shares its subject.
func TestRecordReplyReclassifyKeepsSameSubjectRepliesApart(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	at := time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)
	first := &Email{BrokerID: "acme", BrokerName: "Acme", Subject: "Re: your request", Body: "We have received your request and are processing it.", ReceivedAt: at}
	second := &Email{BrokerID: "acme", BrokerName: "Acme", Subject: "Re: your request", Body: "We have deleted your personal data from our systems.", ReceivedAt: at.Add(72 * time.Hour)}

	if _, outcome, err := RecordReply(store, first, false); err != nil || outcome != ReplyNew {
		t.Fatalf("first: outcome %v, err %v", outcome, err)
	}
	if _, outcome, err := RecordReply(store, second, true); err != nil || outcome != ReplyNew {
		t.Fatalf("second, reclassifying: outcome %v, err %v; want ReplyNew", outcome, err)
	}
	all, _ := store.GetAllBrokerResponses()
	if len(all) != 2 {
		t.Fatalf("want two stored replies, got %+v", all)
	}
	for _, r := range all {
		want := first
		if r.ReceivedAt.Equal(second.ReceivedAt) {
			want = second
		}
		if r.EmailBody != want.Body || r.ResponseType != string(ClassifyResponse(want).Type) {
			t.Errorf("reply at %v = %q (%s), want %q (%s)", r.ReceivedAt, r.EmailBody, r.ResponseType, want.Body, ClassifyResponse(want).Type)
		}
	}
}

// A reply to an earlier request doesn't advance the request sent after it.
func TestRecordReplyIgnoresReplyOlderThanLatestSend(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	sent := time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)
	if err := store.Add(&history.Record{ProfileID: "jane", BrokerID: "acme", BrokerName: "Acme", Email: "privacy@acme.example", Template: "gdpr", Status: history.StatusSent, SentAt: sent}); err != nil {
		t.Fatal(err)
	}
	reply := &Email{BrokerID: "acme", Subject: "Re: Erasure request", Body: "We have deleted your personal data from our systems.", ReceivedAt: sent.AddDate(0, 0, -30)}
	if _, outcome, err := RecordReply(store, reply, false); err != nil || outcome != ReplyNew {
		t.Fatalf("outcome %v, err %v", outcome, err)
	}
	if reqs, _ := store.GetAllRequests("jane"); len(reqs) != 1 || reqs[0].PipelineStatus == history.PipelineConfirmed {
		t.Errorf("old reply advanced the re-sent request: %+v", reqs)
	}
}

func TestRecordReplyHoldsBackUnverifiedSuccess(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	sent := time.Date(2026, 8, 31, 10, 0, 0, 0, time.UTC)
	if err := store.Add(&history.Record{ProfileID: "jane", BrokerID: "acme", BrokerName: "Acme", Email: "privacy@acme.example", Template: "gdpr", Status: history.StatusSent, SentAt: sent, MessageID: "<ours-1@delistd.example>"}); err != nil {
		t.Fatal(err)
	}
	status := func() history.PipelineStatus {
		reqs, _ := store.GetAllRequests("jane")
		return reqs[0].PipelineStatus
	}
	base := Email{From: "privacy@acme.example", FromDomain: "acme.example", BrokerID: "acme", BrokerName: "Acme",
		Subject: "Re: Erasure request", Body: "We have deleted your personal data from our systems.", ReceivedAt: sent.Add(24 * time.Hour)}

	// forged: no auth header, no thread
	forged := base
	got, _, err := RecordReply(store, &forged, false)
	if err != nil || !got.NeedsReview || status() != history.PipelineEmailSent {
		t.Fatalf("unverified success must wait for review: review=%v status=%s err=%v", got.NeedsReview, status(), err)
	}
	// dkim for an unrelated domain does not vouch for acme.example
	other := base
	other.Subject, other.AuthResults = "Re: Erasure request 2", "mx.example; dkim=pass header.d=evil.example"
	if _, _, err := RecordReply(store, &other, false); err != nil || status() != history.PipelineEmailSent {
		t.Fatalf("foreign dkim advanced the status: %s %v", status(), err)
	}
	// a quote of our Message-ID proves the sender saw our mail
	threaded := base
	threaded.Subject, threaded.InReplyTo = "Re: Erasure request 3", "<OURS-1@delistd.example>"
	got, _, err = RecordReply(store, &threaded, false)
	if err != nil || got.NeedsReview || status() != history.PipelineConfirmed {
		t.Fatalf("threaded reply should advance: review=%v status=%s err=%v", got.NeedsReview, status(), err)
	}
}

func TestAuthenticated(t *testing.T) {
	for _, tc := range []struct {
		auth, from string
		want       bool
	}{
		{"", "acme.example", false},
		{"mx; spf=pass", "acme.example", false},
		{"mx; dmarc=pass header.from=acme.example", "acme.example", true},
		{"mx; dkim=pass header.d=acme.example", "acme.example", true},
		{"mx; dkim=pass header.i=@mail.acme.example", "acme.example", true},
		{"mx; dkim=pass header.i=bounce@acme.example", "mail.acme.example", true},
		{"mx; dkim=pass header.d=evil.example", "acme.example", false},
		{"mx; dkim=fail header.d=acme.example", "acme.example", false},
		{"mx; dkim=pass header.d=notacme.example", "acme.example", false},
	} {
		if got := (&Email{AuthResults: tc.auth, FromDomain: tc.from}).Authenticated(); got != tc.want {
			t.Errorf("%q from %q: got %v want %v", tc.auth, tc.from, got, tc.want)
		}
	}
}
