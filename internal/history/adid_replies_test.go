// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestAdIDRepliesClaimOncePerProfileBrokerAndID(t *testing.T) {
	s, err := NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()

	h := AdIDHash("6D9F1F2E-7C34-4B4E-9A53-0C1F2D3E4A5B")
	if h != AdIDHash(" 6d9f1f2e7c344b4e9a530c1f2d3e4a5b ") {
		t.Error("case, dashes and spaces change the hash")
	}
	if h == AdIDHash("11111111-2222-3333-4444-555555555555") {
		t.Error("two IDs share a hash")
	}

	r := AdIDReply{ProfileID: "jane", BrokerID: "acme", IDHash: h, Label: "phone", SentTo: "dpo@acme.example"}
	if err := s.ClaimAdIDReply(r); err != nil {
		t.Fatal(err)
	}
	if err := s.ClaimAdIDReply(r); !errors.Is(err, ErrAdIDReplySent) {
		t.Errorf("second claim: %v", err)
	}
	// another profile or broker has its own slot
	other := r
	other.ProfileID = "kid"
	if err := s.ClaimAdIDReply(other); err != nil {
		t.Errorf("another profile blocked: %v", err)
	}
	other = r
	other.BrokerID = "globex"
	if err := s.ClaimAdIDReply(other); err != nil {
		t.Errorf("another broker blocked: %v", err)
	}

	if err := s.FinishAdIDReply("jane", "acme", h, "<m@x>"); err != nil {
		t.Fatal(err)
	}
	got, err := s.AdIDReplies("jane", "acme")
	if err != nil || len(got) != 1 || got[0].MessageID != "<m@x>" || got[0].Label != "phone" || got[0].SentTo != "dpo@acme.example" || got[0].SentAt.IsZero() {
		t.Fatalf("AdIDReplies = %+v, %v", got, err)
	}

	if err := s.ReleaseAdIDReply("jane", "acme", h); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.AdIDReplies("jane", "acme"); len(got) != 0 {
		t.Errorf("released slot still listed: %+v", got)
	}
	if err := s.ClaimAdIDReply(r); err != nil {
		t.Errorf("claim after release: %v", err)
	}
}
