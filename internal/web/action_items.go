// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"fmt"

	"github.com/drumandbytes/delistd/internal/history"
)

// The To do page lists several kinds of work in one list. They are
// turned into the same shape here so the template draws every row the same way.

const timeFormat = "Jan 2, 2006 3:04 PM"

type chip struct{ Class, Text string }

// itemLine is one line of detail; a Link makes the text a link.
type itemLine struct {
	Class string
	Text  string
	Link  string
}

// itemAction is a button or link at the end of a row.
type itemAction struct {
	Label, Class, Icon string
	Aria               string // accessible name for an icon-only control
	Href               string // a link when set,
	Post, Confirm      string // else a button that POSTs here after confirming
	External           bool   // opens in a new tab
}

type actionItem struct {
	ID      string // the element id, when other code needs to find the row
	Type    string // what the filter buttons match: form, captcha, confirmation, review ...
	Status  string // "completed" rows are hidden until that filter is chosen
	Title   string
	Href    string // where the title leads: the task or the reply behind the row
	Chips   []chip
	Aside   string
	Lines   []itemLine
	Actions []itemAction
	Done    bool // a finished row shows a "Done" mark instead of actions
}

func (i actionItem) Hidden() bool { return i.Status == "completed" }

const (
	btnSmall   = "btn text-xs px-3 py-1.5"
	chipInfo   = "chip chip-info"
	chipWarn   = "chip chip-warning" //nolint:gosec // CSS class names, not credentials
	chipDone   = "chip chip-success"
	lineMuted  = "text-xs text-muted mt-1"
	lineLink   = "text-xs text-accent mt-1 truncate"
	lineSubj   = "text-xs text-muted mt-1 truncate"
	taskKind   = "task"
	noteClass  = "text-sm text-secondary mt-2"
	stampClass = "text-xs text-muted mt-2"
)

// taskFilterType is the name the filter buttons use for a task type.
func taskFilterType(t history.TaskType) string {
	switch t {
	case history.TaskManualForm:
		return "form"
	case history.TaskConfirm:
		return "confirmation"
	}
	return string(t)
}

func taskChip(t history.TaskType) chip {
	switch t {
	case history.TaskCaptcha:
		return chip{chipWarn, "CAPTCHA"}
	case history.TaskManualForm:
		return chip{chipInfo, "Form required"}
	case history.TaskReview:
		return chip{chipWarn, "Needs review"}
	case history.TaskConfirm, "confirmation":
		return chip{chipInfo, "Confirmation"}
	}
	return chip{"chip chip-neutral", string(t)}
}

// replyPath is the page of one reply, or nothing without a reply.
func replyPath(id int64) string {
	if id == 0 {
		return ""
	}
	return fmt.Sprintf("/pipeline/responses/%d", id)
}

func formItem(f history.FormWithStatus) actionItem {
	return actionItem{
		ID: "form-" + f.BrokerID, Type: "form", Status: "pending", Title: f.BrokerName, Href: replyPath(f.ResponseID),
		Chips: []chip{{chipInfo, "Form"}},
		Lines: []itemLine{
			{lineSubj, f.EmailSubject, ""},
			{lineLink, f.FormURL, f.FormURL},
			{lineMuted, "Detected " + f.DetectedAt.Local().Format(timeFormat), ""},
		},
		Actions: []itemAction{
			{Label: "Open Form", Class: btnSmall + " btn-primary", Icon: "external-link", Href: f.FormURL, External: true},
			{Label: "Done", Class: btnSmall + " btn-secondary", Icon: "check", Post: "/forms/" + f.BrokerID + "/complete", Confirm: "Mark this form as complete?"},
			{Aria: "Skip", Class: "btn btn-ghost text-xs px-2 py-1.5", Icon: "chevron-double-right", Post: "/forms/" + f.BrokerID + "/skip", Confirm: "Skip this item?"},
		},
	}
}

func confirmItem(r history.BrokerResponse) actionItem {
	return actionItem{
		ID: "confirm-" + r.BrokerID, Type: "confirmation", Status: "pending", Title: r.BrokerName, Href: replyPath(r.ID),
		Chips: []chip{{chipInfo, "Confirmation"}},
		Lines: []itemLine{
			{lineSubj, r.EmailSubject, ""},
			{lineLink, r.ConfirmURL, r.ConfirmURL},
			{lineMuted, "Received " + r.ReceivedAt.Local().Format(timeFormat), ""},
		},
		Actions: []itemAction{
			{Label: "Open", Class: btnSmall + " btn-primary", Icon: "external-link", Href: r.ConfirmURL, External: true},
			{Label: "Done", Class: btnSmall + " btn-secondary", Icon: "check", Post: "/forms/" + r.BrokerID + "/complete", Confirm: "Mark this task as complete?"},
			{Aria: "Skip", Class: "btn btn-ghost text-xs px-2 py-1.5", Icon: "chevron-double-right", Post: "/forms/" + r.BrokerID + "/skip", Confirm: "Skip this item?"},
		},
	}
}

