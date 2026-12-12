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

func TestReplyAdIDRefusals(t *testing.T) {
	const id = "6d9f1f2e-7c34-4b4e-9a53-0c1f2d3e4a5b"
	withID := strings.Replace(oneProfile, "    email: jane@example.com\n", "    email: jane@example.com\n    advertising_ids:\n      - label: phone\n        id: "+id+"\n", 1)
	e := newCLIEnv(t, withID)
	var asks, ghost, unverified int64
	e.seedHistory(t, func(s *history.Store) {
		rows := []*history.BrokerResponse{
			{ProfileID: "default", BrokerID: "acme", BrokerName: "Acme Data", ResponseType: "no_data_held", EmailFrom: "dpo@acme.example", EmailSubject: "Re: x", AsksAdID: true},
			{ProfileID: "default", BrokerID: "ghost", BrokerName: "Ghost", ResponseType: "no_data_held", EmailSubject: "Re: x", AsksAdID: true},
			{ProfileID: "default", BrokerID: "acme", BrokerName: "Acme Data", ResponseType: "no_data_held", EmailFrom: "dpo@acme.example", EmailSubject: "Re: y", AsksAdID: true, Unverified: true},
		}
		for _, r := range rows {
			if err := s.AddBrokerResponse(r); err != nil {
				t.Fatal(err)
			}
		}
		asks, ghost, unverified = rows[0].ID, rows[1].ID, rows[2].ID
	})
	run := func(args ...string) (string, error) {
		return e.run(t, "y\n", append([]string{"pipeline", "reply-adid"}, args...)...)
	}

	if _, err := run("abc"); err == nil {
		t.Error("a non-numeric id was accepted")
	}
	if _, err := run("9999"); err == nil || !strings.Contains(err.Error(), "no reply") {
		t.Errorf("unknown reply: %v", err)
	}
	if _, err := run(strconv.FormatInt(ghost, 10)); err == nil || !strings.Contains(err.Error(), "broker list") {
		t.Errorf("broker not in the list: %v", err)
	}
	if _, err := run(strconv.FormatInt(asks, 10), "--reset"); err == nil || !strings.Contains(err.Error(), "nothing was recorded") {
		t.Errorf("reset with nothing sent: %v", err)
	}
	// manual mode (no sending account): shows the mail, refuses to send
	out, err := run(strconv.FormatInt(asks, 10), "--send")
	if err == nil || !strings.Contains(err.Error(), "no sending account") || !strings.Contains(out, id) {
		t.Errorf("manual mode: %v\n%s", err, out)
	}
	// an unverified sender is called out in the preview
	if out, err := run(strconv.FormatInt(unverified, 10)); err != nil || !strings.Contains(out, "could not be verified") {
		t.Errorf("unverified preview: %v\n%s", err, out)
	}
	// a profile with no IDs says how to add one
	bare := newCLIEnv(t, oneProfile)
	bare.seedHistory(t, func(s *history.Store) {
		_ = s.AddBrokerResponse(&history.BrokerResponse{ProfileID: "default", BrokerID: "acme", BrokerName: "Acme Data", ResponseType: "no_data_held", EmailFrom: "dpo@acme.example", EmailSubject: "Re: x", AsksAdID: true})
	})
	if _, err := bare.run(t, "", "pipeline", "reply-adid", "1"); err == nil || !strings.Contains(err.Error(), "profile edit") {
		t.Errorf("no IDs on the profile: %v", err)
	}
}

func TestProfileEditAdvertisingIDsReasksOnABadEntry(t *testing.T) {
	const id = "6d9f1f2e-7c34-4b4e-9a53-0c1f2d3e4a5b"
	e := newCLIEnv(t, oneProfile)
	in := strings.Repeat("\n", 15) + "no-label\nphone=" + id + "\n\n"
	out, err := e.run(t, in, "profile", "edit", "default")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(out, "label=id") {
		t.Errorf("a bad entry was not explained:\n%s", out)
	}
	p, _ := loadCfg(t, e).GetProfile("default")
	if len(p.AdvertisingIDs) != 1 || p.AdvertisingIDs[0].Label != "phone" || p.AdvertisingIDs[0].ID != id {
		t.Errorf("saved IDs = %+v", p.AdvertisingIDs)
	}

	// input that ends on a bad entry gives up instead of looping
	if _, err := e.run(t, strings.Repeat("\n", 15)+"still-bad\n", "profile", "edit", "default"); err == nil {
		t.Error("ran out of input on a bad entry without an error")
	}
}
