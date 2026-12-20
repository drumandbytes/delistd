// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"testing"
	"time"
)

func TestSetBrokerResponseAsksAdIDIsProfileScoped(t *testing.T) {
	s := newTestStore(t)
	r := BrokerResponse{ProfileID: "a", BrokerID: "acme", BrokerName: "Acme", ResponseType: "other", ReceivedAt: time.Now()}
	if err := s.AddBrokerResponse(&r); err != nil {
		t.Fatal(err)
	}
	asks := func(profile string) bool {
		t.Helper()
		got, err := s.GetBrokerResponseByID(r.ID, profile)
		if err != nil || got == nil {
			t.Fatalf("lookup: %v %v", got, err)
		}
		return got.AsksAdID
	}
	if asks("a") {
		t.Fatal("must start false")
	}
	if err := s.SetBrokerResponseAsksAdID(r.ID, "b", true); err != nil {
		t.Fatal(err)
	}
	if asks("a") {
		t.Error("another profile's call changed the reply")
	}
	if err := s.SetBrokerResponseAsksAdID(r.ID, "a", true); err != nil {
		t.Fatal(err)
	}
	if !asks("a") {
		t.Error("asks_ad_id not set")
	}
	if err := s.SetBrokerResponseAsksAdID(r.ID, "a", false); err != nil {
		t.Fatal(err)
	}
	if asks("a") {
		t.Error("asks_ad_id not cleared")
	}
}
