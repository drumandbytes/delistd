// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package complaint

import (
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/dpa"
	"github.com/drumandbytes/delistd/internal/evidence"
)

func covReport(authority *dpa.Authority) *evidence.EvidenceReport {
	sent := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC)
	due := sent.AddDate(0, 0, 30)
	return &evidence.EvidenceReport{
		Subject:   evidence.DataSubject{FullName: "Jane Roe", Email: "jane@example.com", Address: "1 Road", DateOfBirth: "1990-01-02"},
		Authority: authority,
		Brokers: []evidence.BrokerEvidence{
			{
				BrokerID: "late", BrokerName: "Late Co", BrokerEmail: "dpo@late.example", BrokerWebsite: "https://late.example",
				PastDeadline: true, DeadlineDate: &due,
				Requests: []evidence.RequestEvidence{
					{SentAt: sent, Recipient: "dpo@late.example", Template: "gdpr", Status: "sent", MessageID: "<l1@x>"},
					{SentAt: sent.AddDate(0, 0, 1), Recipient: "x@late.example", Template: "gdpr", Status: "failed"},
				},
				Responses: []evidence.ResponseEvidence{{ReceivedAt: sent.AddDate(0, 0, 3), Subject: "Re: erasure", From: "dpo@late.example"}},
			},
			{
				BrokerID: "ontime", BrokerName: "Ontime Co", DeadlineDate: &due,
				Requests: []evidence.RequestEvidence{{SentAt: sent, Recipient: "a@ontime.example", Template: "gdpr", Status: "sent"}},
			},
			{BrokerID: "unsent", BrokerName: "Unsent Co", PastDeadline: true},
		},
	}
}

func TestNewDataLawAuthorityAndRequests(t *testing.T) {
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	r := covReport(dpa.ForCountry("GB"))
	d := NewData(r, r.Brokers[0], now)
	if d.Law != "UK GDPR" || d.Authority != dpa.ForCountry("GB").Authority || d.Today != "2026-03-01" || d.Deadline != "2026-02-04" {
		t.Errorf("GB data = %+v", d)
	}
	if len(d.Requests) != 1 || d.Requests[0].MessageID != "<l1@x>" {
		t.Errorf("failed send must not be listed: %+v", d.Requests)
	}
	if len(d.Replies) != 1 || d.Replies[0].Subject != "Re: erasure" || d.Replies[0].Date != "2026-01-08" {
		t.Errorf("replies = %+v", d.Replies)
	}
	if d.FullName != "Jane Roe" || d.ControllerEmail != "dpo@late.example" || d.ControllerWebsite != "https://late.example" {
		t.Errorf("identity fields = %+v", d)
	}

	// no authority resolved: GDPR wording, empty authority name
	r.Authority = nil
	if d := NewData(r, r.Brokers[0], now); d.Law != "GDPR" || d.Authority != "" {
		t.Errorf("no authority: law %q authority %q", d.Law, d.Authority)
	}

	// a hand-sent request counts even without status "sent"
	b := r.Brokers[0]
	b.Requests = []evidence.RequestEvidence{{SentAt: now, Recipient: "p@late.example", Status: "", Manual: true}}
	if d := NewData(r, b, now); len(d.Requests) != 1 {
		t.Errorf("manual request dropped: %+v", d.Requests)
	}

	// no deadline recorded
	b.DeadlineDate = nil
	if d := NewData(r, b, now); d.Deadline != "" {
		t.Errorf("deadline = %q", d.Deadline)
	}
}

func TestGenerateSelectionAndLanguage(t *testing.T) {
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	de := dpa.ForCountry("DE")

	// default: only brokers past their deadline with a sent request, in the authority's language
	r := covReport(de)
	r.Brokers = r.Brokers[:2]
	files, lang, err := Generate(r, nil, "", now, false)
	if err != nil || len(files) != 1 || lang != "de" {
		t.Fatalf("default: %d files, lang %q, err %v", len(files), lang, err)
	}
	if files[0].Name != "delistd-complaint-late-2026-03-01.txt" || files[0].Authority != de.Authority || !strings.Contains(files[0].Text, "Late Co") {
		t.Errorf("file = %+v", files[0])
	}

	// explicit ids pick brokers regardless of the deadline, explicit language wins
	files, lang, err = Generate(r, []string{"ontime"}, "fr", now, false)
	if err != nil || len(files) != 1 || lang != "fr" || !strings.Contains(files[0].Name, "ontime") {
		t.Fatalf("ids: %v %q %v", files, lang, err)
	}

	// nothing selected is not an error
	files, lang, err = Generate(r, []string{"nope"}, "", now, false)
	if err != nil || len(files) != 0 || lang != "" {
		t.Errorf("unknown id: %v %q %v", files, lang, err)
	}

	// a broker with no sent request cannot be complained about
	r = covReport(de)
	if _, _, err := Generate(r, []string{"unsent"}, "", now, false); err == nil || !strings.Contains(err.Error(), "unsent") {
		t.Errorf("unsent broker err = %v", err)
	}

	// non-GDPR authority and no local-law request
	r = covReport(dpa.ForCountry("US-CA"))
	if _, _, err := Generate(r, nil, "", now, false); err != ErrUnsupported {
		t.Errorf("err = %v, want ErrUnsupported", err)
	}
}

func TestLocalLawIgnoresFailedAndTakesLatestSent(t *testing.T) {
	b := evidence.BrokerEvidence{Requests: []evidence.RequestEvidence{
		{Template: "gdpr", Status: "sent"},
		{Template: "popia.en", Status: "sent"},
		{Template: "lgpd", Status: "failed"},
	}}
	if law, ok := localLaw(b); !ok || law != "popia" {
		t.Errorf("localLaw = %q %v, want popia", law, ok)
	}
	if _, ok := localLaw(evidence.BrokerEvidence{Requests: []evidence.RequestEvidence{{Template: "lgpd", Status: "failed"}}}); ok {
		t.Error("a failed send picked a local law")
	}
	if _, ok := localLaw(evidence.BrokerEvidence{}); ok {
		t.Error("no requests picked a local law")
	}
}
