// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
)

func TestResponseConfirmRefusals(t *testing.T) {
	s := smokeServer(t)
	for _, target := range []string{"/api/pipeline/responses/abc/confirm", "/api/pipeline/responses/999/confirm"} {
		if rec := do(t, s, http.MethodPost, target, false); rec.Code != http.StatusNotFound {
			t.Errorf("POST %s: %d, want 404", target, rec.Code)
		}
	}

	bare := &history.BrokerResponse{ProfileID: "default", BrokerID: "spokeo", BrokerName: "Spokeo", ResponseType: "confirmation_required"}
	if err := s.historyStore.AddBrokerResponse(bare); err != nil {
		t.Fatal(err)
	}
	rec := do(t, s, http.MethodPost, fmt.Sprintf("/api/pipeline/responses/%d/confirm", bare.ID), false)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "carries no confirmation link") {
		t.Errorf("a reply without a link: %d %s", rec.Code, rec.Body.String())
	}

	// a link that is not on the broker's own domain is never opened
	foreign := &history.BrokerResponse{ProfileID: "default", BrokerID: "spokeo", BrokerName: "Spokeo", ResponseType: "confirmation_required",
		ConfirmURL: "https://evil.example/confirm?t=1"}
	if err := s.historyStore.AddBrokerResponse(foreign); err != nil {
		t.Fatal(err)
	}
	rec = do(t, s, http.MethodPost, fmt.Sprintf("/api/pipeline/responses/%d/confirm", foreign.ID), false)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "not a known broker domain") || !strings.Contains(rec.Body.String(), "alert-error") {
		t.Errorf("a foreign link: %d %s", rec.Code, rec.Body.String())
	}

	// plain http is refused too
	plain := &history.BrokerResponse{ProfileID: "default", BrokerID: "spokeo", BrokerName: "Spokeo", ResponseType: "confirmation_required",
		ConfirmURL: "http://spokeo.com/confirm"}
	if err := s.historyStore.AddBrokerResponse(plain); err != nil {
		t.Fatal(err)
	}
	if rec = do(t, s, http.MethodPost, fmt.Sprintf("/api/pipeline/responses/%d/confirm", plain.ID), false); !strings.Contains(rec.Body.String(), "alert-error") {
		t.Errorf("an http link was not refused: %s", rec.Body.String())
	}
}

func TestConfirmPending(t *testing.T) {
	s := smokeServer(t)
	rec := do(t, s, http.MethodPost, "/api/confirm-pending", false)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "No confirmation links are waiting") {
		t.Errorf("nothing waiting: %d %s", rec.Code, rec.Body.String())
	}

	if err := s.historyStore.Add(&history.Record{ProfileID: "default", BrokerID: "spokeo", BrokerName: "Spokeo", Email: "p@spokeo.com", Template: "gdpr", Status: history.StatusSent, SentAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	resp := &history.BrokerResponse{ProfileID: "default", BrokerID: "spokeo", BrokerName: "Spokeo", ResponseType: "confirmation_required",
		ConfirmURL: "https://evil.example/confirm?t=1", ReceivedAt: time.Now()}
	if err := s.historyStore.AddBrokerResponse(resp); err != nil {
		t.Fatal(err)
	}
	rec = do(t, s, http.MethodPost, "/api/confirm-pending", false)
	body := rec.Body.String()
	if !strings.Contains(body, "0 of 1 confirmation links confirmed") || !strings.Contains(body, "not a known broker domain") {
		t.Errorf("one foreign link: %s", body)
	}
	if st, _ := s.historyStore.GetBrokerStatus("default", "spokeo"); st.TotalSent != 1 {
		t.Errorf("history changed: %+v", st)
	}
}

func TestConfirmEndpointsWithoutDB(t *testing.T) {
	s := nilStoreServer(t)
	for _, target := range []string{"/api/pipeline/responses/1/confirm", "/api/confirm-pending"} {
		if rec := do(t, s, http.MethodPost, target, false); rec.Code != http.StatusInternalServerError {
			t.Errorf("POST %s without a db: %d", target, rec.Code)
		}
	}
}
