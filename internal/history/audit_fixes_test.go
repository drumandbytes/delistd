// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"sync"
	"testing"
	"time"
)

func TestResolveProfileForReplyFollowsMessageID(t *testing.T) {
	s := newTestStore(t)
	now := time.Now()
	for _, r := range []Record{
		{ProfileID: "alice", BrokerID: "spokeo", Status: StatusSent, MessageID: "<AAA@x.example>", SentAt: now.Add(-48 * time.Hour)},
		{ProfileID: "bob", BrokerID: "spokeo", Status: StatusSent, MessageID: "<BBB@x.example>", SentAt: now.Add(-24 * time.Hour)},
	} {
		r.BrokerName, r.Email, r.Template = "Spokeo", "p@spokeo.example", "gdpr"
		if err := s.Add(&r); err != nil {
			t.Fatal(err)
		}
	}
	// the reply quotes alice's message: bob mailed last but does not own it
	got, err := s.ResolveProfileForReply("spokeo", []string{"", "<other@y>", "aaa@X.example"})
	if err != nil || got != "alice" {
		t.Fatalf("reply to alice's mail resolved to %q, %v", got, err)
	}
	// no usable reference: the most recent sender, as before
	if got, _ := s.ResolveProfileForReply("spokeo", nil); got != "bob" {
		t.Errorf("no refs resolved to %q, want bob", got)
	}
	if got, _ := s.ResolveProfileForReply("spokeo", []string{"<nope@z>"}); got != "bob" {
		t.Errorf("unknown ref resolved to %q, want bob", got)
	}
	// a message id of another broker's request does not match
	if got, _ := s.ResolveProfileForReply("acme", []string{"<AAA@x.example>"}); got != DefaultProfileID {
		t.Errorf("other broker resolved to %q", got)
	}
}

func TestResolveProfileSurvivesDeleteAllHistory(t *testing.T) {
	s := newTestStore(t)
	addRecordForProfile(t, s, "alice", "spokeo", StatusSent, time.Now())
	if err := s.AddBrokerResponse(&BrokerResponse{ProfileID: "alice", BrokerID: "spokeo", BrokerName: "Spokeo", ResponseType: "success"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteAllHistory("alice"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.ResolveProfileForBroker("spokeo"); got != "alice" {
		t.Errorf("after DeleteAllHistory a later reply resolved to %q, want alice", got)
	}
}

func TestCountSentSinceProfilesSumsMailbox(t *testing.T) {
	s := newTestStore(t)
	now := time.Now()
	addRecordForProfile(t, s, "alice", "a", StatusSent, now)
	addRecordForProfile(t, s, "alice", "b", StatusSent, now)
	addRecordForProfile(t, s, "bob", "a", StatusSent, now)
	addRecordForProfile(t, s, "carol", "a", StatusSent, now)
	n, err := s.CountSentSinceProfiles([]string{"alice", "bob"}, now.Add(-time.Hour))
	if err != nil || n != 3 {
		t.Errorf("alice+bob = %d, %v; want 3", n, err)
	}
}

func TestAddBrokerResponseIfNewConcurrent(t *testing.T) {
	s := newTestStore(t)
	at := time.Now().Add(-time.Hour)
	var wg sync.WaitGroup
	var mu sync.Mutex
	inserted := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := s.AddBrokerResponseIfNew(&BrokerResponse{ProfileID: "p", BrokerID: "b", BrokerName: "B", ResponseType: "success", EmailSubject: "Re: x", ReceivedAt: at})
			if err != nil {
				t.Error(err)
			}
			if ok {
				mu.Lock()
				inserted++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	rows, _ := s.GetBrokerResponses("p", "", false, 10)
	if inserted != 1 || len(rows) != 1 {
		t.Errorf("inserted %d, stored %d rows; want 1 and 1", inserted, len(rows))
	}
	dup := &BrokerResponse{ProfileID: "p", BrokerID: "b", EmailSubject: "Re: x", ReceivedAt: at}
	if ok, _ := s.AddBrokerResponseIfNew(dup); ok || dup.ID != rows[0].ID {
		t.Errorf("duplicate: inserted=%v id=%d want %d", ok, dup.ID, rows[0].ID)
	}
}

func TestConsumeBatchApprovalIsProfileScoped(t *testing.T) {
	s := newTestStore(t)
	if err := s.CreateBatchApproval(BatchApproval{PlanID: "p1", ProfileID: "alice", Digest: "d", Preview: "{}", ExpiresAt: time.Now().Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if err := s.ApproveBatch("p1", "web"); err != nil {
		t.Fatal(err)
	}
	if err := s.ConsumeBatchApproval("bob", "p1", "d"); err == nil {
		t.Fatal("bob spent alice's approval")
	}
	if err := s.ConsumeBatchApproval("alice", "p1", "d"); err != nil {
		t.Fatalf("alice could not spend her approval: %v", err)
	}
}

func TestPrunesStaleRows(t *testing.T) {
	s := newTestStore(t)
	old := time.Now().Add(-72 * time.Hour)
	if err := s.CreateBatchApproval(BatchApproval{PlanID: "old", ProfileID: "p", Digest: "d", Preview: "{}", ExpiresAt: old}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBatchApproval(BatchApproval{PlanID: "new", ProfileID: "p", Digest: "d", Preview: "{}", ExpiresAt: time.Now().Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	var n int
	_ = s.queryRow(`SELECT COUNT(*) FROM batch_approvals`).Scan(&n)
	if n != 1 {
		t.Errorf("batch_approvals rows = %d, want 1 (expired one dropped)", n)
	}

	for _, state := range []string{"submitted", "unknown"} {
		if _, err := s.exec(`INSERT INTO automation_attempts (profile_id, action_key, subject, state, updated_at) VALUES ('p', ?, 's-'||?, ?, ?)`,
			"k-"+state, state, state, time.Now().AddDate(-1, 0, 0)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.ClaimAutomationAction("p", "fresh", "other"); err != nil {
		t.Fatal(err)
	}
	_ = s.queryRow(`SELECT COUNT(*) FROM automation_attempts WHERE action_key IN ('k-submitted','k-unknown')`).Scan(&n)
	if n != 1 {
		t.Errorf("old attempts left = %d, want only the unknown one", n)
	}
}

func TestBrokersByMessageID(t *testing.T) {
	s := newTestStore(t)
	now := time.Now()
	for _, r := range []Record{
		{ProfileID: "alice", BrokerID: "spokeo", BrokerName: "Spokeo", MessageID: "<AAA@x.example>", SentAt: now.Add(-48 * time.Hour)},
		{ProfileID: "bob", BrokerID: "acme", BrokerName: "Acme", MessageID: "<bbb@x.example>", SentAt: now.Add(-24 * time.Hour)},
		{ProfileID: "bob", BrokerID: "nomsg", BrokerName: "No id", MessageID: "", SentAt: now},
	} {
		r.Email, r.Template, r.Status = "p@x.example", "gdpr", StatusSent
		if err := s.Add(&r); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.BrokersByMessageID()
	if err != nil || len(got) != 2 {
		t.Fatalf("got %v, %v", got, err)
	}
	if b := got["aaa@x.example"]; b.ID != "spokeo" || b.Name != "Spokeo" {
		t.Errorf("aaa = %+v", b)
	}
	if got[NormalizeMessageID(" <BBB@x.example> ")].ID != "acme" {
		t.Errorf("bbb = %+v", got)
	}
}
