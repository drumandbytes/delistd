// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package inbox

import (
	"bufio"
	"context"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
)

func newCovStore(t *testing.T) *history.Store {
	t.Helper()
	s, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestPipelineStatusForNoDataAndBounced(t *testing.T) {
	for typ, want := range map[ResponseType]history.PipelineStatus{
		ResponseSuccess:              history.PipelineConfirmed,
		ResponseNoData:               history.PipelineNoData,
		ResponseFormRequired:         history.PipelineFormRequired,
		ResponseConfirmationRequired: history.PipelineAwaitingConfirmation,
		ResponseRejected:             history.PipelineRejected,
		ResponsePending:              history.PipelineAwaitingResponse,
		ResponseUnknown:              history.PipelineAwaitingResponse,
		ResponseBounced:              history.PipelineAwaitingResponse,
	} {
		if got := pipelineStatusFor(typ); got != want {
			t.Errorf("pipelineStatusFor(%s) = %s, want %s", typ, got, want)
		}
	}
}

func TestReplyKey(t *testing.T) {
	at := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	if got := replyKey(&Email{MessageID: "<id@x>", From: "a@b", ReceivedAt: at}); got != "<id@x>" {
		t.Errorf("message id not used: %q", got)
	}
	a := replyKey(&Email{From: "a@b.example", Subject: "s", ReceivedAt: at})
	if !strings.HasPrefix(a, "sha256:") || a != replyKey(&Email{From: "a@b.example", Subject: "s", ReceivedAt: at}) {
		t.Errorf("hash key not stable: %q", a)
	}
	for name, other := range map[string]*Email{
		"from":    {From: "c@b.example", Subject: "s", ReceivedAt: at},
		"subject": {From: "a@b.example", Subject: "t", ReceivedAt: at},
		"time":    {From: "a@b.example", Subject: "s", ReceivedAt: at.Add(time.Second)},
	} {
		if replyKey(other) == a {
			t.Errorf("key ignores %s", name)
		}
	}
}

func TestMigrateNoDataResponsesSubjectOnlyAndIdempotent(t *testing.T) {
	typ, _, _ := ClassifyBySubjectOnly("No records found for your request")
	if typ != ResponseNoData {
		t.Skipf("subject not classified as no data (%s)", typ)
	}
	s := newCovStore(t)
	bodyless := history.BrokerResponse{ProfileID: "default", BrokerID: "acme", BrokerName: "Acme", ResponseType: "rejected",
		EmailSubject: "No records found for your request", ReceivedAt: time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)}
	other := history.BrokerResponse{ProfileID: "default", BrokerID: "beta", BrokerName: "Beta", ResponseType: "rejected",
		EmailSubject: "Request denied", ReceivedAt: time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)}
	for _, r := range []*history.BrokerResponse{&bodyless, &other} {
		if err := s.AddBrokerResponse(r); err != nil {
			t.Fatal(err)
		}
	}
	if err := MigrateNoDataResponses(s); err != nil {
		t.Fatal(err)
	}
	got, _ := s.GetBrokerResponseByID(bodyless.ID, "default")
	if got == nil || got.ResponseType != "no_data_held" {
		t.Fatalf("subject-only reply = %+v", got)
	}
	if got, _ := s.GetBrokerResponseByID(other.ID, "default"); got == nil || got.ResponseType != "rejected" {
		t.Fatalf("unrelated reply relabelled: %+v", got)
	}
	// the marker keeps a second run from touching replies saved later
	late := history.BrokerResponse{ProfileID: "default", BrokerID: "gamma", BrokerName: "Gamma", ResponseType: "rejected",
		EmailSubject: "No records found for your request", ReceivedAt: time.Date(2026, 5, 2, 12, 0, 0, 0, time.UTC)}
	if err := s.AddBrokerResponse(&late); err != nil {
		t.Fatal(err)
	}
	if err := MigrateNoDataResponses(s); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.GetBrokerResponseByID(late.ID, "default"); got == nil || got.ResponseType != "rejected" {
		t.Fatalf("second migration run relabelled a later reply: %+v", got)
	}
}

