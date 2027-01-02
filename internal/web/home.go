// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
)

// homeTodo is how many waiting tasks the "needs you" card names.
const homeTodo = 3

// homeCounts are the brokers a profile's bulk send can reach. Every page that
// states "how many" uses these, so they agree with the review page and
// `delistd send --dry-run`.
type homeCounts struct {
	Reachable int // in scope, not excluded, with an email address
	Ready     int // of those, due for an email now
	FormOnly  int // in scope without an email address
	Failed    int // their last email failed
	OtherOnly int // only handle other countries than the profile's

	NextOn time.Time // the first day one of the rest is due again; zero when none is waiting
	NextN  int       // how many are due that day
}

func (s *Server) countHome(cfg *config.Config, profileID string) homeCounts {
	var c homeCounts
	c.OtherOnly, _ = s.countryHidden(profileID)
	for _, b := range s.listBrokersWith(cfg, profileID, brokerQuery{}) {
		if b.Status == string(history.StatusFailed) {
			c.Failed++
		}
		if strings.TrimSpace(b.Email) == "" {
			c.FormOnly++
			continue
		}
		c.Reachable++
		if !b.Waiting {
			c.Ready++
			continue
		}
		y, m, d := b.dueAt.Date()
		switch day := time.Date(y, m, d, 0, 0, 0, 0, b.dueAt.Location()); {
		case c.NextOn.IsZero() || day.Before(c.NextOn):
			c.NextOn, c.NextN = day, 1
		case day.Equal(c.NextOn):
			c.NextN++
		}
	}
	return c
}

// homeTask is one line of the "needs you" card.
type homeTask struct{ Broker, What, Action, Href string }

func homeTasks(a history.ActionItems, batches, limit int) []homeTask {
	var out []homeTask
	for range batches { // first: an approval request expires
		out = append(out, homeTask{"AI agent", "Prepared a batch for you to approve", "Review", "/todo"})
	}
	for _, r := range a.Confirms {
		out = append(out, homeTask{r.BrokerName, "Sent a link you have to open", "Open task", "/todo#confirm-" + r.BrokerID})
	}
	for _, f := range a.Forms {
		out = append(out, homeTask{f.BrokerName, "Wants its own form filled in", "Open task", "/todo#form-" + f.BrokerID})
	}
	for _, t := range a.Tasks {
		what := "Wants its own form filled in"
		switch {
		case t.TaskType == history.TaskCaptcha:
			what = "Has a form that stopped at a CAPTCHA"
		case t.TaskType == history.TaskConfirm:
			what = "Sent a link you have to open"
		case t.NeedsReview():
			what = "Has a result you should check"
		}
		out = append(out, homeTask{t.BrokerName, what, "Open task", fmt.Sprintf("/tasks/%d", t.ID)})
	}
	for _, r := range a.Reviews {
		what := "Replied; check what it means"
		if r.ResponseType == "rejected" {
			what = "Refused your request"
		}
		out = append(out, homeTask{r.BrokerName, what, "Read reply", replyPath(r.ID)})
	}
	return out[:min(limit, len(out))]
}

// homeEvent is one line of "Latest".
type homeEvent struct {
	Broker       string
	At           time.Time
	Label, Badge string
}

// latest lists the newest requests with where each broker stands now.
func (s *Server) latest(profileID string, limit int) []homeEvent {
	if s.historyStore == nil {
		return nil
	}
	records, _ := s.historyStore.GetRecentRequests(profileID, limit)
	statuses, _ := s.historyStore.GetAllBrokerStatuses(profileID)
	var out []homeEvent
	for _, r := range records {
		e := homeEvent{Broker: r.BrokerName, At: r.SentAt, Label: "Sent", Badge: "badge-neutral"}
		stage := statuses[r.BrokerID].Pipeline
		switch {
		case r.Status == history.StatusUnconfirmed:
			e.Label, e.Badge = pipelineLabel("unconfirmed"), "badge-warning"
		case r.Status != history.StatusSent:
			e.Label, e.Badge = "Failed", "badge-error"
		case stage == history.PipelineConfirmed || stage == history.PipelineNoData:
			e.Label, e.Badge = pipelineLabel(string(stage)), "badge-success"
		case stage == history.PipelineRejected:
			e.Label, e.Badge = pipelineLabel(string(stage)), "badge-error"
		}
		out = append(out, e)
	}
	return out
}

