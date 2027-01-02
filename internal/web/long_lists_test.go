// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
)

var figureValue = regexp.MustCompile(`<p class="num text-2xl [^"]*">([^<]*)</p>`)

func figures(body string) string {
	var out []string
	for _, m := range figureValue.FindAllStringSubmatch(body, -1) {
		out = append(out, m[1])
	}
	return strings.Join(out, " ")
}

// The totals used to count the newest 1,000 rows, or the open tab, only.
func TestHistoryPagesAndTotals(t *testing.T) {
	s := smokeServer(t)
	if _, err := s.historyStore.DeleteAllHistory("default"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for i := range 130 {
		rec := &history.Record{ProfileID: "default", BrokerID: "spokeo", BrokerName: fmt.Sprintf("Broker %03d", i), Email: "x@y.example",
			Template: "gdpr", Status: history.StatusSent, SentAt: now.Add(-time.Duration(i) * time.Hour)}
		if i%13 == 0 {
			rec.Status = history.StatusFailed // 10 of them
		}
		if err := s.historyStore.Add(rec); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct{ target, has, hasNot, showing string }{
		{"/brokers/history", "Broker 049", "Broker 050", "Showing 1–50 of 130"},
		{"/brokers/history?page=2", "Broker 050", "Broker 049", "Showing 51–100 of 130"},
		{"/brokers/history?page=3", "Broker 129", "Broker 099", "Showing 101–130 of 130"},
		{"/brokers/history?page=99", "Broker 129", "Broker 099", "Showing 101–130 of 130"},
		{"/brokers/history?page=-1", "Broker 000", "Broker 050", "Showing 1–50 of 130"},
		{"/brokers/history?status=sent&page=2", "Broker 060", "Broker 052", "Showing 51–100 of 120"},
		{"/brokers/history?status=failed", "Broker 117", "Broker 001", ""},
		{"/brokers/history?status=bogus", "Broker 000", "Broker 050", "Showing 1–50 of 130"},
	} {
		body := getPage(t, s, c.target).Body.String()
		if !strings.Contains(body, ">"+c.has+"<") || strings.Contains(body, ">"+c.hasNot+"<") {
			t.Errorf("%s: want %s and not %s", c.target, c.has, c.hasNot)
		}
		if c.showing == "" && strings.Contains(body, "Results pages") || !strings.Contains(body, c.showing) {
			t.Errorf("%s: want pager %q", c.target, c.showing)
		}
		if got := figures(body); got != "130 120 10 92%" {
			t.Errorf("%s: figures %q", c.target, got)
		}
	}
	if body := getPage(t, s, "/brokers/history?status=sent&page=2").Body.String(); !strings.Contains(body, `href="/brokers/history?page=3&amp;status=sent"`) {
		t.Error("the next page drops the Sent filter")
	}
}

func TestTasksPageLimitsRowsPerFilter(t *testing.T) {
	s := smokeServer(t)
	for i := range 120 {
		task := &history.PendingTask{ProfileID: "default", BrokerID: fmt.Sprintf("b%d", i), BrokerName: fmt.Sprintf("Broker %d", i), TaskType: history.TaskManualForm, FormURL: "https://x.example/f"}
		if i >= 60 {
			task.TaskType = history.TaskCaptcha
		}
		if err := s.historyStore.AddPendingTask(task); err != nil {
			t.Fatal(err)
		}
	}
	rows := func(body, kind string) int {
		return strings.Count(body, `data-type="`+kind+`" data-status="pending"`)
	}
	body := getPage(t, s, "/todo").Body.String()
	if rows(body, "form") != 50 || rows(body, "captcha") != 50 {
		t.Errorf("%d forms and %d captchas, want 50 of each", rows(body, "form"), rows(body, "captcha"))
	}
	if !strings.Contains(body, `hx-get="/todo?limit=100"`) || !strings.Contains(body, `hx-get="/todo" hx-trigger`) {
		t.Error("no Show more button, or the list reloads with a limit nobody asked for")
	}
	body = getPage(t, s, "/todo?limit=100").Body.String()
	if rows(body, "form") < 60 || rows(body, "captcha") < 60 || strings.Contains(body, "more-items") {
		t.Errorf("limit=100: %d forms, %d captchas, or a button with nothing left", rows(body, "form"), rows(body, "captcha"))
	}
	if !strings.Contains(body, `hx-get="/todo?limit=100" hx-trigger`) {
		t.Error("a row action would shrink the list again")
	}
}

func TestLimitItems(t *testing.T) {
	items := []actionItem{{Title: "a", Type: "form"}, {Title: "b", Type: "form"}, {Title: "c", Type: "form"}, {Title: "d", Type: "review"},
		{Title: "e", Type: "form", Status: "completed"}, {Title: "f", Type: "review", Status: "completed"}}
	shown, cut := limitItems(items, 1)
	var titles string
	for _, it := range shown {
		titles += it.Title
	}
	// finished rows are one filter, whatever their type
	if titles != "ade" || !slices.Equal(cut, []string{"form", "completed"}) {
		t.Errorf("shown %q, cut %v", titles, cut)
	}
}
