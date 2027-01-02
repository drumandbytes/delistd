// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"strings"
	"time"
)

// ActionItems feeds the action rows and counters on both web pages. A form that
// has a task shows once; reviews stand alone and aren't limited to type "unknown".
type ActionItems struct {
	Forms    []FormWithStatus
	Confirms []BrokerResponse // replies whose confirmation link still has to be opened
	Tasks    []PendingTask
	Reviews  []BrokerResponse
}

func (a ActionItems) Total() int {
	return len(a.Forms) + len(a.Confirms) + len(a.Tasks) + len(a.Reviews)
}

func (a ActionItems) NeedsReview() int {
	n := len(a.Reviews)
	for _, t := range a.Tasks {
		if t.NeedsReview() {
			n++
		}
	}
	return n
}

func (a ActionItems) FormsToFill() int {
	n := len(a.Forms)
	for _, t := range a.Tasks {
		if t.TaskType == TaskManualForm && !t.NeedsReview() {
			n++
		}
	}
	return n
}

// NeedsReview: review tasks, plus automation outcomes the agent couldn't settle
// (they stay pending until a person looks).
func (t PendingTask) NeedsReview() bool {
	return t.TaskType == TaskReview || t.ReviewReason != ""
}

// ActorLabel names the AI agent that recorded a task. Tasks you made are unlabelled.
func (t PendingTask) ActorLabel() string {
	if name, ok := strings.CutPrefix(t.Actor, "mcp:"); ok {
		if name == "" {
			return "Recorded by an AI agent"
		}
		return "Recorded by an AI agent (" + name + ")"
	}
	return ""
}

func (s *Store) GetActionItems(profileID string) (ActionItems, error) {
	var a ActionItems
	forms, err := s.GetFormsWithStatus(profileID)
	if err != nil {
		return a, err
	}
	a.Tasks, err = s.GetPendingTasks(profileID, "", "pending")
	if err != nil {
		return a, err
	}
	withTask := make(map[string]bool)
	for _, t := range a.Tasks {
		if t.TaskType == TaskManualForm || t.TaskType == TaskCaptcha {
			withTask[t.BrokerID] = true
		}
	}
	if a.Confirms, err = s.openConfirmations(profileID, a.Tasks); err != nil {
		return a, err
	}
	confirms := make(map[string]BrokerResponse, len(a.Confirms))
	for _, c := range a.Confirms {
		confirms[c.BrokerID] = c
	}
	for _, f := range forms {
		// the broker has the form already and now waits for its link
		if c, ok := confirms[f.BrokerID]; ok && !f.DetectedAt.After(c.CreatedAt) {
			continue
		}
		if f.Status == "pending" && !withTask[f.BrokerID] {
			a.Forms = append(a.Forms, f)
		}
	}
	if a.Reviews, err = s.GetBrokerResponses(profileID, "", true, -1); err != nil {
		return a, err
	}
	asks, err := s.openIDDemands(profileID)
	if err != nil {
		return a, err
	}
	for i, r := range a.Reviews {
		if !r.AsksIDDoc {
			continue
		}
		if a.Reviews[i].IDLetterSent, err = s.idLetterSent(profileID, r); err != nil {
			return a, err
		}
	}
	a.Reviews = append(a.Reviews, asks...)
	return a, nil
}

// SettleBroker records that a person has dealt with a broker's form or
// confirmation link: status is "completed" or "skipped".
func (s *Store) SettleBroker(profileID, brokerID, status string) error {
	confirms, err := s.openConfirmations(profileID, nil)
	if err != nil {
		return err
	}
	task := PendingTask{ProfileID: profileID, BrokerID: brokerID, BrokerName: brokerID, TaskType: TaskManualForm}
	for _, c := range confirms {
		if c.BrokerID == brokerID {
			task.TaskType, task.BrokerName = TaskConfirm, c.BrokerName
		}
	}
	if task.TaskType == TaskManualForm {
		forms, err := s.GetFormsWithStatus(profileID)
		if err != nil {
			return err
		}
		for _, f := range forms {
			if f.BrokerID == brokerID {
				task.BrokerName, task.FormURL = f.BrokerName, f.FormURL
			}
		}
		if status == "completed" {
			if err := s.UpdatePipelineStatusBy(profileID, brokerID, PipelineFormFilled, "human"); err != nil {
				return err
			}
		}
	}
	if err := s.AddPendingTask(&task); err != nil {
		return err
	}
	return s.CompletePendingTask(task.ID, profileID, status)
}

