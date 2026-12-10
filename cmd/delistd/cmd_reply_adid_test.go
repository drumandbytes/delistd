package main

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

func TestReplyAdID(t *testing.T) {
	const id = "6d9f1f2e-7c34-4b4e-9a53-0c1f2d3e4a5b"
	rl := smtptest.Start(t)
	cfg := strings.Replace(relayConfig(rl, ""), "    country: Latvia\n", "    country: Latvia\n    advertising_ids:\n      - label: phone\n        id: "+id+"\n", 1)
	e := newCLIEnv(t, cfg)
	var asks, plain int64
	e.seedHistory(t, func(s *history.Store) {
		a := &history.BrokerResponse{ProfileID: "default", BrokerID: "acme", BrokerName: "Acme Data", ResponseType: "no_data_held", EmailFrom: "DPO <dpo@acme.example>",
			EmailSubject: "Re: Erasure request", AsksAdID: true, ReceivedAt: time.Now()}
		b := &history.BrokerResponse{ProfileID: "default", BrokerID: "acme", BrokerName: "Acme Data", ResponseType: "success", EmailSubject: "Done", ReceivedAt: time.Now().Add(time.Second)}
		for _, r := range []*history.BrokerResponse{a, b} {
			if err := s.AddBrokerResponse(r); err != nil {
				t.Fatal(err)
			}
		}
		asks, plain = a.ID, b.ID
	})
	idArg := func(n int64) string { return strconv.FormatInt(n, 10) }

	if out, err := e.run(t, "", "pipeline", "replies"); err != nil || !strings.Contains(out, "asks for an advertising ID") {
		t.Fatalf("replies list lacks the flag: %v\n%s", err, out)
	}
	if _, err := e.run(t, "", "pipeline", "reply-adid", idArg(plain)); err == nil {
		t.Error("a reply that did not ask was answered")
	}

	// preview: shows the mail, sends nothing
	out, err := e.run(t, "", "pipeline", "reply-adid", idArg(asks))
	if err != nil || !strings.Contains(out, "To:      dpo@acme.example") || !strings.Contains(out, id) || len(rl.Recipients()) != 0 {
		t.Fatalf("preview: %v recipients=%v\n%s", err, rl.Recipients(), out)
	}
	// --send but "n": nothing goes out
	if _, err := e.run(t, "n\n", "pipeline", "reply-adid", idArg(asks), "--send"); err != nil || len(rl.Recipients()) != 0 {
		t.Fatalf("declined send: %v recipients=%v", err, rl.Recipients())
	}
	// --send and "y": one mail, to the broker's own address
	if _, err := e.run(t, "y\n", "pipeline", "reply-adid", idArg(asks), "--send"); err != nil {
		t.Fatal(err)
	}
	if got := rl.Recipients(); len(got) != 1 || got[0] != "dpo@acme.example" {
		t.Fatalf("recipients = %v", got)
	}
	// once only
	if _, err := e.run(t, "y\n", "pipeline", "reply-adid", idArg(asks), "--send"); err == nil || len(rl.Recipients()) != 1 {
		t.Errorf("second send: %v recipients=%v", err, rl.Recipients())
	}
	// --reset frees the slot
	if _, err := e.run(t, "", "pipeline", "reply-adid", idArg(asks), "--reset"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.run(t, "y\n", "pipeline", "reply-adid", idArg(asks), "--send"); err != nil || len(rl.Recipients()) != 2 {
		t.Errorf("send after reset: %v recipients=%v", err, rl.Recipients())
	}
}
