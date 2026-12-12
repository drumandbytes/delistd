// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package reclassify

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/imaptest"
	_ "modernc.org/sqlite"
)

func TestRunWithoutStoreOrResponses(t *testing.T) {
	if _, err := Run(context.Background(), nil, nil, nil); err == nil {
		t.Error("a missing store must be an error")
	}
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	sum, err := Run(context.Background(), store, nil, nil)
	if err != nil || sum.Total != 0 {
		t.Errorf("empty history: %+v, %v", sum, err)
	}
}

func seed(t *testing.T, store *history.Store, id, brokerID, respType, subject, body string) {
	t.Helper()
	seedAt(t, store, brokerID, respType, subject, body, time.Now())
}

func seedAt(t *testing.T, store *history.Store, brokerID, respType, subject, body string, at time.Time) {
	t.Helper()
	if err := store.AddBrokerResponse(&history.BrokerResponse{
		ProfileID: "default", BrokerID: brokerID, BrokerName: brokerID, ResponseType: respType,
		EmailFrom: "privacy@" + brokerID + ".example", EmailSubject: subject, EmailBody: body, ReceivedAt: at,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestRunReclassifiesWithAndWithoutBodies(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	// A deletion confirmation saved as "unknown" is fixed from its body...
	seed(t, store, "1", "acme", "unknown", "Your request", "We have deleted your data and removed all records as requested.")
	// ...and a body-less one falls back to its subject.
	seed(t, store, "2", "globex", "unknown", "Please use our web form to submit your request", "")

	sum, err := Run(context.Background(), store, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Total != 2 || sum.Updated < 1 || sum.Updated+sum.Unchanged != 2 {
		t.Errorf("summary = %+v", sum)
	}
	if sum.Success+sum.FormRequired+sum.ConfirmRequired+sum.Pending+sum.Rejected+sum.NoData+sum.Unknown != 2 {
		t.Errorf("every reply must be counted once: %+v", sum)
	}
	again, err := Run(context.Background(), store, nil, nil)
	if err != nil || again.Updated != 0 {
		t.Errorf("a second run must change nothing: %+v, %v", again, err)
	}
}

func TestRunBackfillsMissingBodiesFromTheInbox(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	// two distinct replies share a subject; each must get its own body
	first := time.Now().Add(-72 * time.Hour).Truncate(time.Second).UTC()
	second := first.Add(48 * time.Hour)
	seedAt(t, store, "acme", "unknown", "Re: your request", "", first)
	seedAt(t, store, "acme", "unknown", "Re: your request", "", second)

	srv := imaptest.StartWith(t, imaptest.Options{Move: false})
	// the Date header carries another zone, as real mail does
	srv.DeliverAt(t, "INBOX", "privacy@acme.example", "Re: your request", "We have received your request and are processing it.", first.In(time.FixedZone("EET", 2*3600)))
	srv.DeliverAt(t, "INBOX", "privacy@acme.example", "Re: your request", "We have deleted your data and removed all records as requested.", second)
	brokers := []broker.Broker{{ID: "acme", Name: "Acme", Email: "privacy@acme.example"}}

	sum, err := Run(context.Background(), store, []config.InboxConfig{srv.Inbox}, brokers)
	if err != nil {
		t.Fatal(err)
	}
	if sum.BodiesUpdated != 2 {
		t.Errorf("BodiesUpdated = %d, want 2 (%+v)", sum.BodiesUpdated, sum)
	}
	all, _ := store.GetAllBrokerResponses()
	if len(all) != 2 {
		t.Fatalf("responses = %+v", all)
	}
	for _, r := range all {
		want := "processing"
		if r.ReceivedAt.Equal(second) {
			want = "deleted"
		}
		if !strings.Contains(r.EmailBody, want) {
			t.Errorf("reply received %v got body %q, want the one saying %q", r.ReceivedAt, r.EmailBody, want)
		}
	}

	// An unreachable inbox is skipped, not fatal.
	down := []config.InboxConfig{{Enabled: true, Server: "127.0.0.1", Port: 1, Email: "a", Password: "p"}}
	seed(t, store, "2", "acme", "unknown", "Another", "")
	if _, err := Run(context.Background(), store, down, brokers); err != nil {
		t.Errorf("unreachable inbox must not fail the run: %v", err)
	}

	_ = store.Close()
	if _, err := Run(context.Background(), store, nil, nil); err == nil {
		t.Error("a closed store must be an error")
	}
}

func TestRunCountsEveryKindOfReply(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	bodies := []string{
		"We have deleted your data and removed all records as requested.",
		"Please use our web form to submit your request: https://acme.example/optout",
		"Please confirm your request by clicking this link: https://acme.example/confirm?token=abc123",
		"We have no record of you in our systems and were unable to locate any data about you.",
		"We are not a data broker and do not hold consumer data. This request is not in scope.",
		"Thanks, we received your request and will respond within 30 days.",
		"hello there",
	}
	for i, body := range bodies {
		seed(t, store, "", "broker"+string(rune('a'+i)), "unknown", "Re: your request", body)
	}
	sum, err := Run(context.Background(), store, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	counted := sum.Success + sum.FormRequired + sum.ConfirmRequired + sum.Pending + sum.Rejected + sum.NoData + sum.Unknown
	if sum.Total != len(bodies) || counted != len(bodies) {
		t.Fatalf("summary = %+v", sum)
	}
	kinds := 0
	for _, n := range []int{sum.Success, sum.FormRequired, sum.ConfirmRequired, sum.Pending, sum.Rejected, sum.NoData, sum.Unknown} {
		if n > 0 {
			kinds++
		}
	}
	if kinds < 4 {
		t.Errorf("expected the replies to land in several categories, got %+v", sum)
	}
}

// A write failure stops the run with a clear error instead of reporting success.
func TestRunStopsWhenAnUpdateFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	store, err := history.NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	seed(t, store, "1", "acme", "unknown", "Re: request", "We have deleted your data and removed all records as requested.")

	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.Exec(`CREATE TRIGGER block_updates BEFORE UPDATE ON broker_responses BEGIN SELECT RAISE(ABORT, 'read-only for the test'); END`); err != nil {
		t.Fatal(err)
	}

	if _, err := Run(context.Background(), store, nil, nil); err == nil || !strings.Contains(err.Error(), "failed to update response") {
		t.Errorf("err = %v", err)
	}
}

// Reclassify cannot see the auth header, so an unverified-sender hold must
// survive it: still under review, confidence capped, and stable on re-run.
func TestRunKeepsTheUnverifiedSenderHold(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	if err := store.AddBrokerResponse(&history.BrokerResponse{
		ProfileID: "default", BrokerID: "acme", BrokerName: "acme", ResponseType: "unknown",
		EmailFrom: "privacy@acme.example", EmailSubject: "Your request",
		EmailBody: "We have deleted your data and removed all records as requested.", ReceivedAt: time.Now(),
		NeedsReview: true, Confidence: 0.5, Unverified: true,
	}); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := Run(context.Background(), store, nil, nil); err != nil {
			t.Fatal(err)
		}
		all, err := store.GetAllBrokerResponses()
		if err != nil || len(all) != 1 {
			t.Fatalf("%v %v", all, err)
		}
		r := all[0]
		if r.ResponseType != "success" || !r.NeedsReview || r.Confidence > 0.5 || !r.Unverified {
			t.Fatalf("hold lost: %+v", r)
		}
	}
}

// A reply a person typed by hand keeps that type through a rescan.
func TestRunLeavesReviewedRepliesAlone(t *testing.T) {
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	seed(t, store, "1", "acme", "unknown", "Your request", "We have deleted your data and removed all records as requested.")
	rs, _ := store.GetBrokerResponses("default", "", false, 10)
	if err := store.SetBrokerResponseType(rs[0].ID, "default", "rejected"); err != nil {
		t.Fatal(err)
	}
	sum, err := Run(context.Background(), store, nil, nil)
	if err != nil || sum.Updated != 0 || sum.Rejected != 1 {
		t.Fatalf("summary = %+v, %v", sum, err)
	}
	if got, _ := store.GetBrokerResponseByID(rs[0].ID, "default"); got.ResponseType != "rejected" {
		t.Errorf("type after rescan = %q, want rejected", got.ResponseType)
	}
}
