// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/history"
)

var (
	scriptTag    = regexp.MustCompile(`(?is)<script\b([^>]*)>`)
	eventAttr    = regexp.MustCompile(`(?i)[\s"']on[a-z]+\s*=`)
	inlineAction = regexp.MustCompile(`(?i)javascript:|hx-on|hx-vals=["']js:`)
)

// The CSP has no 'unsafe-inline' for scripts, so a template with inline code
// or an inline handler would be blocked in the browser. Page code lives in
// static/js; server data goes in data-* attributes.
func TestTemplatesHaveNoInlineScript(t *testing.T) {
	check := func(path string, b []byte) {
		src := string(b)
		for _, m := range scriptTag.FindAllStringSubmatch(src, -1) {
			if !strings.Contains(m[1], "src=") && !strings.Contains(m[1], "application/json") {
				t.Errorf("%s: inline <script%s> - move it to static/js", path, m[1])
			}
		}
		if m := eventAttr.FindString(src); m != "" {
			t.Errorf("%s: inline event handler %q - use a data attribute and a delegated listener", path, m)
		}
		if m := inlineAction.FindString(src); m != "" {
			t.Errorf("%s: %q needs script execution", path, m)
		}
	}
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		isTemplate := strings.HasPrefix(path, "templates"+string(filepath.Separator)) && strings.HasSuffix(path, ".html")
		isGo := strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go")
		if isTemplate || isGo {
			b, _ := os.ReadFile(path) //nolint:gosec // test walks its own source tree
			check(path, b)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCSPHasNoInlineScript(t *testing.T) {
	rec := do(t, smokeServer(t), http.MethodGet, "/", false)
	csp := rec.Header().Get("Content-Security-Policy")
	for _, d := range strings.Split(csp, ";") {
		if d = strings.TrimSpace(d); strings.HasPrefix(d, "script-src") && strings.Contains(d, "unsafe-") {
			t.Errorf("script-src allows %q", d)
		}
	}
	if !strings.Contains(csp, "script-src 'self'") {
		t.Errorf("no script-src in %q", csp)
	}
}

// A row action on the Action Needed page drops the row and fires tasks-changed;
// #tasks-live then refetches /tasks, so counts, pills and the empty state follow.
func TestTasksPageRefreshesAfterRowAction(t *testing.T) {
	s := smokeServer(t)
	task := &history.PendingTask{ProfileID: "default", BrokerID: "spokeo", BrokerName: "Spokeo", TaskType: history.TaskManualForm, FormURL: "https://spokeo.com/optout"}
	if err := s.historyStore.AddPendingTask(task); err != nil {
		t.Fatal(err)
	}

	page := do(t, s, http.MethodGet, "/tasks", false).Body.String()
	for _, want := range []string{`id="tasks-live"`, `hx-trigger="tasks-changed from:body"`, `hx-select="#tasks-live"`, `data-filter-set="form"`} {
		if !strings.Contains(page, want) {
			t.Errorf("/tasks lacks %s", want)
		}
	}
	if strings.Contains(page, `id="empty-state"`) {
		t.Error("empty state shown with a pending task")
	}

	rec := do(t, s, http.MethodPost, fmt.Sprintf("/tasks/%d/complete", task.ID), true)
	if rec.Code != http.StatusOK || rec.Header().Get("HX-Trigger") != "tasks-changed" || rec.Body.Len() != 0 || rec.Header().Get("Location") != "" {
		t.Errorf("htmx complete: %d trigger=%q location=%q body=%q", rec.Code, rec.Header().Get("HX-Trigger"), rec.Header().Get("Location"), rec.Body.String())
	}

	// what the triggered refetch returns
	page = do(t, s, http.MethodGet, "/tasks", true).Body.String()
	if !strings.Contains(page, `id="empty-state"`) || !strings.Contains(page, "All caught up") {
		t.Error("refetched page lacks the empty state")
	}
	if strings.Contains(page, `id="tasks-live"`) == false {
		t.Error("refetched page lacks #tasks-live to select")
	}
}

// Regression: the script sat after the template's closing action and never
// rendered.
func TestProfileFormLoadsItsScripts(t *testing.T) {
	body := do(t, smokeServer(t), http.MethodGet, "/settings/profiles/new", false).Body.String()
	for _, js := range []string{"profile-fields.js", "mail-account.js"} {
		if !strings.Contains(body, "/static/js/"+js) {
			t.Errorf("profile form lacks %s", js)
		}
	}
}
