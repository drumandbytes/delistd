// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"strings"
	"testing"
	"time"
)

// A broker that first asked for a form and later confirmed the removal leaves
// nothing to do (#580).
func TestSuccessClosesEarlierWork(t *testing.T) {
	sent := time.Now().Add(-48 * time.Hour)
	for _, tc := range []struct {
		name   string
		reply  BrokerResponse
		accept bool
		done   bool
	}{
		{"confident", BrokerResponse{Confidence: 0.85}, false, true},
		{"held for review", BrokerResponse{Confidence: 0.5, NeedsReview: true, Unverified: true}, false, false},
		{"held, then accepted by a person", BrokerResponse{Confidence: 0.5, NeedsReview: true, Unverified: true}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newTestStore(t)
			if err := s.Add(&Record{ProfileID: "p", BrokerID: "acme", BrokerName: "Acme", Status: StatusSent, SentAt: sent}); err != nil {
				t.Fatal(err)
			}
			if err := s.OverridePipelineStatus("p", "acme", PipelineFormRequired); err != nil {
				t.Fatal(err)
			}
			task := PendingTask{ProfileID: "p", BrokerID: "acme", BrokerName: "Acme", TaskType: TaskManualForm}
			if err := s.AddPendingTask(&task); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(`UPDATE pending_tasks SET created_at = ? WHERE id = ?`, sent.Add(2*time.Hour), task.ID); err != nil {
				t.Fatal(err)
			}
			form := BrokerResponse{ProfileID: "p", BrokerID: "acme", BrokerName: "Acme", ResponseType: "form_required", FormURL: "https://acme.example/opt-out", Confidence: 0.85, ReceivedAt: sent.Add(time.Hour)}
			tc.reply.ProfileID, tc.reply.BrokerID, tc.reply.ResponseType, tc.reply.ReceivedAt = "p", "acme", "success", sent.Add(3*time.Hour)
			for _, r := range []*BrokerResponse{&form, &tc.reply} {
				if err := s.AddBrokerResponse(r); err != nil {
					t.Fatal(err)
				}
			}
			// as a rescan does, for a reply an older version filed as pending
			if err := s.ResolveFinalReply("p", "acme", true); err != nil {
				t.Fatal(err)
			}
			if tc.accept {
				if err := s.MarkBrokerResponseReviewed(tc.reply.ID, "p"); err != nil {
					t.Fatal(err)
				}
			}
			got, err := s.GetPendingTaskByID(task.ID, "p")
			if err != nil {
				t.Fatal(err)
			}
			if closed := got.Status == "completed" && strings.Contains(got.Notes, "confirms the removal"); closed != tc.done {
				t.Errorf("task = %+v, want closed: %v", got, tc.done)
			}
			a, err := s.GetActionItems("p")
			if err != nil || (a.Total() == 0) != tc.done {
				t.Errorf("open work = %+v, %v; want none: %v", a, err, tc.done)
			}
		})
	}
}

func TestActionItemsOfferConfirmationLinks(t *testing.T) {
	s := newTestStore(t)
	sent := time.Now().Add(-48 * time.Hour)
	if err := s.Add(&Record{ProfileID: "p", BrokerID: "nyne", BrokerName: "Nyne", Status: StatusSent, SentAt: sent}); err != nil {
		t.Fatal(err)
	}
	add := func(typ, confirm string, review bool, at time.Duration) {
		t.Helper()
		if err := s.AddBrokerResponse(&BrokerResponse{ProfileID: "p", BrokerID: "nyne", BrokerName: "Nyne", ResponseType: typ, ConfirmURL: confirm,
			FormURL: "https://nyne.example/privacy-request-form", Confidence: 0.85, NeedsReview: review, ReceivedAt: sent.Add(at)}); err != nil {
			t.Fatal(err)
		}
	}
	links := func() (out []string) {
		t.Helper()
		a, err := s.GetActionItems("p")
		if err != nil {
			t.Fatal(err)
		}
		if len(a.Confirms) > 0 && len(a.Forms) > 0 {
			t.Errorf("the form is offered next to its confirmation link: %+v", a.Forms)
		}
		for _, r := range a.Confirms {
			out = append(out, r.ConfirmURL)
		}
		return out
	}

	add("confirmation_required", "https://nyne.example/verify?t=old", false, -time.Hour)
	if got := links(); len(got) != 0 {
		t.Errorf("a link from before the request: %q", got)
	}
	add("form_required", "", false, time.Hour)
	add("confirmation_required", "https://nyne.example/verify?t=1", false, 2*time.Hour)
	add("confirmation_required", "https://nyne.example/verify?t=2", false, 3*time.Hour)
	if got := links(); len(got) != 1 || got[0] != "https://nyne.example/verify?t=2" {
		t.Errorf("links = %q, want only the newest", got)
	}
	if err := s.OverridePipelineStatus("p", "nyne", PipelineConfirmed); err != nil {
		t.Fatal(err)
	}
	if got := links(); len(got) != 0 {
		t.Errorf("still offered after it was confirmed: %q", got)
	}
}
