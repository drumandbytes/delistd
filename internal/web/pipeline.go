// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/inbox"
)

const pipelinePageSize = 50

// pipelineFilter is one of two lists: every reply (View "responses", under To
// do) or the latest request to each broker (View "requests", under Brokers).
type pipelineFilter struct {
	View, Status, Type, Search string
	NeedsReview                bool
	Page                       int
}

func readPipelineFilter(r *http.Request, view string) pipelineFilter {
	q := r.URL.Query()
	f := pipelineFilter{View: view, Search: strings.TrimSpace(q.Get("q"))}
	if view == "responses" {
		f.Type, f.NeedsReview = q.Get("type"), q.Get("needs_review") == "true"
	} else {
		f.Status = q.Get("status")
	}
	f.Page, _ = strconv.Atoi(q.Get("page"))
	if f.Page < 1 || f.Page > 1000000 {
		f.Page = 1
	}
	return f
}

// Path is the page the list is on.
func (f pipelineFilter) Path() string {
	if f.View == "responses" {
		return "/todo/replies"
	}
	return "/brokers/requests"
}

func (f pipelineFilter) URL() string {
	q := url.Values{}
	if f.Status != "" {
		q.Set("status", f.Status)
	}
	if f.Type != "" {
		q.Set("type", f.Type)
	}
	if f.Search != "" {
		q.Set("q", f.Search)
	}
	if f.NeedsReview {
		q.Set("needs_review", "true")
	}
	if f.Page > 1 {
		q.Set("page", strconv.Itoa(f.Page))
	}
	if len(q) == 0 {
		return f.Path()
	}
	return f.Path() + "?" + q.Encode()
}

type pipelineItem struct {
	BrokerName, BrokerID, Kind, Label, Subject, Snippet, URL, Action string
	At                                                               time.Time
	ID                                                               int64
	NeedsReview, AsksIDDoc, AsksAdID                                 bool
}
type pipelineView struct {
	Filter                         pipelineFilter
	Items                          []pipelineItem
	Total, Start, End, Pages       int
	PreviousURL, NextURL, ClearURL string
	Heading, LoadError             string
}

func pipelineLabel(kind string) string {
	labels := map[string]string{
		"email_sent": "Waiting for a reply", "unconfirmed": "May have been sent", "awaiting_response": "Waiting for a reply", "form_required": "Form required",
		"form_filled": "Form filled", "awaiting_captcha": "Awaiting CAPTCHA", "captcha_solved": "CAPTCHA solved",
		"awaiting_confirmation": "Awaiting confirmation", "confirmed": "Confirmed removal", "success": "Confirmed removal",
		"no_data_held": "Holds nothing about you", "rejected": "Refused", "failed": "Failed", "pending": "Processing",
		"unknown": "Unknown", "bounced": "Bounced", "manual_form": "Form required", "form": "Form required",
		"confirmation_required": "Confirmation required", "confirm": "Confirmation required", "confirmation": "Confirmation required",
		"captcha": "CAPTCHA", "review": "Needs review",
	}
	if label, ok := labels[kind]; ok {
		return label
	}
	return strings.ReplaceAll(kind, "_", " ")
}

// responsePreview is plain text, still escaped by html/template. Matching
// snippets let a body-only search explain why a reply was returned.
func responsePreview(body, search string) string {
	text := inbox.PlainText(body)
	runes := []rune(text)
	start := 0
	if search != "" {
		// One rune in, one rune out, so match indexes line up with runes.
		lower := make([]rune, len(runes))
		for i, r := range runes {
			lower[i] = unicode.ToLower(r)
		}
		if at := strings.Index(string(lower), strings.ToLower(search)); at > 0 {
			start = max(0, utf8.RuneCountInString(string(lower)[:at])-55)
		}
	}
	end := min(len(runes), start+220)
	preview := string(runes[start:end])
	if start > 0 {
		preview = "…" + preview
	}
	if end < len(runes) {
		preview += "…"
	}
	return preview
}

