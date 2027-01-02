// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"slices"
	"strings"

	"github.com/drumandbytes/delistd/internal/history"
	"github.com/go-chi/chi/v5"
)

func (s *Server) handleFormComplete(w http.ResponseWriter, r *http.Request) {
	s.settleForm(w, r, "completed")
}

func (s *Server) handleFormSkip(w http.ResponseWriter, r *http.Request) {
	s.settleForm(w, r, "skipped")
}

// settleForm takes a form or confirmation link off the To do list by recording
// it as a finished task. A submitted form does not confirm or refuse anything.
func (s *Server) settleForm(w http.ResponseWriter, r *http.Request, status string) {
	store := s.store(w, "Database not available")
	if store == nil {
		return
	}
	if err := store.SettleBroker(s.activeProfile(r).ID, chi.URLParam(r, "brokerID"), status); err != nil {
		http.Error(w, "Failed to update status", http.StatusInternalServerError)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		tasksChanged(w)
		return
	}
	http.Redirect(w, r, "/todo", http.StatusFound)
}

// tasksChanged answers a row action from the To do page: the row is
// dropped (empty swap) and the HX-Trigger makes #tasks-live refetch its counts,
// filter pills and empty state (tasks.html).
func tasksChanged(w http.ResponseWriter) {
	w.Header().Set("HX-Trigger", "tasks-changed")
	w.WriteHeader(http.StatusOK)
}

// taskFilter is a button that narrows the list to one kind of row.
type taskFilter struct {
	Key, Label, Icon string
	Count            int
}

// taskFilters are the buttons for the kinds of rows there are.
func taskFilters(items []actionItem) []taskFilter {
	count := map[string]int{}
	for _, it := range items {
		count[it.filterKey()]++
	}
	out := []taskFilter{{Key: "all", Label: "All", Count: len(items) - count["completed"]}}
	for _, f := range []taskFilter{
		{Key: "form", Label: "Forms", Icon: "document-text"},
		{Key: "captcha", Label: "CAPTCHA", Icon: "shield-check"},
		{Key: "confirmation", Label: "Confirmation", Icon: "mail"},
		{Key: "review", Label: "Needs review", Icon: "eye"},
		{Key: "completed", Label: "Completed", Icon: "check-circle"},
	} {
		if f.Count = count[f.Key]; f.Count > 0 {
			out = append(out, f)
		}
	}
	return out
}

