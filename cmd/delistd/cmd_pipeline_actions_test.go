// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/smtptest"
)

// seedHistory opens the env's history database for the default profile.
func (e *cliEnv) seedHistory(t *testing.T, fn func(s *history.Store)) {
	t.Helper()
	s, err := openHistoryStore(history.DBPathFor(e.cfgPath))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	fn(s)
}

func sentRecord(broker string, status history.Status) *history.Record {
	return &history.Record{ProfileID: "default", BrokerID: broker, BrokerName: broker, Email: broker + "@x.example", Template: "gdpr", Status: status, SentAt: time.Now(), SentMethod: "manual"}
}

const oneProfile = `profiles:
  - id: default
    first_name: Jane
    last_name: Doe
    email: jane@example.com
options:
  template: gdpr
`

func TestPipelineRepliesReviewAndSetType(t *testing.T) {
	e := newCLIEnv(t, oneProfile)
	var held, plain int64
	e.seedHistory(t, func(s *history.Store) {
		if err := s.Add(sentRecord("acme", history.StatusSent)); err != nil {
			t.Fatal(err)
		}
		a := &history.BrokerResponse{ProfileID: "default", BrokerID: "acme", BrokerName: "Acme Data", ResponseType: "success", EmailSubject: "Done", NeedsReview: true, Unverified: true, HeldReason: history.HeldNoResults, Confidence: 0.4, ReceivedAt: time.Now().Add(time.Hour)}
		b := &history.BrokerResponse{ProfileID: "default", BrokerID: "globex", BrokerName: "Globex", ResponseType: "unknown", EmailSubject: "Hello", ReceivedAt: time.Now()}
		for _, r := range []*history.BrokerResponse{a, b} {
			if err := s.AddBrokerResponse(r); err != nil {
				t.Fatal(err)
			}
		}
		held, plain = a.ID, b.ID
	})

	out, err := e.run(t, "", "pipeline", "replies", "--needs-review")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Acme Data", "[needs review]", "Sender not verified: Your mail server added no check results")
	if strings.Contains(out, "Globex") {
		t.Errorf("--needs-review listed a settled reply:\n%s", out)
	}
	if out, _ = e.run(t, "", "pipeline", "replies", "--search", "nothing-matches"); !strings.Contains(out, "No replies match") {
		t.Errorf("empty search: %s", out)
	}

	if out, err = e.run(t, "", "pipeline", "review", itoa(int(held))); err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "marked reviewed")
	if out, _ = e.run(t, "", "pipeline", "replies", "--needs-review"); !strings.Contains(out, "No replies match") {
		t.Errorf("reviewed reply still held:\n%s", out)
	}

	if out, err = e.run(t, "", "pipeline", "review", itoa(int(plain)), "--type", "rejected"); err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "set to rejected")
	if out, _ = e.run(t, "", "pipeline", "replies", "--type", "rejected"); !strings.Contains(out, "Globex") || !strings.Contains(out, "[reviewed]") {
		t.Errorf("type not stored:\n%s", out)
	}

	for _, bad := range [][]string{
		{"review", "abc"}, {"review", "99999"}, {"review", itoa(int(plain)), "--type", "bogus"},
	} {
		if _, err := e.run(t, "", append([]string{"pipeline"}, bad...)...); err == nil {
			t.Errorf("pipeline %v should fail", bad)
		}
	}
}