// homeState picks the one card Home shows, most urgent first.
func homeState(unreadable, sending, needsYou, first bool) string {
	switch {
	case unreadable:
		return "unreadable"
	case sending:
		return "sending"
	case needsYou:
		return "todo"
	case first:
		return "first"
	}
	return "waiting"
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	cfg := s.getConfig()
	if cfg == nil || !cfg.HasProfile() {
		http.Redirect(w, r, "/setup", http.StatusFound)
		return
	}
	active := s.activeProfile(r)
	pipe, actions, err := s.loadPipelineStats(active.ID)
	if err != nil {
		log.Printf("Home: %v", err)
	}
	first := s.neverSent(active.ID)
	counts := s.countHome(cfg, active.ID)

	data := map[string]any{
		"Title": "Home", "Profile": active.Profile,
		"Counts": counts, "Silent": pipe.Waiting(), "Tasks": homeTasks(actions, pipe.PendingTasks-actions.Total(), homeTodo), "TaskCount": pipe.PendingTasks,
		"Manual": cfg.IsManualSend(), "Automation": s.inAppScheduling() || s.osInstalled(), "DryRun": cfg.Options.DryRun, "Inbox": s.inboxConfigured(r),
		"Latest": s.latest(active.ID, 5), "BatchSize": firstBatchSize,
	}
	data["NewerLists"], data["AskListNotice"] = listNotice(cfg)

	job := s.jobManager.GetActive(active.ID)
	if job != nil {
		job.locked(func() { data["JobDone"], data["JobTotal"] = job.Sent+job.Failed, job.Total })
	}
	state := homeState(err != nil, job != nil, pipe.PendingTasks > 0, first)
	data["State"] = state
	if state == "first" {
		// the review page may start from a narrower recommendation than the settings
		data["FirstTotal"] = counts.Ready
		if !cfg.IsManualSend() {
			data["FirstTotal"] = s.reviewSend(r).Total
		}
		data["BatchSize"] = min(firstBatchSize, data["FirstTotal"].(int))
	}
	if !first && err == nil {
		data["Standing"] = s.standing(active.ID, counts, pipe)
	}
	s.renderWithCSRF(w, r, "home.html", data)
}

// ledgerRow is a label and a count in a list; a Href makes it a link.
type ledgerRow struct {
	Href, Label, Class string
	Value              int
}

// standing is the "Where things stand" list. Each count is the length of the
// list it links to. The last rows appear only when there is something to say.
func (s *Server) standing(profileID string, c homeCounts, pipe PipelineStats) []ledgerRow {
	ready := "/send"
	if cfg := s.getConfig(); cfg != nil && cfg.IsManualSend() {
		ready = "/brokers#by-hand"
	}
	rows := []ledgerRow{
		{ready, "Ready to send", "", c.Ready},
		{"/brokers/requests?status=awaiting_response", "Waiting for a reply", "", pipe.Waiting()},
		{"/todo", "Needs you", "", pipe.PendingTasks},
		{"/brokers/requests?status=confirmed", "Confirmed removal", "", pipe.Confirmed},
		{"/brokers/requests?status=no_data_held", "Holds nothing about you", "", pipe.NoData},
		{"/brokers/requests?status=rejected", "Refused", "", pipe.Rejected},
	}
	again, gone := s.listingCounts(profileID) // the person's own marks
	for _, r := range []ledgerRow{
		{"/brokers?status=failed", "Failed to send", "text-error", c.Failed},
		{"", "Listed again", "", again},
		{"", "Not found when checked", "", gone},
	} {
		if r.Value > 0 {
			rows = append(rows, r)
		}
	}
	return rows
}