func (s *Server) handleTodo(w http.ResponseWriter, r *http.Request) {
	cfg := s.getConfig()
	if cfg == nil || !cfg.HasProfile() {
		http.Redirect(w, r, "/setup", http.StatusFound)
		return
	}
	active := s.activeProfile(r)
	store := s.store(w, "Database not available")
	if store == nil {
		return
	}
	actions, err := store.GetActionItems(active.ID)
	if err != nil {
		// Home says what is wrong with the history, inside the layout
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	all, err := store.GetFormsWithStatus(active.ID)
	if err != nil {
		// Home says what is wrong with the history, inside the layout
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	previews, err := s.approvals()
	if err != nil {
		http.Error(w, "Unable to load approvals", http.StatusInternalServerError)
		return
	}
	// pending forms come only from the shared action projection
	forms := slices.Clone(actions.Forms)
	for _, f := range all {
		if f.Status != "pending" {
			forms = append(forms, f)
		}
	}
	completed, _ := store.GetPendingTasks(active.ID, "", "completed")

	items, hasPending := buildActionItems(forms, actions.Confirms, actions.Tasks, actions.Reviews, completed)
	filters := taskFilters(items)
	limit := rowLimit(r, taskPageSize)
	items, cut := limitItems(items, limit)
	s.renderWithCSRF(w, r, "todo.html", map[string]interface{}{
		"Title":           "To do",
		"Previews":        previews,
		"Items":           items,
		"HasPending":      hasPending,
		"WaitingLinks":    len(actions.Confirms),
		"Limit":           limit,
		"PageSize":        taskPageSize,
		"Cut":             strings.Join(cut, " "),
		"Filters":         filters,
		"InboxConfigured": cfg.InboxForProfile(active).Enabled,
		"InboxTools":      inboxTools,
	})
}

// taskFor loads the task a request is about, answering 404 itself when the id
// is not a number or no such task exists for the active profile.
func (s *Server) taskFor(w http.ResponseWriter, r *http.Request) (*history.PendingTask, int64, bool) {
	id, ok := urlID(r, "taskID")
	store := s.store(w, "Database not available")
	if store == nil {
		return nil, 0, false
	}
	var task *history.PendingTask
	if ok {
		task, _ = store.GetPendingTaskByID(id, s.activeProfile(r).ID)
	}
	if task == nil {
		http.Error(w, "Task not found", http.StatusNotFound)
		return nil, 0, false
	}
	return task, id, true
}

func (s *Server) handleTaskDetail(w http.ResponseWriter, r *http.Request) {
	task, _, ok := s.taskFor(w, r)
	if !ok {
		return
	}
	note, steps := taskInstructions(*task)
	s.renderWithCSRF(w, r, "task-detail.html", map[string]interface{}{"Title": "Task Detail", "Task": task, "Note": note, "Steps": steps})
}

func (s *Server) handleTaskComplete(w http.ResponseWriter, r *http.Request) {
	limitFormBody(w, r)
	status := r.FormValue("status")
	switch status {
	case "":
		status = "completed"
	case "completed", "skipped":
	default:
		http.Error(w, "unknown status", http.StatusBadRequest)
		return
	}
	s.finishTask(w, r, status)
}

func (s *Server) handleTaskSkip(w http.ResponseWriter, r *http.Request) {
	s.finishTask(w, r, "skipped")
}

// finishTask records the outcome. A row on the To do page (HTMX) gets
// tasksChanged; the detail and helper forms are sent on to the helper page.
// Failures answer with a small HTML fragment, since HTMX swaps the response
// into the page.
func (s *Server) finishTask(w http.ResponseWriter, r *http.Request, status string) {
	id, ok := urlID(r, "taskID")
	if !ok {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}
	if s.historyStore == nil {
		writeFragment(w, http.StatusInternalServerError, `<span class="text-error">Database not available</span>`)
		return
	}
	if err := s.historyStore.CompletePendingTask(id, s.activeProfile(r).ID, status); err != nil {
		writeFragment(w, http.StatusInternalServerError, fmt.Sprintf(`<span class="text-error">Error: %s</span>`, template.HTMLEscapeString(err.Error())))
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		tasksChanged(w)
		return
	}
	// only a CAPTCHA task has a helper page to go back to
	page := fmt.Sprintf("/tasks/%d", id)
	if t, _ := s.historyStore.GetPendingTaskByID(id, s.activeProfile(r).ID); t != nil && t.TaskType == history.TaskCaptcha {
		page += "/helper"
	}
	http.Redirect(w, r, page, http.StatusFound)
}

// the order and wording of the profile fields the helper page offers to copy
var helperFields = []struct{ Key, Label string }{
	{"email", "Email"}, {"firstName", "First Name"}, {"lastName", "Last Name"}, {"phone", "Phone"},
	{"address", "Address"}, {"city", "City"}, {"state", "State"}, {"zipCode", "ZIP Code"}, {"country", "Country"},
}

func (s *Server) handleTaskHelper(w http.ResponseWriter, r *http.Request) {
	task, id, ok := s.taskFor(w, r)
	if !ok {
		return
	}
	profileID := s.activeProfile(r).ID
	// stamps opened_at the first time; read the task again to show it
	if task.Status == "pending" {
		_ = s.historyStore.MarkTaskOpened(id, profileID)
	}
	if again, _ := s.historyStore.GetPendingTaskByID(id, profileID); again != nil {
		task = again
	}

	profile := map[string]string{}
	if task.BrowserState != "" {
		_ = json.Unmarshal([]byte(task.BrowserState), &profile)
	}
	ordered := make([]map[string]string, 0, len(helperFields))
	for _, f := range helperFields {
		if v := profile[f.Key]; v != "" {
			ordered = append(ordered, map[string]string{"key": f.Label, "value": v})
		}
	}
	s.renderWithCSRF(w, r, "task-helper.html", map[string]interface{}{
		"Title":          "CAPTCHA Task: " + task.BrokerName,
		"Task":           task,
		"ProfileData":    profile,
		"OrderedProfile": ordered,
	})
}

// taskInstructions is what the detail page tells a person to do: numbered
// steps for a task still open, and a plain note when there are none to give.
func taskInstructions(t history.PendingTask) (note string, steps []string) {
	if t.Status == "completed" {
		return "This task is complete. Review the saved notes and screenshot for its outcome. A submitted request does not by itself confirm that your data was removed.", nil
	}
	switch t.TaskType {
	case history.TaskCaptcha:
		return "", []string{
			`Click "Open Form" to navigate to the data broker's opt-out form.`,
			"Your information may already be filled in. Verify it's correct.",
			"Solve the CAPTCHA challenge (reCAPTCHA, hCaptcha, etc.).",
			"Submit the form and return here to mark the task complete.",
		}
	case history.TaskManualForm:
		return "", []string{
			`Click "Open Form" to navigate to the opt-out form.`,
			"Fill in your personal information as required.",
			"Submit the form to complete your opt-out request.",
			"Return here and mark the task as complete.",
		}
	case history.TaskReview:
		return "", []string{
			"Review the broker's response in your email inbox.",
			"Determine if action is needed (form, confirmation, etc.).",
			"Take appropriate action based on the response.",
			"Mark this task complete after reviewing.",
		}
	case history.TaskConfirm:
		return "", []string{
			"Check your email for a confirmation message from the broker.",
			"Click the confirmation link in the email.",
			"Wait for the confirmation page to load.",
			"Return here and mark the task as complete.",
		}
	}
	return "Review the task details and take appropriate action.", nil
}
