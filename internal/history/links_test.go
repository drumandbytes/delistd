// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"strings"
	"testing"
	"time"
)

func TestStoredLinks(t *testing.T) {
	s := newTestStore(t)
	add := func(broker, typ, url string) {
		t.Helper()
		if err := s.AddBrokerResponse(&BrokerResponse{ProfileID: "p", BrokerID: broker, BrokerName: broker, ResponseType: typ, ConfirmURL: url, ReceivedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	add("acme", "confirmation_required", "https://acme.example/c?1")
	add("acme", "confirmation_required", "https://acme.example/c?2")
	add("beta", "confirmation_required", "https://beta.example/c")
	add("dup", "confirmation_required", "https://beta.example/c")
	add("gone", "success", "https://gone.example/c")
	urlOf := func(r BrokerResponse) string { return r.ConfirmURL }
	get := func(direct, broker string, pending bool) ([]StoredLink, error) {
		return s.StoredLinks("p", "confirmation_required", direct, broker, pending, PipelineConfirmed, urlOf, "no confirmation link stored for")
	}

	if l, err := get("https://x.example/y", "acme", false); err != nil || len(l) != 1 || l[0].URL != "https://x.example/y" || l[0].BrokerID != "acme" {
		t.Errorf("a direct link is returned as given: %v %v", l, err)
	}
	if _, err := get("", "", false); err == nil || !strings.Contains(err.Error(), "--url, --broker, or --pending") {
		t.Errorf("no selector: %v", err)
	}
	if l, err := get("", "acme", false); err != nil || len(l) != 1 || l[0].URL != "https://acme.example/c?2" {
		t.Errorf("one broker gets its newest link only: %v %v", l, err)
	}
	if _, err := get("", "gone", false); err == nil || !strings.Contains(err.Error(), "no confirmation link stored for: gone") {
		t.Errorf("a broker with no link of that type: %v", err)
	}
	l, err := get("", "", true)
	if err != nil || len(l) != 4 {
		t.Fatalf("pending lists every broker's links (acme x2, beta, dup): %v %v", l, err)
	}
	add("acme", "confirmation_required", "https://acme.example/c?2")
	if l, _ = get("", "", true); len(l) != 4 {
		t.Errorf("the same link from the same broker twice is returned once: %v", l)
	}

	// beta's request is confirmed, so --pending skips it
	if err := s.Add(&Record{ProfileID: "p", BrokerID: "beta", BrokerName: "beta", Email: "b@beta.example", Template: "gdpr", Status: StatusSent, SentAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdatePipelineStatus("p", "beta", PipelineConfirmed); err != nil {
		t.Fatal(err)
	}
	l, err = get("", "", true)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range l {
		if x.BrokerID == "beta" {
			t.Errorf("a confirmed broker was not skipped: %v", l)
		}
	}
}

func TestManualReplyTypes(t *testing.T) {
	if got := ManualReplyTypes(); len(got) != 5 {
		t.Errorf("ManualReplyTypes = %v", got)
	}
}
