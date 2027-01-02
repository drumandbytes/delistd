// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"testing"
	"time"
)

func TestSettleBrokerClosesTheLinkWithoutConfirming(t *testing.T) {
	s := newTestStore(t)
	if err := s.Add(&Record{ProfileID: "default", BrokerID: "b", BrokerName: "B", Email: "e", Template: "gdpr", Status: StatusSent, SentAt: time.Now().Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := s.AddBrokerResponse(&BrokerResponse{ProfileID: "default", BrokerID: "b", BrokerName: "B", ResponseType: "confirmation_required", ConfirmURL: "https://b.example/c", ReceivedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if a, err := s.GetActionItems("default"); err != nil || len(a.Confirms) != 1 {
		t.Fatalf("before: %+v %v", a.Confirms, err)
	}
	if err := s.SettleBroker("default", "b", "completed"); err != nil {
		t.Fatal(err)
	}
	a, err := s.GetActionItems("default")
	if err != nil || len(a.Confirms) != 0 {
		t.Errorf("after: %+v %v", a.Confirms, err)
	}
	if recs, _ := s.GetAllRequests("default"); recs[0].PipelineStatus == PipelineConfirmed {
		t.Error("opening a link does not confirm a removal")
	}
}

func TestVerifiedIDDemandNeedsAPerson(t *testing.T) {
	s := newTestStore(t)
	if err := s.Add(&Record{ProfileID: "default", BrokerID: "b", BrokerName: "B", Email: "e", Template: "gdpr", Status: StatusSent, SentAt: time.Now().Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := s.AddBrokerResponse(&BrokerResponse{ProfileID: "default", BrokerID: "b", BrokerName: "B", ResponseType: "form_required", AsksIDDoc: true, ReceivedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	a, err := s.GetActionItems("default")
	if err != nil || len(a.Reviews) != 1 {
		t.Fatalf("a demand for ID must be listed: %+v %v", a.Reviews, err)
	}
	req, err := s.RequestAnsweredBy("default", "b", time.Now())
	if err != nil || req == nil {
		t.Fatal(err)
	}
	slot := IDRefusal{ProfileID: "default", BrokerID: "b", RequestID: req.ID}
	if err := s.ClaimIDRefusal(slot); err != nil {
		t.Fatal(err)
	}
	if sent, _ := s.GetActionItems("default"); len(sent.Reviews) != 0 {
		t.Errorf("an answered demand needs nothing more: %+v", sent.Reviews)
	}
	if err := s.ReleaseIDRefusal(slot); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkBrokerResponseReviewed(a.Reviews[0].ID, "default"); err != nil {
		t.Fatal(err)
	}
	if a, _ = s.GetActionItems("default"); len(a.Reviews) != 0 {
		t.Errorf("a reviewed demand is done with: %+v", a.Reviews)
	}
}