func (s *Server) loadPipelineStats(profileID string) (PipelineStats, history.ActionItems, error) {
	var stats PipelineStats
	var actions history.ActionItems
	if s.historyStore == nil {
		return stats, actions, fmt.Errorf("database not available")
	}
	stages, err := s.historyStore.GetPipelineStats(profileID)
	if err != nil {
		return stats, actions, err
	}
	actions, err = s.historyStore.GetActionItems(profileID)
	if err != nil {
		return stats, actions, err
	}
	approvals, err := s.approvals()
	if err != nil {
		return stats, actions, err
	}
	stats = PipelineStats{
		EmailSent: stages[history.PipelineEmailSent], AwaitingResponse: stages[history.PipelineAwaitingResponse],
		FormRequired: stages[history.PipelineFormRequired], FormFilled: stages[history.PipelineFormFilled],
		AwaitingCaptcha: stages[history.PipelineAwaitingCaptcha], CaptchaSolved: stages[history.PipelineCaptchaSolved],
		AwaitingConfirmation: stages[history.PipelineAwaitingConfirmation], Confirmed: stages[history.PipelineConfirmed],
		NoData: stages[history.PipelineNoData], Rejected: stages[history.PipelineRejected], Failed: stages[history.PipelineFailed],
		PendingTasks: actions.Total() + len(approvals), NeedsReview: actions.NeedsReview(),
	}
	return stats, actions, nil
}

// Waiting counts the requests nobody has answered yet: a sent email, and one
// the broker only acknowledged.
func (p PipelineStats) Waiting() int { return p.EmailSent + p.AwaitingResponse }

// hasStage reports whether a request belongs under the status filter. The two
// stages that only wait for a reply share one name, so either finds both.
func (f pipelineFilter) hasStage(st history.PipelineStatus) bool {
	waiting := func(v string) bool {
		return v == string(history.PipelineEmailSent) || v == string(history.PipelineAwaitingResponse)
	}
	return f.Status == "" || f.Status == string(st) || waiting(f.Status) && waiting(string(st))
}

func newPipelineView(f pipelineFilter) pipelineView {
	v := pipelineView{Filter: f, Heading: "Replies", ClearURL: pipelineFilter{View: f.View}.Path()}
	if f.View == "requests" {
		v.Heading = "Requests"
		if f.Status != "" {
			v.Heading = pipelineLabel(f.Status)
		}
	}
	if f.NeedsReview {
		v.Heading = "Needs Review"
	}
	return v
}

