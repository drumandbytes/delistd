// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
)

func TestPagesRedirectToSetupWithoutProfile(t *testing.T) {
	for _, target := range []string{"/tasks", "/pipeline"} {
		rec := do(t, newTestServer(t, &config.Config{}), http.MethodGet, target, false)
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/setup" {
			t.Errorf("%s: %d %q", target, rec.Code, rec.Header().Get("Location"))
		}
	}
}

func TestTaskInstructions(t *testing.T) {
	note, steps := taskInstructions(history.PendingTask{Status: "completed", TaskType: history.TaskCaptcha})
	if !strings.Contains(note, "complete") || steps != nil {
		t.Errorf("completed: %q %v", note, steps)
	}
	if _, steps := taskInstructions(history.PendingTask{TaskType: "confirmation"}); len(steps) != 4 || !strings.Contains(steps[0], "confirmation message") {
		t.Errorf("confirmation steps: %v", steps)
	}
	if note, steps := taskInstructions(history.PendingTask{TaskType: "something-new"}); note == "" || steps != nil {
		t.Errorf("fallback: %q %v", note, steps)
	}
}

func TestPipelineLabelFallsBackToReadableKind(t *testing.T) {
	if got := pipelineLabel("some_new_kind"); got != "some new kind" {
		t.Errorf("got %q", got)
	}
	if got := pipelineLabel("bounced"); got != "Bounced" {
		t.Errorf("got %q", got)
	}
}

func TestResponsePreviewTruncates(t *testing.T) {
	long := strings.Repeat("a", 100) + " needle " + strings.Repeat("b", 400)
	got := responsePreview(long, "needle")
	if !strings.HasPrefix(got, "…") || !strings.HasSuffix(got, "…") || !strings.Contains(got, "needle") {
		t.Errorf("preview = %q", got)
	}
	if got := responsePreview("short", ""); got != "short" {
		t.Errorf("short preview = %q", got)
	}
}

func TestPipelineNilStoreAndPageClamp(t *testing.T) {
	s := nilStoreServer(t)
	if _, _, err := s.loadPipelineStats("default"); err == nil {
		t.Error("loadPipelineStats without a db returned no error")
	}
	if _, err := s.pipelineResults("default", pipelineFilter{Page: 1}, PipelineStats{}, history.ActionItems{}); err == nil {
		t.Error("pipelineResults without a db returned no error")
	}
	rec := do(t, smokeServer(t), http.MethodGet, "/pipeline?page=99", false)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "Unable to load") {
		t.Errorf("out-of-range page: %d", rec.Code)
	}
}

func TestComplaintsZipWithNothingOverdue(t *testing.T) {
	rec := do(t, smokeServer(t), http.MethodGet, "/export/complaints.zip", false)
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "past the response deadline") {
		t.Errorf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestTaskCompleteBadID(t *testing.T) {
	rec := post(t, smokeServer(t), "/tasks/abc/complete", url.Values{})
	if rec.Code != http.StatusNotFound {
		t.Errorf("bad task id: %d", rec.Code)
	}
}

func TestNavHidesAccountsWhenChecklistOff(t *testing.T) {
	s := smokeServer(t)
	cfg := *s.getConfig()
	off := false
	cfg.Social.Enabled = &off
	s.config.Store(&cfg)
	if body := do(t, s, http.MethodGet, "/tasks", false).Body.String(); strings.Contains(body, `href="/accounts"`) {
		t.Error("accounts link shown with the checklist off")
	}
	on := true
	cfg.Social.Enabled = &on
	s.config.Store(&cfg)
	if body := do(t, s, http.MethodGet, "/tasks", false).Body.String(); !strings.Contains(body, `href="/accounts"`) {
		t.Error("accounts link missing with the checklist on")
	}
}