// openIDDemands lists the replies asking for an identity document that still
// need a person and are not already listed for review.
func (s *Store) openIDDemands(profileID string) ([]BrokerResponse, error) {
	replies, err := s.GetBrokerResponses(profileID, "", false, -1)
	if err != nil {
		return nil, err
	}
	requests, err := s.LatestRequests(profileID)
	if err != nil {
		return nil, err
	}
	open := make(map[string]time.Time, len(requests))
	for _, r := range requests {
		if PipelineRank(r.PipelineStatus) < PipelineRank(PipelineFailed) {
			open[r.BrokerID] = r.SentAt.Truncate(time.Second)
		}
	}
	var out []BrokerResponse
	for _, r := range replies {
		sent, ok := open[r.BrokerID]
		if !ok || !r.AsksIDDoc || r.NeedsReview || r.Reviewed || r.ReceivedAt.Before(sent) {
			continue
		}
		delete(open, r.BrokerID)
		answered, err := s.idLetterSent(profileID, r)
		if err != nil {
			return nil, err
		}
		if !answered {
			out = append(out, r)
		}
	}
	return out, nil
}

// idLetterSent reports whether the request r answers already has its letter.
func (s *Store) idLetterSent(profileID string, r BrokerResponse) (bool, error) {
	req, err := s.RequestAnsweredBy(profileID, r.BrokerID, r.ReceivedAt)
	if err != nil || req == nil {
		return false, err
	}
	return s.IDRefusalSent(IDRefusal{ProfileID: profileID, BrokerID: r.BrokerID, RequestID: req.ID})
}

// openConfirmations lists the newest reply per broker that carries a
// confirmation link nobody has dealt with: it answers the latest request, the
// request has not ended, and no confirmation task or review covers it.
func (s *Store) openConfirmations(profileID string, tasks []PendingTask) ([]BrokerResponse, error) {
	replies, err := s.GetBrokerResponses(profileID, "confirmation_required", false, -1)
	if err != nil || len(replies) == 0 {
		return nil, err
	}
	requests, err := s.LatestRequests(profileID)
	if err != nil {
		return nil, err
	}
	open := make(map[string]time.Time, len(requests))
	for _, r := range requests {
		if PipelineRank(r.PipelineStatus) <= PipelineRank(PipelineAwaitingConfirmation) {
			open[r.BrokerID] = r.SentAt.Truncate(time.Second)
		}
	}
	for _, t := range tasks {
		if t.TaskType == TaskConfirm {
			delete(open, t.BrokerID)
		}
	}
	done, err := s.GetPendingTasks(profileID, TaskConfirm, "")
	if err != nil {
		return nil, err
	}
	settled := make(map[string]time.Time, len(done))
	for _, t := range done {
		if t.Status != "pending" && t.CreatedAt.After(settled[t.BrokerID]) {
			settled[t.BrokerID] = t.CreatedAt
		}
	}
	var out []BrokerResponse
	for _, r := range replies {
		sent, ok := open[r.BrokerID]
		if !ok || r.NeedsReview || r.ConfirmURL == "" || r.ReceivedAt.Before(sent) || settled[r.BrokerID].After(r.ReceivedAt) {
			continue
		}
		delete(open, r.BrokerID) // newest first: older links are superseded
		out = append(out, r)
	}
	return out, nil
}

// ResponseQuery searches the entire active profile before applying pagination.
type ResponseQuery struct {
	Type        string
	NeedsReview bool
	Search      string
	Limit       int
	Offset      int
}

func responseWhere(profileID string, q ResponseQuery) (string, []any) {
	where := "profile_id = ?"
	args := []any{normalizeProfileID(profileID)}
	if q.Type != "" {
		where += " AND response_type = ?"
		args = append(args, q.Type)
	}
	if q.NeedsReview {
		where += " AND needs_review = 1"
	}
	if search := strings.TrimSpace(q.Search); search != "" {
		// Match Unicode case-insensitively, with %, _ and backslashes treated literally.
		where += ` AND (delistd_contains(broker_name, ?) OR delistd_contains(broker_id, ?) OR
			delistd_contains(email_from, ?) OR delistd_contains(email_subject, ?) OR delistd_contains(email_body, ?))`
		for range 5 {
			args = append(args, search)
		}
	}
	return where, args
}

func (s *Store) QueryBrokerResponses(profileID string, q ResponseQuery) ([]BrokerResponse, int, error) {
	where, args := responseWhere(profileID, q)
	var total int
	if err := s.queryRow(`SELECT COUNT(*) FROM broker_responses WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.queryBrokerResponses(`SELECT `+brokerResponseCols+` FROM broker_responses WHERE `+where+` ORDER BY received_at DESC, id DESC LIMIT ? OFFSET ?`, append(args, q.Limit, q.Offset)...)
	return rows, total, err
}