func TestPipelineTasksAndSettle(t *testing.T) {
	e := newCLIEnv(t, oneProfile)
	var taskID int64
	e.seedHistory(t, func(s *history.Store) {
		if err := s.Add(sentRecord("acme", history.StatusSent)); err != nil {
			t.Fatal(err)
		}
		task := &history.PendingTask{ProfileID: "default", BrokerID: "acme", BrokerName: "Acme Data", TaskType: history.TaskManualForm, FormURL: "https://acme.example/optout", Status: "pending"}
		if err := s.AddPendingTask(task); err != nil {
			t.Fatal(err)
		}
		taskID = task.ID
	})

	out, err := e.run(t, "", "pipeline", "tasks")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Acme Data", "https://acme.example/optout", "manual_form")

	if _, err = e.run(t, "", "pipeline", "task", itoa(int(taskID)), "later"); err == nil {
		t.Error("an unknown action was accepted")
	}
	if out, err = e.run(t, "", "pipeline", "task", itoa(int(taskID)), "complete"); err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "completed")
	if out, _ = e.run(t, "", "pipeline", "tasks"); !strings.Contains(out, "Nothing needs you") {
		t.Errorf("a finished task is still listed:\n%s", out)
	}
	if out, _ = e.run(t, "", "pipeline", "tasks", "--all"); !strings.Contains(out, "Completed tasks") {
		t.Errorf("--all hides finished tasks:\n%s", out)
	}
	if _, err = e.run(t, "", "pipeline", "task", "99999", "skip"); err == nil {
		t.Error("an unknown task id was accepted")
	}

	if out, err = e.run(t, "", "pipeline", "form", "acme", "skip"); err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "rejected")
	if out, err = e.run(t, "", "pipeline", "form", "acme", "complete"); err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "confirmed")
	if _, err = e.run(t, "", "pipeline", "form", "never-sent", "complete"); err == nil {
		t.Error("a broker with no request was accepted")
	}
}

func TestHistoryDelete(t *testing.T) {
	e := newCLIEnv(t, oneProfile)
	e.seedHistory(t, func(s *history.Store) {
		for _, r := range []*history.Record{sentRecord("acme", history.StatusSent), sentRecord("globex", history.StatusFailed)} {
			if err := s.Add(r); err != nil {
				t.Fatal(err)
			}
		}
	})

	if out, _ := e.run(t, "n\n", "history", "delete-failed"); !strings.Contains(out, "Nothing deleted") {
		t.Errorf("declining still deleted:\n%s", out)
	}
	out, err := e.run(t, "", "history", "delete-failed", "--yes")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Deleted 1 failed")

	if _, err = e.run(t, "", "history", "clear", "--what", "bogus", "--yes"); err == nil {
		t.Error("an unknown --what was accepted")
	}
	if out, err = e.run(t, "yes\n", "history", "clear", "--what", "requests,accounts"); err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Deleted 1 history record", "0 account mark")
}

func TestTestEmail(t *testing.T) {
	rl := smtptest.Start(t)
	e := newCLIEnv(t, relayConfig(rl, ""))
	out, err := e.run(t, "", "test-email")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, out, "Test email sent to jane@example.com")
	if got := rl.Recipients(); len(got) != 1 || got[0] != "jane@example.com" {
		t.Errorf("recipients = %v", got)
	}
	if _, err = e.run(t, "", "test-email", "--to", "other@example.com"); err != nil {
		t.Fatal(err)
	}

	manual := newCLIEnv(t, oneProfile)
	if _, err = manual.run(t, "", "test-email"); err == nil {
		t.Error("test-email without a mail account should fail")
	}
	rl.FailAuth()
	if _, err = e.run(t, "", "test-email"); err == nil {
		t.Error("a rejected login should fail")
	}
}

func TestPipelineTasksListsConfirmationLinks(t *testing.T) {
	e := newCLIEnv(t, oneProfile)
	const link = "https://spokeo.example/opt-out/verify?t=1"
	e.seedHistory(t, func(s *history.Store) {
		rec := sentRecord("spokeo", history.StatusSent)
		if err := s.Add(rec); err != nil {
			t.Fatal(err)
		}
		if err := s.AddBrokerResponse(&history.BrokerResponse{ProfileID: rec.ProfileID, BrokerID: "spokeo", BrokerName: "Spokeo",
			ResponseType: "confirmation_required", ConfirmURL: link, Confidence: 0.85, ReceivedAt: rec.SentAt.Add(time.Second)}); err != nil {
			t.Fatal(err)
		}
	})
	if out, err := e.run(t, "", "pipeline", "tasks"); err != nil || !strings.Contains(out, link) || !strings.Contains(out, "Links to confirm") {
		t.Errorf("err=%v\n%s", err, out)
	}
	if out, err := e.run(t, "", "pipeline", "form", "spokeo", "complete"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, _ := e.run(t, "", "pipeline", "tasks"); strings.Contains(out, link) {
		t.Errorf("a finished link is still listed:\n%s", out)
	}
}
