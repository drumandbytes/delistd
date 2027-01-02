// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
)

func TestNavMarksTheSection(t *testing.T) {
	for path, want := range map[string]string{
		"/": "Home", "/todo": "To do", "/todo/replies": "To do", "/tasks/3/helper": "To do", "/pipeline/responses/7": "To do",
		"/brokers": "Brokers", "/brokers/history": "Brokers", "/brokers/spokeo/email": "Brokers", "/send": "Brokers",
		"/accounts/facebook/email": "Accounts", "/settings/profiles/new": "Settings", "/setup": "", "/brokersx": "",
	} {
		var got []string
		for _, n := range navFor(path, true) {
			if n.Active {
				got = append(got, n.Label)
			}
		}
		if strings.Join(got, ",") != want {
			t.Errorf("%s marks %v, want %q", path, got, want)
		}
	}
	for _, n := range mainNav {
		if n.Active {
			t.Error("marking a link changed the shared menu")
		}
	}
	for _, tabs := range subNavs {
		for _, n := range tabs {
			if n.Active {
				t.Error("marking a tab changed the shared tabs")
			}
		}
	}
}

// Bookmarks and links in old emails keep working.
func TestAddressesFromBefore40Redirect(t *testing.T) {
	s := smokeServer(t)
	for from, to := range map[string]string{
		"/tasks": "/todo", "/tasks?limit=100": "/todo?limit=100", "/forms": "/todo", "/automation": "/todo",
		"/history": "/brokers/history", "/history?page=2&status=failed": "/brokers/history?page=2&status=failed",
		"/pipeline": "/todo", "/pipeline?view=actions&needs_review=true": "/todo?needs_review=true",
		"/pipeline?status=confirmed": "/brokers/requests?status=confirmed", "/pipeline?view=requests": "/brokers/requests",
		"/pipeline?view=responses&type=rejected&q=a": "/todo/replies?q=a&type=rejected",
	} {
		rec := do(t, s, http.MethodGet, from, false)
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != to {
			t.Errorf("%s: %d %q, want %q", from, rec.Code, rec.Header().Get("Location"), to)
		}
	}
}

// A batch to approve is counted in the menu, named on Home and shown on To do.
func TestApprovalIsATodo(t *testing.T) {
	s := smokeServer(t)
	if body := do(t, s, http.MethodGet, "/todo", false).Body.String(); !strings.Contains(body, "All caught up!") || !strings.Contains(body, `id="todo-count" class="nav-count hidden"`) {
		t.Fatal("an empty list should say so and show no count")
	}
	if err := s.historyStore.CreateBatchApproval(history.BatchApproval{PlanID: "p1", ProfileID: "default", Digest: "d", Preview: `{"profile_id":"default"}`, ExpiresAt: time.Now().Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	body := do(t, s, http.MethodGet, "/todo", false).Body.String()
	if !strings.Contains(body, "Batch p1") || strings.Contains(body, "All caught up!") || !strings.Contains(body, `id="todo-count" class="nav-count">1<`) {
		t.Error("the batch is missing from To do or its count")
	}
	if body := do(t, s, http.MethodGet, "/", false).Body.String(); !strings.Contains(body, "Prepared a batch for you to approve") {
		t.Error("Home does not name the batch")
	}
}

// Every row leads with the thing to do; Done is never the loud button.
func TestTodoPrimaryActionIsNotDone(t *testing.T) {
	rows := []actionItem{
		formItem(history.FormWithStatus{BrokerID: "a", FormURL: "https://a.example", ResponseID: 4}),
		confirmItem(history.BrokerResponse{ID: 5, ConfirmURL: "https://b.example"}),
		taskItem(history.PendingTask{ID: 1, TaskType: history.TaskCaptcha}),
		taskItem(history.PendingTask{ID: 2, TaskType: history.TaskManualForm, FormURL: "https://c.example"}),
		taskItem(history.PendingTask{ID: 3, TaskType: history.TaskReview}),
		reviewItem(history.BrokerResponse{ID: 6}),
	}
	for _, it := range rows {
		if it.Href == "" {
			t.Errorf("%s: the title leads nowhere", it.Type)
		}
		for i, a := range it.Actions {
			if primary := strings.Contains(a.Class, "btn-primary"); primary != (i == 0) || primary && a.Label == "Done" {
				t.Errorf("%s: action %d %q has class %q", it.Type, i, a.Label, a.Class)
			}
		}
	}
}
