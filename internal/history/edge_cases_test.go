// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"errors"
	"testing"
	"time"
)

func TestPipelineRankOrdersStages(t *testing.T) {
	order := []PipelineStatus{PipelineEmailSent, PipelineAwaitingResponse, PipelineFormRequired, PipelineAwaitingCaptcha,
		PipelineCaptchaSolved, PipelineFormFilled, PipelineAwaitingConfirmation, PipelineRejected, PipelineConfirmed}
	for i := 1; i < len(order); i++ {
		if PipelineRank(order[i]) <= PipelineRank(order[i-1]) {
			t.Errorf("%s (%d) should rank above %s (%d)", order[i], PipelineRank(order[i]), order[i-1], PipelineRank(order[i-1]))
		}
	}
	if PipelineRank("bogus") != 0 || PipelineRank("") != 0 {
		t.Error("unknown stages must rank 0")
	}
	if PipelineRank(PipelineNoData) != PipelineRank(PipelineFailed) {
		t.Error("terminal stages share a rank")
	}
}

func TestActorLabel(t *testing.T) {
	for actor, want := range map[string]string{
		"mcp:":       "Recorded by an AI agent",
		"mcp:claude": "Recorded by an AI agent (claude)",
		"":           "",
		"human":      "",
	} {
		if got := (PendingTask{Actor: actor}).ActorLabel(); got != want {
			t.Errorf("ActorLabel(%q) = %q, want %q", actor, got, want)
		}
	}
}

func TestFormStatusPrecedence(t *testing.T) {
	for _, tc := range []struct {
		stage  PipelineStatus
		task   string
		taskID int64
		want   string
	}{
		{PipelineNoData, "pending", 3, "resolved"},
		{PipelineEmailSent, "completed", 3, "filled"},
		{PipelineEmailSent, "skipped", 3, "skipped"},
		{PipelineEmailSent, "pending", 3, "captcha"},
		{PipelineFormFilled, "", 0, "filled"},
		{PipelineConfirmed, "", 0, "filled"},
	} {
		if got := formStatus(tc.stage, tc.task, tc.taskID); got != tc.want {
			t.Errorf("formStatus(%s,%s,%d) = %q, want %q", tc.stage, tc.task, tc.taskID, got, tc.want)
		}
	}
}

