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

func home(t *testing.T, s *Server) string {
	t.Helper()
	rec := do(t, s, http.MethodGet, "/", false)
	if rec.Code != http.StatusOK {
		t.Fatalf("home: %d", rec.Code)
	}
	_, main, ok := strings.Cut(rec.Body.String(), `<div id="home"`)
	if !ok {
		t.Fatal("no home section")
	}
	return main
}

func wantIn(t *testing.T, page string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(page, w) {
			t.Errorf("missing %q", w)
		}
	}
}

func wantNotIn(t *testing.T, page string, not ...string) {
	t.Helper()
	for _, w := range not {
		if strings.Contains(page, w) {
			t.Errorf("unexpected %q", w)
		}
	}
}

// The card shows exactly one state, the most urgent one.
func TestHomeStates(t *testing.T) {
	s := smokeServer(t)
	page := home(t, s)
	wantIn(t, page, "Nothing has been sent yet", `href="/send"`)
	wantNotIn(t, page, "Nothing needs you", "Where things stand", "every 5s")

	sendRecord(t, s, "default", "spokeo", time.Now())
	page = home(t, s)
	wantIn(t, page, "Nothing needs you", "One company has not answered yet", "Where things stand")
	wantNotIn(t, page, "Nothing has been sent yet", "every 5s")

	reply := &history.BrokerResponse{ProfileID: "default", BrokerID: "spokeo", BrokerName: "Spokeo", ResponseType: "rejected", EmailSubject: "No", NeedsReview: true, ReceivedAt: time.Now()}
	if err := s.historyStore.AddBrokerResponse(reply); err != nil {
		t.Fatal(err)
	}
	page = home(t, s)
	wantIn(t, page, "One thing needs you", "Refused your request", fmt.Sprintf(`href="/pipeline/responses/%d"`, reply.ID))
	wantNotIn(t, page, "Nothing needs you")

	job, ok := s.jobManager.CreateIfNoActive(7, "default")
	if !ok {
		t.Fatal("no job")
	}
	job.Update(2, 1, "Spokeo", "spokeo")
	page = home(t, s)
	wantIn(t, page, "3 of 7 emails handled", "every 5s", `<progress value="3" max="7"`)
	wantNotIn(t, page, "One thing needs you")
}

func TestHomeManualModePointsAtTheLetters(t *testing.T) {
	s := smokeServer(t)
	cfg := *s.getConfig()
	cfg.Options.SendMode = "manual"
	s.config.Store(&cfg)
	page := home(t, s)
	wantIn(t, page, "Send your requests from your own mail app", `href="/brokers#by-hand"`)
	wantNotIn(t, page, `href="/send"`)
}

// Home, the Brokers page and the review page must state the same numbers.
func TestHomeCountsAgree(t *testing.T) {
	s := smokeServer(t)
	sendRecord(t, s, "default", "spokeo", time.Now())
	c := s.countHome(s.getConfig(), "default")
	if c.Reachable == 0 || c.Ready == 0 || c.Ready >= c.Reachable {
		t.Fatalf("counts = %+v", c)
	}
	if v := s.reviewSend(loopbackRequest(http.MethodGet, "/send?answered=1", nil)); v.Total != c.Ready {
		t.Errorf("review page sends %d, home says %d", v.Total, c.Ready)
	}
	if body := do(t, s, http.MethodGet, "/brokers", false).Body.String(); !strings.Contains(body, fmt.Sprintf("%d can be emailed", c.Reachable)) {
		t.Errorf("brokers page does not say %d", c.Reachable)
	}
	wantDay := time.Now().Add(history.AwaitingWait).Format("2006-01-02")
	if c.NextN != 1 || c.NextOn.Format("2006-01-02") != wantDay {
		t.Errorf("next: %d on %s, want 1 on %s", c.NextN, c.NextOn, wantDay)
	}
}

// Both stages that only wait for a reply share a name, so one filter lists both.
func TestWaitingFilterListsBothStages(t *testing.T) {
	s := smokeServer(t)
	sendRecord(t, s, "default", "spokeo", time.Now())
	sendRecord(t, s, "default", "beenverified", time.Now())
	if err := s.historyStore.UpdatePipelineStatus("default", "beenverified", history.PipelineAwaitingResponse); err != nil {
		t.Fatal(err)
	}
	stats, actions, err := s.loadPipelineStats("default")
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"email_sent", "awaiting_response"} {
		v, err := s.pipelineResults("default", pipelineFilter{View: "requests", Status: status, Page: 1}, stats, actions)
		if err != nil || v.Total != 2 || stats.Waiting() != 2 {
			t.Errorf("%s: %d rows, %d counted, %v", status, v.Total, stats.Waiting(), err)
		}
	}
}

func TestHomeFailedSends(t *testing.T) {
	s := smokeServer(t)
	add := func(st history.Status, id string, ago time.Duration) {
		t.Helper()
		if err := s.historyStore.Add(&history.Record{ProfileID: "default", BrokerID: id, BrokerName: id, Email: "x@example.com", Status: st, SentAt: time.Now().Add(-ago)}); err != nil {
			t.Fatal(err)
		}
	}
	add(history.StatusFailed, "spokeo", 2*time.Hour)
	wantIn(t, home(t, s), "Nothing has been sent yet", "One email failed to send.", `href="/history?status=failed"`)

	add(history.StatusSent, "beenverified", time.Hour)
	wantIn(t, home(t, s), "One company has not answered yet", "Failed to send", `href="/brokers?status=failed"`)
	for path, want := range map[string]bool{"awaiting_response": false, "failed": true} {
		if got := strings.Contains(do(t, s, http.MethodGet, "/pipeline?status="+path, false).Body.String(), `search=spokeo"`); got != want {
			t.Errorf("pipeline %s lists the failed send: %v", path, got)
		}
	}

	add(history.StatusSent, "spokeo", time.Minute)
	page := home(t, s)
	wantIn(t, page, "2 companies have not answered yet")
	wantNotIn(t, page, "Failed to send")
}

func TestHomePromisesNoAutomaticSendInDryRun(t *testing.T) {
	s := smokeServer(t)
	sendRecord(t, s, "default", "spokeo", time.Now())
	cfg := *s.getConfig()
	cfg.Schedule.Enabled = true
	s.config.Store(&cfg)
	wantIn(t, home(t, s), "The next automatic run sends to them.")
	dry := cfg
	dry.Options.DryRun = true
	s.config.Store(&dry)
	wantNotIn(t, home(t, s), "The next automatic run sends to them.")
}

func TestHomeSaysWhenHistoryIsUnreadable(t *testing.T) {
	s := smokeServer(t)
	_ = s.historyStore.Close()
	page := home(t, s)
	wantIn(t, page, "Delistd could not read your history")
	wantNotIn(t, page, "Nothing needs you", "Where things stand")
}
