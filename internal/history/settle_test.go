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