func TestJournalUnrecordedAccountReplays(t *testing.T) {
	s := newTestStore(t)
	if err := s.JournalUnrecordedAccount(&AccountRequest{ProfileID: "alice", PlatformID: "plat", To: "dpo@plat.example",
		Subject: "Delete my account", MessageID: "<acc1@x>", SentAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.UnrecordedSendSince("account", "alice", "plat"); !ok {
		t.Fatal("account send not journaled")
	}
	if _, ok := s.UnrecordedSendSince("broker", "alice", "plat"); ok {
		t.Error("account entry visible as broker send")
	}
	if got := s.UnrecordedSendsSince("account", "alice"); len(got) != 1 {
		t.Errorf("UnrecordedSendsSince = %v", got)
	}
	s.replayUnrecorded()
	reqs, err := s.AccountRequests("alice")
	if err != nil {
		t.Fatal(err)
	}
	got, ok := reqs["plat"]
	if !ok || got.To != "dpo@plat.example" || got.Subject != "Delete my account" || got.MessageID != "<acc1@x>" || got.Method != AccountMailSMTP || got.Status != "sent" {
		t.Fatalf("replayed account request = %+v", got)
	}
	// journaling the same message again must not store a second row
	if err := s.JournalUnrecordedAccount(&AccountRequest{ProfileID: "alice", PlatformID: "plat", MessageID: "<acc1@x>", SentAt: got.SentAt}); err != nil {
		t.Fatal(err)
	}
	s.replayUnrecorded()
	n, err := s.countAccountRequestsSince("alice", time.Now().Add(-time.Hour))
	if err != nil || n != 1 {
		t.Errorf("account requests after second replay = %d, %v; want 1", n, err)
	}
}

func TestSetBrokerResponseUnverifiedScopedToProfile(t *testing.T) {
	s := newTestStore(t)
	r := addBrokerResponseForProfile(t, s, "alice", "acme")
	if err := s.SetBrokerResponseUnverified(r.ID, "alice", true, HeldNotPassed); err != nil {
		t.Fatal(err)
	}
	if got := findBrokerResponseByID(t, s, r.ID); !got.Unverified || got.HeldReason != HeldNotPassed {
		t.Fatal("unverified or its reason not stored")
	}
	if err := s.SetBrokerResponseUnverified(r.ID, "bob", false, ""); err != nil {
		t.Fatal(err)
	}
	if !findBrokerResponseByID(t, s, r.ID).Unverified {
		t.Fatal("another profile cleared the flag")
	}
	if err := s.SetBrokerResponseUnverified(r.ID, "alice", false, ""); err != nil {
		t.Fatal(err)
	}
	if findBrokerResponseByID(t, s, r.ID).Unverified {
		t.Fatal("flag not cleared")
	}
}

func TestSetBrokerResponseTypeGuards(t *testing.T) {
	s := newTestStore(t)
	r := addBrokerResponseForProfile(t, s, "alice", "acme")
	if err := s.SetBrokerResponseType(r.ID, "alice", "bounced"); !errors.Is(err, ErrBadReplyType) {
		t.Errorf("unassignable type err = %v, want ErrBadReplyType", err)
	}
	if err := s.SetBrokerResponseType(r.ID, "alice", ""); !errors.Is(err, ErrBadReplyType) {
		t.Errorf("empty type err = %v", err)
	}
	if err := s.SetBrokerResponseType(r.ID, "bob", "success"); err == nil {
		t.Error("another profile's reply was accepted")
	}
	if err := s.SetBrokerResponseType(99999, "alice", "success"); err == nil {
		t.Error("missing reply accepted")
	}
	if got := findBrokerResponseByID(t, s, r.ID); got.ResponseType == "success" || got.Reviewed {
		t.Errorf("guarded call changed the reply: %+v", got)
	}
}

func TestSetBrokerResponseTypeStageRules(t *testing.T) {
	sent := time.Now().UTC().Add(-48 * time.Hour)
	setup := func(t *testing.T, replyAt time.Time) (*Store, *BrokerResponse) {
		s := newTestStore(t)
		if err := s.Add(&Record{ProfileID: "alice", BrokerID: "acme", BrokerName: "Acme", Status: StatusSent, SentAt: sent}); err != nil {
			t.Fatal(err)
		}
		r := &BrokerResponse{ProfileID: "alice", BrokerID: "acme", BrokerName: "Acme", ResponseType: "pending", NeedsReview: true, ReceivedAt: replyAt}
		if err := s.AddBrokerResponse(r); err != nil {
			t.Fatal(err)
		}
		return s, r
	}
	stage := func(s *Store) PipelineStatus {
		got, err := s.LatestRequests("alice")
		if err != nil || len(got) != 1 {
			t.Fatalf("LatestRequests = %v, %v", got, err)
		}
		return got[0].PipelineStatus
	}
	t.Run("moves stage", func(t *testing.T) {
		for typ, want := range manualReplyStatus {
			if typ == "no_data_held" {
				continue
			}
			s, r := setup(t, sent.Add(time.Hour))
			if err := s.SetBrokerResponseType(r.ID, "alice", typ); err != nil {
				t.Fatal(err)
			}
			if got := stage(s); got != want {
				t.Errorf("%s: stage = %s, want %s", typ, got, want)
			}
			stored := findBrokerResponseByID(t, s, r.ID)
			if stored.ResponseType != typ || stored.Confidence != 1.0 || stored.NeedsReview || !stored.Reviewed {
				t.Errorf("%s: stored = %+v", typ, stored)
			}
		}
	})
	t.Run("reply older than the send leaves stage", func(t *testing.T) {
		s, r := setup(t, sent.Add(-time.Hour))
		if err := s.SetBrokerResponseType(r.ID, "alice", "success"); err != nil {
			t.Fatal(err)
		}
		if got := stage(s); got == PipelineConfirmed {
			t.Error("a reply that predates the request confirmed it")
		}
		if findBrokerResponseByID(t, s, r.ID).ResponseType != "success" {
			t.Error("type still stored")
		}
	})
	t.Run("newer reply behind it leaves stage", func(t *testing.T) {
		s, r := setup(t, sent.Add(time.Hour))
		if err := s.AddBrokerResponse(&BrokerResponse{ProfileID: "alice", BrokerID: "acme", ResponseType: "pending", ReceivedAt: sent.Add(2 * time.Hour)}); err != nil {
			t.Fatal(err)
		}
		if err := s.SetBrokerResponseType(r.ID, "alice", "success"); err != nil {
			t.Fatal(err)
		}
		if got := stage(s); got == PipelineConfirmed {
			t.Error("an out-of-date reply confirmed the request")
		}
	})
}

func TestMarkBrokerResponseReviewedAppliesVerdict(t *testing.T) {
	sent := time.Now().UTC().Add(-48 * time.Hour)
	s := newTestStore(t)
	if err := s.Add(&Record{ProfileID: "alice", BrokerID: "acme", BrokerName: "Acme", Status: StatusSent, SentAt: sent}); err != nil {
		t.Fatal(err)
	}
	r := &BrokerResponse{ProfileID: "alice", BrokerID: "acme", ResponseType: "success", NeedsReview: true, Unverified: true, Confidence: 0.4, ReceivedAt: sent.Add(time.Hour)}
	if err := s.AddBrokerResponse(r); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkBrokerResponseReviewed(r.ID, "bob"); err == nil {
		t.Error("other profile could review")
	}
	if err := s.MarkBrokerResponseReviewed(r.ID, "alice"); err != nil {
		t.Fatal(err)
	}
	got, _ := s.LatestRequests("alice")
	if got[0].PipelineStatus != PipelineConfirmed {
		t.Errorf("stage = %s, want confirmed", got[0].PipelineStatus)
	}
	if st := findBrokerResponseByID(t, s, r.ID); st.NeedsReview || st.Unverified || !st.Reviewed {
		t.Errorf("flags after review: %+v", st)
	}
}

func TestResolveProfileForReplyPrefersMessageID(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC()
	for p, mid := range map[string]string{"alice": "<A1@x>", "bob": "<B1@x>"} {
		if err := s.Add(&Record{ProfileID: p, BrokerID: "acme", BrokerName: "Acme", Status: StatusSent, SentAt: now, MessageID: mid}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ResolveProfileForReply("acme", []string{"  <b1@X> ", ""})
	if err != nil || got != "bob" {
		t.Errorf("by message id = %q, %v; want bob", got, err)
	}
	if _, err := s.ResolveProfileForReply("acme", nil); err != nil {
		t.Errorf("fallback with no refs failed: %v", err)
	}
	if got, err := s.ResolveProfileForReply("acme", []string{"<nomatch@x>"}); err != nil || got == "" {
		t.Errorf("fallback after unmatched ref = %q, %v", got, err)
	}
}

func TestMoreQueriesFailOnAClosedDatabase(t *testing.T) {
	s := newTestStore(t)
	r := addBrokerResponseForProfile(t, s, "p", "b")
	if err := s.db.Close(); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	calls := map[string]func() error{
		"SetBrokerResponseType":       func() error { return s.SetBrokerResponseType(r.ID, "p", "success") },
		"MarkBrokerResponseReviewed":  func() error { return s.MarkBrokerResponseReviewed(r.ID, "p") },
		"SetBrokerResponseUnverified": func() error { return s.SetBrokerResponseUnverified(r.ID, "p", true, "") },
		"UpdateBrokerResponseBody":    func() error { return s.UpdateBrokerResponseBody(r.ID, "p", "x") },
		"AddBrokerResponse":           func() error { return s.AddBrokerResponse(&BrokerResponse{ProfileID: "p", ReceivedAt: now}) },
		"AddBrokerResponseIfNew": func() error {
			_, err := s.AddBrokerResponseIfNew(&BrokerResponse{ProfileID: "p", ReceivedAt: now})
			return err
		},
		"GetAllBrokerResponses":  func() error { _, err := s.GetAllBrokerResponses(); return err },
		"GetResponseStats":       func() error { _, err := s.GetResponseStats("p"); return err },
		"UpdatePipelineStatus":   func() error { return s.UpdatePipelineStatus("p", "b", PipelineConfirmed) },
		"OverridePipelineStatus": func() error { return s.OverridePipelineStatus("p", "b", PipelineConfirmed) },
		"AddPendingTask":         func() error { return s.AddPendingTask(&PendingTask{ProfileID: "p", BrokerID: "b"}) },
		"GetPendingTasks":        func() error { _, err := s.GetPendingTasks("p", "", "pending"); return err },
		"GetFormsWithStatus":     func() error { _, err := s.GetFormsWithStatus("p"); return err },
		"GetActionItems":         func() error { _, err := s.GetActionItems("p"); return err },
		"MatchingResponseIDs":    func() error { _, err := s.MatchingResponseIDs("p", "x"); return err },
		"ResolveProfileForReply": func() error { _, err := s.ResolveProfileForReply("b", []string{"<a@b>"}); return err },
		"CountSentSinceProfiles": func() error { _, err := s.CountSentSinceProfiles([]string{"p"}, now); return err },
	}
	for name, call := range calls {
		if err := call(); err == nil {
			t.Errorf("%s succeeded on a closed database", name)
		}
	}
}
