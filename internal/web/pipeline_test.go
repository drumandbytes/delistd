// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/drumandbytes/delistd/internal/history"
)

func pipelineTestServer(t *testing.T) *Server {
	t.Helper()
	s := newTestServer(t, testConfig("default", "other"))
	store, err := history.NewStore(filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	s.historyStore = store
	return s
}

func pipelineReply(t *testing.T, s *Server, r history.BrokerResponse) history.BrokerResponse {
	t.Helper()
	if r.ProfileID == "" {
		r.ProfileID = "default"
	}
	if r.ReceivedAt.IsZero() {
		r.ReceivedAt = time.Now()
	}
	if err := s.historyStore.AddBrokerResponse(&r); err != nil {
		t.Fatal(err)
	}
	return r
}

func pipelineGET(s *Server, path string, hx bool) *httptest.ResponseRecorder {
	r := loopbackRequest(http.MethodGet, path, nil)
	if hx {
		r.Header.Set("HX-Request", "true")
	}
	w := httptest.NewRecorder()
	s.setupRouter().ServeHTTP(w, r)
	return w
}

func TestPipelineEighteenReviewsWithoutTaskRecords(t *testing.T) {
	s := pipelineTestServer(t)
	for i := range 18 {
		pipelineReply(t, s, history.BrokerResponse{BrokerID: fmt.Sprint(i), BrokerName: fmt.Sprintf("Review broker %02d", i), ResponseType: "pending", NeedsReview: true})
	}
	stats, _, _ := s.loadPipelineStats("default")
	if stats.PendingTasks != 18 || stats.NeedsReview != 18 {
		t.Fatalf("stats=%+v", stats)
	}
	w := pipelineGET(s, "/todo", false)
	if w.Code != 200 || strings.Count(w.Body.String(), `class="action-item `) != 18 || !strings.Contains(w.Body.String(), `id="todo-count" class="nav-count">18<`) {
		t.Fatal("the To do page and its count in the menu disagree with the store")
	}
}

func TestPipelineActionsDeduplicateFormsAndIncludeReviewTasks(t *testing.T) {
	s := pipelineTestServer(t)
	for _, id := range []string{"standalone", "linked"} {
		pipelineReply(t, s, history.BrokerResponse{BrokerID: id, BrokerName: id, ResponseType: "form_required", FormURL: "https://example.com/form"})
	}
	for _, task := range []history.PendingTask{
		{BrokerID: "linked", BrokerName: "Linked form", TaskType: history.TaskManualForm, Notes: "Find this special note"},
		{BrokerID: "review-task", BrokerName: "Review task", TaskType: history.TaskReview},
	} {
		if err := s.historyStore.AddPendingTask(&task); err != nil {
			t.Fatal(err)
		}
	}
	pipelineReply(t, s, history.BrokerResponse{BrokerID: "review-response", BrokerName: "Review successful reply", ResponseType: "success", NeedsReview: true})
	a, err := s.historyStore.GetActionItems("default")
	if err != nil || a.Total() != 4 || a.FormsToFill() != 2 || a.NeedsReview() != 2 {
		t.Fatalf("actions=%+v err=%v", a, err)
	}
	if got := strings.Count(pipelineGET(s, "/todo", false).Body.String(), `class="action-item `); got != 4 {
		t.Errorf("%d rows, want 4", got)
	}
}

func TestPipelineResponseSearchFiltersBeforePaging(t *testing.T) {
	s := pipelineTestServer(t)
	now := time.Now()
	for i := range 62 {
		r := history.BrokerResponse{BrokerID: fmt.Sprint(i), BrokerName: fmt.Sprintf("Broker %02d", i), ResponseType: "pending", EmailSubject: "Request update", ReceivedAt: now.Add(time.Duration(i) * time.Minute)}
		if i == 0 {
			r.ResponseType = "no_data_held"
			r.EmailBody = "We hold no data. Distinctive 100%_literal body match."
		}
		pipelineReply(t, s, r)
	}
	pipelineReply(t, s, history.BrokerResponse{ProfileID: "other", BrokerID: "private", BrokerName: "Private other profile", ResponseType: "no_data_held", EmailBody: "Distinctive 100%_literal body match."})
	for _, tc := range []struct {
		q    string
		rows int
		want string
	}{
		{"", 50, "62 results"},
		{"?page=2", 12, "Page 2 of 2"},
		{"?q=DISTINCTIVE", 1, "Distinctive"},
		{"?type=no_data_held&q=100%25_literal", 1, "Holds nothing about you"},
		{"?type=rejected&q=Distinctive", 0, "No matching results"},
		{"?type=no_data_held&needs_review=true", 0, "No matching results"},
		{"?page=10000000000000000", 50, "62 results"},
	} {
		w := pipelineGET(s, "/todo/replies"+tc.q, true)
		body := w.Body.String()
		if w.Code != 200 || strings.Count(body, `<article class="pipeline-result"`) != tc.rows || !strings.Contains(body, tc.want) || strings.Contains(body, "Private other profile") {
			t.Errorf("%s: status=%d rows=%d, expected %d and %q", tc.q, w.Code, strings.Count(body, `<article class="pipeline-result"`), tc.rows, tc.want)
		}
	}
	w := pipelineGET(s, "/todo/replies?type=no_data_held", false)
	if !strings.Contains(w.Body.String(), `name="type"`) || !strings.Contains(w.Body.String(), `value="no_data_held" selected`) {
		t.Error("response control doesn't submit or restore its selection")
	}
	api := httptest.NewRecorder()
	s.handleAPIResponses(api, httptest.NewRequest("GET", "/api/pipeline/responses?type=no_data_held&q=Distinctive", nil))
	if api.Code != 200 || !strings.Contains(api.Body.String(), "Broker 00") || strings.Contains(api.Body.String(), "Broker 61") {
		t.Fatal("response API ignores filter/search")
	}
}

func TestRequestsUseLatestRequestAndRestoreURLs(t *testing.T) {
	s := pipelineTestServer(t)
	for _, r := range []history.Record{
		{BrokerID: "confirmed", BrokerName: "Confirmed broker", Status: history.StatusSent, SentAt: time.Now().Add(-time.Hour)},
		{BrokerID: "confirmed", BrokerName: "Confirmed broker", Status: history.StatusSent, SentAt: time.Now()},
		{BrokerID: "waiting", BrokerName: "Waiting broker", Status: history.StatusSent, SentAt: time.Now()},
	} {
		if err := s.historyStore.Add(&r); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.historyStore.UpdatePipelineStatus("default", "confirmed", history.PipelineConfirmed); err != nil {
		t.Fatal(err)
	}
	w := pipelineGET(s, "/brokers/requests?status=confirmed", true)
	body := w.Body.String()
	if w.Code != 200 || strings.Count(body, `<article class="pipeline-result"`) != 1 || !strings.Contains(body, "Confirmed broker") || strings.Contains(body, "Waiting broker") {
		t.Fatal("stage drill-down does not match its count")
	}
	if !strings.Contains(w.Header().Get("HX-Push-Url"), "status=confirmed") || !strings.Contains(body, `value="confirmed" selected`) {
		t.Error("selection not reflected in the URL or the select")
	}
	r := loopbackRequest("GET", "/brokers/requests?status=confirmed", nil)
	r.Header.Set("HX-Request", "true")
	r.Header.Set("HX-History-Restore-Request", "true")
	restored := httptest.NewRecorder()
	s.setupRouter().ServeHTTP(restored, r)
	if !strings.Contains(strings.ToLower(restored.Body.String()), "<!doctype html>") {
		t.Error("history restore requires full document")
	}
}

func TestPipelineReadFailureIsNotAnEmptyState(t *testing.T) {
	s := pipelineTestServer(t)
	_ = s.historyStore.Close()
	for _, hx := range []bool{false, true} {
		for _, page := range []string{"/todo/replies", "/brokers/requests"} {
			w := pipelineGET(s, page, hx)
			if w.Code != 500 || !strings.Contains(w.Body.String(), "Unable to load this list") || strings.Contains(w.Body.String(), "No responses yet") {
				t.Fatal("read failure shown as an empty list")
			}
		}
	}
	if w := pipelineGET(s, "/todo", false); w.Code != 500 {
		t.Errorf("/todo after a read failure: %d", w.Code)
	}
}

func TestResponsePreviewIsPlainText(t *testing.T) {
	got := responsePreview("<script>bad()</script><p>We hold <strong>no data</strong>.</p>", "")
	if strings.Contains(got, "bad()") || strings.Contains(got, "<") || !strings.Contains(got, "no data") {
		t.Fatalf("preview=%q", got)
	}
}

func TestResponsePreviewUnicodeMatch(t *testing.T) {
	// Case folding can change the UTF-8 byte length (Ⱥ -> ⱥ). Snippet offsets
	// must still use rune positions and never slice beyond the original text.
	body := strings.Repeat("Ⱥ", 250) + " ÅSE's records"
	if got := responsePreview(body, "åse"); !strings.Contains(got, "ÅSE's records") {
		t.Fatalf("preview missed Unicode search: %q", got)
	}
}

func TestPipelineActionsListConfirmationLinks(t *testing.T) {
	s := pipelineTestServer(t)
	sent := time.Now().Add(-time.Hour)
	if err := s.historyStore.Add(&history.Record{ProfileID: "default", BrokerID: "nyne", BrokerName: "Nyne", Status: history.StatusSent, SentAt: sent}); err != nil {
		t.Fatal(err)
	}
	pipelineReply(t, s, history.BrokerResponse{BrokerID: "nyne", BrokerName: "Nyne", ResponseType: "confirmation_required",
		ConfirmURL: "https://nyne.example/verify?t=1", EmailSubject: "Confirm your request", ReceivedAt: sent.Add(time.Minute)})
	// the row Home links to, and the button that opens every waiting link
	if body := pipelineGET(s, "/todo", false).Body.String(); !strings.Contains(body, `id="confirm-nyne"`) || !strings.Contains(body, `hx-post="/api/confirm-pending"`) {
		t.Error("The To do page has no row or no button for the link")
	}
}
