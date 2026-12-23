// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/smtptest"
)

func lostReplyRelay(t *testing.T) *smtptest.Relay {
	t.Helper()
	relay := smtptest.Start(t)
	relay.AfterData("")
	return relay
}

func TestSendOneShowsUnconfirmed(t *testing.T) {
	s := sendServer(t, lostReplyRelay(t))
	rec := post(t, s, "/api/send/spokeo", nil)
	if !strings.Contains(rec.Body.String(), "May have been sent") {
		t.Errorf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestSendAllCountsUnconfirmed(t *testing.T) {
	s := sendServer(t, lostReplyRelay(t))
	rec := post(t, s, "/api/send-all", url.Values{"search": {"spokeo"}})
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	job := s.jobManager.Get(body["job_id"].(string))
	waitForJob(t, job)
	if job.Unconfirmed != 1 || job.Failed != 1 || job.Sent != 0 {
		t.Errorf("sent=%d failed=%d unconfirmed=%d", job.Sent, job.Failed, job.Unconfirmed)
	}
}

// An unconfirmed send that cannot be stored must not claim it was sent.
func TestUnconfirmedAndUnrecorded(t *testing.T) {
	s := sendServer(t, lostReplyRelay(t))
	failInserts(t, s, "removal_requests")
	rec := post(t, s, "/api/send/spokeo", nil)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), maybeSentNotRecordedMsg) {
		t.Errorf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestAccountEmailUnconfirmedAndUnrecorded(t *testing.T) {
	s := parityServer(t)
	cfg := *s.getConfig()
	cfg.Email = lostReplyRelay(t).Email("jane@example.com")
	cfg.Social.Email = true
	s.config.Store(&cfg)
	failInserts(t, s, "account_requests")
	// not kick: accountmail remembers unrecorded sends for the whole test binary
	_ = s.historyStore.SetAccountMark("default", "9gag", "have")

	rec := accountMailReq(s, s.handleAccountEmailSend, http.MethodPost, "9gag", url.Values{"action": {"send"}, "subject": {"Delete me"}, "body": {"Please delete"}})
	if !strings.Contains(rec.Body.String(), maybeSentNotRecordedMsg) {
		t.Errorf("body = %s", rec.Body.String())
	}
}