func taskItem(t history.PendingTask) actionItem {
	it := actionItem{
		Type: taskFilterType(t.TaskType), Status: t.Status, Title: t.BrokerName, Href: fmt.Sprintf("/tasks/%d", t.ID),
		Chips: []chip{taskChip(t.TaskType)}, Aside: t.ActorLabel(),
	}
	if t.NeedsReview() && t.TaskType != history.TaskReview {
		it.Chips = append(it.Chips, chip{chipWarn, "Needs review"})
	}
	if t.FormURL != "" {
		it.Lines = append(it.Lines, itemLine{lineLink, t.FormURL, t.FormURL})
	}
	if t.Notes != "" {
		it.Lines = append(it.Lines, itemLine{noteClass, t.Notes, ""})
	}
	it.Lines = append(it.Lines, itemLine{stampClass, "Created " + t.CreatedAt.Local().Format(timeFormat), ""})

	switch {
	case t.TaskType == history.TaskCaptcha:
		it.Actions = append(it.Actions, itemAction{Label: "Open Helper", Class: btnSmall + " btn-primary", Icon: "external-link", Href: fmt.Sprintf("/tasks/%d/helper", t.ID)})
	case t.FormURL != "":
		it.Actions = append(it.Actions, itemAction{Label: "Open", Class: btnSmall + " btn-primary", Icon: "external-link", Href: t.FormURL, External: true})
	default:
		it.Actions = append(it.Actions, itemAction{Label: "Review", Class: btnSmall + " btn-primary", Icon: "eye", Href: it.Href})
	}
	it.Actions = append(it.Actions, itemAction{Label: "Done", Class: btnSmall + " btn-secondary", Icon: "check",
		Post: fmt.Sprintf("/tasks/%d/complete", t.ID), Confirm: "Mark this task as complete?"})
	return it
}

func reviewItem(r history.BrokerResponse) actionItem {
	it := actionItem{
		Type: "review", Status: "pending", Title: r.BrokerName, Href: replyPath(r.ID),
		Lines: []itemLine{
			{lineSubj, r.EmailSubject, ""},
			{"text-xs text-secondary mt-1", "Response type: " + pipelineLabel(r.ResponseType), ""},
			{lineMuted, "Received " + r.ReceivedAt.Local().Format(timeFormat), ""},
		},
		Actions: []itemAction{
			{Label: "Review", Class: btnSmall + " btn-primary", Icon: "eye", Href: replyPath(r.ID)},
			{Label: "Mark Reviewed", Class: btnSmall + " btn-secondary", Icon: "check", Post: fmt.Sprintf("/api/pipeline/responses/%d/reviewed", r.ID), Confirm: "Mark this as reviewed?"},
		},
	}
	if r.NeedsReview {
		it.Chips = append(it.Chips, chip{chipWarn, "Needs review"})
	}
	if r.IDLetterSent {
		it.Chips = append(it.Chips, chip{chipDone, "ID letter sent"})
	} else if r.AsksIDDoc {
		it.Chips = append(it.Chips, chip{chipInfo, "Asks for ID document"})
	}
	if r.AsksAdID {
		it.Chips = append(it.Chips, chip{chipInfo, "Asks for advertising ID"})
	}
	return it
}

func finishedItem(typ, title, what string) actionItem {
	return actionItem{Type: typ, Status: "completed", Title: title, Chips: []chip{{chipDone, "Completed"}},
		Lines: []itemLine{{lineMuted, what, ""}}, Done: true}
}

// taskPageSize is how many rows of each filter the page renders at first; the
// filters work in the browser, so every one needs its own rows there.
const taskPageSize = 50

// filterKey is the filter button that shows the row.
func (i actionItem) filterKey() string {
	if i.Hidden() {
		return "completed"
	}
	return i.Type
}

// limitItems keeps the first limit rows of each filter. cut names the filters
// that have more.
func limitItems(items []actionItem, limit int) (shown []actionItem, cut []string) {
	n := map[string]int{}
	for _, it := range items {
		key := it.filterKey()
		n[key]++
		switch {
		case n[key] <= limit:
			shown = append(shown, it)
		case n[key] == limit+1:
			cut = append(cut, key)
		}
	}
	return shown, cut
}

// buildActionItems lists the page's rows in display order: pending forms,
// confirmation links, tasks, reviews, then the finished ones that stay hidden until the Completed
// filter is chosen. pending says whether any visible row exists.
func buildActionItems(forms []history.FormWithStatus, confirms []history.BrokerResponse, tasks []history.PendingTask, reviews []history.BrokerResponse, completed []history.PendingTask) (items []actionItem, pending bool) {
	for _, f := range forms {
		if f.Status == "pending" {
			items = append(items, formItem(f))
		}
	}
	for _, r := range confirms {
		items = append(items, confirmItem(r))
	}
	for _, t := range tasks {
		items = append(items, taskItem(t))
	}
	for _, r := range reviews {
		items = append(items, reviewItem(r))
	}
	pending = len(items) > 0
	for _, t := range completed {
		items = append(items, finishedItem(taskFilterType(t.TaskType), t.BrokerName, "Task completed"))
	}
	for _, f := range forms {
		if f.Status == "filled" {
			items = append(items, finishedItem("form", f.BrokerName, "Form submitted successfully"))
		}
	}
	return items, pending
}