func (s *Server) pipelineResults(profileID string, f pipelineFilter) (pipelineView, error) {
	v := newPipelineView(f)
	if s.historyStore == nil {
		return v, fmt.Errorf("database not available")
	}
	if f.View == "responses" {
		responses, total, err := s.historyStore.QueryBrokerResponses(profileID, history.ResponseQuery{Type: f.Type, NeedsReview: f.NeedsReview, Search: f.Search, Limit: pipelinePageSize, Offset: (f.Page - 1) * pipelinePageSize})
		if err != nil {
			return v, err
		}
		v.Total = total
		if f.Page > 1 && (f.Page-1)*pipelinePageSize >= total {
			f.Page = 1
			return s.pipelineResults(profileID, f)
		}
		for _, r := range responses {
			v.Items = append(v.Items, pipelineItem{BrokerName: r.BrokerName, BrokerID: r.BrokerID, Kind: r.ResponseType, Label: pipelineLabel(r.ResponseType), Subject: r.EmailSubject, Snippet: responsePreview(r.EmailBody, f.Search), URL: fmt.Sprintf("/pipeline/responses/%d", r.ID), Action: "Read response", At: r.ReceivedAt, ID: r.ID, NeedsReview: r.NeedsReview, AsksIDDoc: r.AsksIDDoc, AsksAdID: r.AsksAdID})
		}
	} else {
		requests, err := s.historyStore.LatestRequests(profileID)
		if err != nil {
			return v, err
		}
		for _, r := range requests {
			if !f.hasStage(r.Stage()) || !containsAnyFold(strings.ToLower(f.Search), r.BrokerName, r.BrokerID, r.Email) {
				continue
			}
			v.Items = append(v.Items, pipelineItem{BrokerName: r.BrokerName, BrokerID: r.BrokerID, Kind: string(r.Stage()), Label: pipelineLabel(string(r.Stage())), Subject: r.Email, URL: "/brokers?search=" + url.QueryEscape(r.BrokerName), Action: "View broker", At: r.SentAt, ID: r.ID})
		}
		sort.SliceStable(v.Items, func(i, j int) bool {
			a, b := v.Items[i], v.Items[j]
			if a.At.Equal(b.At) {
				return a.ID > b.ID
			}
			return a.At.After(b.At)
		})
		v.Total = len(v.Items)
		if f.Page > 1 && (f.Page-1)*pipelinePageSize >= v.Total {
			f.Page = 1
		}
		start := (f.Page - 1) * pipelinePageSize
		v.Items = v.Items[start:min(start+pipelinePageSize, v.Total)]
	}
	v.Filter = f
	v.Pages = max(1, (v.Total+pipelinePageSize-1)/pipelinePageSize)
	if v.Total > 0 {
		v.Start = (f.Page-1)*pipelinePageSize + 1
		v.End = v.Start + len(v.Items) - 1
	}
	if f.Page > 1 {
		prev := f
		prev.Page--
		v.PreviousURL = prev.URL()
	}
	if f.Page < v.Pages {
		next := f
		next.Page++
		v.NextURL = next.URL()
	}
	return v, nil
}

// pipelinePage serves one of the two lists.
func (s *Server) pipelinePage(view, title, lede string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cfg := s.getConfig()
		if cfg == nil || !cfg.HasProfile() {
			http.Redirect(w, r, "/setup", http.StatusFound)
			return
		}
		v, err := s.pipelineResults(s.activeProfile(r).ID, readPipelineFilter(r, view))
		if err != nil {
			v.LoadError = "This list could not be loaded. Try again."
		}
		w.Header().Add("Vary", "HX-Request")
		w.Header().Add("Vary", "HX-History-Restore-Request")
		// History restoration needs the full document, not only the list fragment.
		if r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-History-Restore-Request") != "true" {
			w.Header().Set("HX-Push-Url", v.Filter.URL())
			if err != nil {
				htmlStatus(w, http.StatusInternalServerError)
			}
			s.renderPartial(w, "partials/pipeline-content.html", v)
			return
		}
		if err != nil {
			htmlStatus(w, http.StatusInternalServerError)
		}
		s.renderWithCSRF(w, r, "pipeline.html", map[string]interface{}{"Title": title, "Lede": lede, "Pipeline": v})
	}
}

// inboxTool is a row of the "Inbox tools" fold. ID names its button and, with
// "-spinner", its busy indicator.
type inboxTool struct{ ID, Post, Label, Tip string }

var inboxTools = []inboxTool{
	{"scan-inbox", "/api/inbox/scan", "Scan Inbox",
		`Fetches the broker emails of the last 7 days (or the number of days you set) and extracts opt-out form links. Processed emails are automatically moved to a "Delistd" folder in your inbox. Replies from unverified senders are flagged for review and do not change a broker's status.`},
	{"reclassify", "/api/inbox/reclassify", "Reclassify",
		"Re-analyzes previously scanned emails to extract form URLs that may have been missed. Use if forms aren't showing up."},
	{"bounces", "/api/inbox/bounces", "Check bounces",
		"Looks for undeliverable-mail notices for brokers you emailed, and lets you clear their dead addresses. Bounces from unverified senders are listed but never cleared automatically."},
	{"unmatched", "/api/inbox/unmatched", "Unmatched replies",
		"Lists mail that looks like a reply to a removal request but could not be matched to a broker, so you can file each one under the right broker by hand."},
}
