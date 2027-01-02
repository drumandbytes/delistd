// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

func TestRefuseID(t *testing.T) {
	rl := smtptest.Start(t)
	e := newCLIEnv(t, relayConfig(rl, ""))
	var asks, plain string
	e.seedHistory(t, func(s *history.Store) {
		if err := s.Add(&history.Record{ProfileID: "default", BrokerID: "acme", Template: "gdpr", Status: history.StatusSent, SentAt: time.Now().Add(-72 * time.Hour)}); err != nil {
			t.Fatal(err)
		}
		for _, id := range []bool{true, false} {
			r := &history.BrokerResponse{ProfileID: "default", BrokerID: "acme", BrokerName: "Acme Data", ResponseType: "confirmation_required",
				EmailFrom: "DPO <dpo@acme.example>", EmailSubject: "Re: Erasure request", AsksIDDoc: id, ReceivedAt: time.Now()}
			if err := s.AddBrokerResponse(r); err != nil {
				t.Fatal(err)
			}
			if n := strconv.FormatInt(r.ID, 10); id {
				asks = n
			} else {
				plain = n
			}
		}
	})

	if out, err := e.run(t, "", "pipeline", "replies"); err != nil || strings.Count(out, "asks for an ID document") != 1 {
		t.Fatalf("replies list: %v\n%s", err, out)
	}
	if _, err := e.run(t, "", "pipeline", "refuse-id", plain); err == nil {
		t.Error("answered a reply that did not ask")
	}
	out, err := e.run(t, "", "pipeline", "refuse-id", asks)
	if err != nil || !strings.Contains(out, "To:      dpo@acme.example") || !strings.Contains(out, "Article 12(6)") || len(rl.Recipients()) != 0 {
		t.Fatalf("preview: %v recipients=%v\n%s", err, rl.Recipients(), out)
	}
	if _, err := e.run(t, "n\n", "pipeline", "refuse-id", asks, "--send"); err != nil || len(rl.Recipients()) != 0 {
		t.Fatalf("declined send: %v recipients=%v", err, rl.Recipients())
	}
	if _, err := e.run(t, "y\n", "pipeline", "refuse-id", asks, "--send"); err != nil || len(rl.Recipients()) != 1 {
		t.Fatalf("send: %v recipients=%v", err, rl.Recipients())
	}
	if _, err := e.run(t, "y\n", "pipeline", "refuse-id", asks, "--send"); err == nil || len(rl.Recipients()) != 1 {
		t.Errorf("second send: %v recipients=%v", err, rl.Recipients())
	}
	if _, err := e.run(t, "", "pipeline", "refuse-id", asks, "--reset"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.run(t, "", "pipeline", "refuse-id", asks, "--reset"); err == nil {
		t.Error("reset with nothing sent")
	}
}
