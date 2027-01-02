// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

func TestReviewPageOffersIDRefusal(t *testing.T) {
	s := smokeServer(t)
	pid := s.getConfig().Profiles[0].ID
	add := func(brokerID string, asks bool) string {
		t.Helper()
		r := &history.BrokerResponse{ProfileID: pid, BrokerID: brokerID, BrokerName: brokerID, ResponseType: "confirmation_required",
			EmailFrom: "dpo@acme.example", EmailSubject: `Re: <img src=x onerror=alert(1)>`, AsksIDDoc: asks, Unverified: true, ReceivedAt: time.Now()}
		if err := s.historyStore.AddBrokerResponse(r); err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf("/pipeline/responses/%d", r.ID)
	}
	page := func(path string) string { return do(t, s, http.MethodGet, path, false).Body.String() }
	const title = "Decline to send an ID document"
	asks, plain, gone := add("acme-eu", true), add("acme-eu", false), add("removed", true)

	if body := page(asks); !strings.Contains(body, title) || !strings.Contains(body, "no request to this broker") {
		t.Error("the page does not say why no letter can be written")
	}
	if err := s.historyStore.Add(&history.Record{ProfileID: pid, BrokerID: "acme-eu", Template: "gdpr", Status: history.StatusSent, SentAt: time.Now().Add(-48 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	body := page(asks)
	for _, want := range []string{"Article 12(6)", "could not be verified", "mail app"} {
		if !strings.Contains(body, want) {
			t.Errorf("review page lacks %q", want)
		}
	}
	if strings.Contains(body, "<img src=x") {
		t.Error("the broker's subject is not escaped")
	}
	if strings.Contains(page(plain), title) {
		t.Error("offered for a reply that did not ask")
	}
	if !strings.Contains(page("/api/pipeline/responses"), "Asks for ID document") {
		t.Error("the reply list lacks the chip")
	}

	// no sending account: refused, and the slot stays free
	for path, want := range map[string]string{asks: "mail app", plain: "", gone: "no longer in the broker list"} {
		if rec := post(t, s, path+"/refuse-id", url.Values{}); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("post %s: %d", path, rec.Code)
		}
	}
	for _, path := range []string{"/pipeline/responses/99999/refuse-id", "/pipeline/responses/x/refuse-id"} {
		if rec := post(t, s, path, url.Values{}); rec.Code != http.StatusNotFound {
			t.Errorf("post %s: %d", path, rec.Code)
		}
	}

	rl := smtptest.Start(t)
	s.getConfig().Email = rl.Email("jane@example.com")
	if rec := post(t, s, asks+"/refuse-id", url.Values{}); rec.Code != http.StatusSeeOther || len(rl.Recipients()) != 1 || rl.Recipients()[0] != "dpo@acme.example" {
		t.Fatalf("send: %d %v", rec.Code, rl.Recipients())
	}
	if rec := post(t, s, asks+"/refuse-id", url.Values{}); rec.Code != http.StatusOK || len(rl.Recipients()) != 1 {
		t.Errorf("second send: %d %v", rec.Code, rl.Recipients())
	}
	if !strings.Contains(page(asks), "Already sent to dpo@acme.example") {
		t.Error("the page does not say it was sent")
	}
}