func TestRecordReplyReclassifyBranches(t *testing.T) {
	sent := time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)
	setup := func(t *testing.T) *history.Store {
		s := newCovStore(t)
		if err := s.Add(&history.Record{ProfileID: "jane", BrokerID: "acme", BrokerName: "Acme", Email: "privacy@acme.example", Template: "gdpr", Status: history.StatusSent, SentAt: sent}); err != nil {
			t.Fatal(err)
		}
		return s
	}
	mail := func(body string) *Email {
		return &Email{From: "privacy@acme.example", BrokerID: "acme", BrokerName: "Acme", Subject: "Re: request", Body: body,
			ReceivedAt: sent.Add(24 * time.Hour), AuthResults: "mx.example; dmarc=pass header.from=acme.example"}
	}

	t.Run("accepted reply is left alone", func(t *testing.T) {
		s := setup(t)
		if _, _, err := RecordReply(s, mail("We have received your request and are processing it."), false); err != nil {
			t.Fatal(err)
		}
		all, _ := s.GetAllBrokerResponses()
		if err := s.SetBrokerResponseType(all[0].ID, "jane", "rejected"); err != nil {
			t.Fatal(err)
		}
		_, outcome, err := RecordReply(s, mail("We have deleted your personal data from our systems."), true)
		if err != nil || outcome != ReplySeen {
			t.Fatalf("outcome %v, err %v; want ReplySeen", outcome, err)
		}
		got, _ := s.GetBrokerResponseByID(all[0].ID, "jane")
		if got.ResponseType != "rejected" || got.Confidence != 1.0 {
			t.Errorf("rescan overwrote a person's decision: %+v", got)
		}
	})

	t.Run("reclassify fills a missing body and flips the type", func(t *testing.T) {
		s := setup(t)
		if err := s.AddBrokerResponse(&history.BrokerResponse{ProfileID: "jane", BrokerID: "acme", BrokerName: "Acme", ResponseType: "pending",
			EmailSubject: "Re: request", ReceivedAt: sent.Add(24 * time.Hour)}); err != nil {
			t.Fatal(err)
		}
		_, outcome, err := RecordReply(s, mail("We have deleted your personal data from our systems."), true)
		if err != nil || outcome != ReplyUpdated {
			t.Fatalf("outcome %v, err %v; want ReplyUpdated", outcome, err)
		}
		all, _ := s.GetAllBrokerResponses()
		if len(all) != 1 || all[0].ResponseType != "success" || all[0].EmailBody == "" {
			t.Fatalf("stored reply = %+v", all)
		}
	})

	t.Run("no-data reply resolves the request, also when seen again", func(t *testing.T) {
		s := setup(t)
		e := mail("We do not have any records of you in our database.")
		got, outcome, err := RecordReply(s, e, false)
		if err != nil || outcome != ReplyNew || got.Type != ResponseNoData {
			t.Fatalf("got %s %v %v", got.Type, outcome, err)
		}
		reqs, _ := s.GetAllRequests("jane")
		if reqs[0].PipelineStatus != history.PipelineNoData {
			t.Fatalf("stage = %s, want no_data_held", reqs[0].PipelineStatus)
		}
		// the stage drifts back to rejected; a repeat scan (dedupe path) re-resolves
		if err := s.OverridePipelineStatus("jane", "acme", history.PipelineRejected); err != nil {
			t.Fatal(err)
		}
		if _, outcome, err := RecordReply(s, e, false); err != nil || outcome != ReplySeen {
			t.Fatalf("repeat: %v %v", outcome, err)
		}
		reqs, _ = s.GetAllRequests("jane")
		if reqs[0].PipelineStatus != history.PipelineNoData {
			t.Errorf("repeat scan did not re-resolve: %s", reqs[0].PipelineStatus)
		}
		// reclassify of the same stored reply takes the update branch and resolves too
		if err := s.OverridePipelineStatus("jane", "acme", history.PipelineRejected); err != nil {
			t.Fatal(err)
		}
		if _, outcome, err := RecordReply(s, e, true); err != nil || outcome != ReplyUpdated {
			t.Fatalf("reclassify: %v %v", outcome, err)
		}
		reqs, _ = s.GetAllRequests("jane")
		if reqs[0].PipelineStatus != history.PipelineNoData {
			t.Errorf("reclassify did not resolve: %s", reqs[0].PipelineStatus)
		}
	})
}

func TestRecordReplyForProfileFailsOnClosedStore(t *testing.T) {
	s := newCovStore(t)
	_ = s.Close()
	e := &Email{BrokerID: "acme", Subject: "Re: x", Body: "We have deleted your data.", ReceivedAt: time.Now()}
	for _, reclassify := range []bool{false, true} {
		if _, _, err := RecordReplyForProfile(s, e, "jane", reclassify); err == nil {
			t.Errorf("reclassify=%v: closed store returned no error", reclassify)
		}
	}
}

func TestMigrateNoDataResponsesClosedStore(t *testing.T) {
	s := newCovStore(t)
	_ = s.Close()
	if err := MigrateNoDataResponses(s); err == nil {
		t.Error("closed store returned no error")
	}
}

func TestScanAccountRepliesNothingWaitingOnClosedStore(t *testing.T) {
	s := newCovStore(t)
	_ = s.Close()
	m := NewMonitor(config.InboxConfig{}, nil)
	if _, err := m.ScanAccountReplies(context.Background(), s, 7); err == nil {
		t.Error("closed store returned no error")
	}
}

// IMAP over a non-implicit port must refuse a server without STARTTLS rather than send the password in clear.
func TestConnectRefusesServerWithoutSTARTTLS(t *testing.T) {
	sawLogin := make(chan bool, 1)
	addr := fakeIMAPServer(t, func(conn net.Conn, br *bufio.Reader) error {
		if err := writeLines(conn, "* OK [CAPABILITY IMAP4rev1] ready"); err != nil {
			return err
		}
		for {
			tag, rest, err := readCommandLine(br)
			if err != nil {
				return err
			}
			switch strings.ToUpper(strings.Fields(rest)[0]) {
			case "CAPABILITY":
				err = writeLines(conn, "* CAPABILITY IMAP4rev1", tag+" OK done")
			case "LOGIN":
				sawLogin <- true
				err = writeLines(conn, tag+" OK")
			default:
				err = writeLines(conn, tag+" BAD")
			}
			if err != nil {
				return err
			}
		}
	})
	host, portStr, _ := net.SplitHostPort(addr)
	port, _ := strconv.Atoi(portStr)
	m := NewMonitor(config.InboxConfig{Server: host, Port: port, Email: "jane@example.org", Password: "pw"}, nil)
	err := m.Connect(context.Background())
	if err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatalf("Connect err = %v, want a STARTTLS refusal", err)
	}
	select {
	case <-sawLogin:
		t.Fatal("password sent over a plaintext connection")
	default:
	}
}
