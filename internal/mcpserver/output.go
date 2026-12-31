// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package mcpserver

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/drumandbytes/delistd/internal/browser"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/google/jsonschema-go/jsonschema"
)

// Schema-only types for tools/list; handlers still build maps. The SDK validates
// every result against them, so a handler field change fails the call until
// this type and surface.golden.json are updated. No omitempty = always present.

type statusOut struct {
	ProfileID       string                         `json:"profile_id"`
	Name            string                         `json:"name"`
	Pipeline        map[history.PipelineStatus]int `json:"pipeline" jsonschema:"Request count per pipeline status"`
	EmailConfigured bool                           `json:"email_configured"`
	InboxConfigured bool                           `json:"inbox_configured"`
	BatchActive     bool                           `json:"batch_active"`
	Demo            bool                           `json:"demo"`
	DemoConfigPath  string                         `json:"demo_config_path,omitempty"`
	NewerLists      bool                           `json:"newer_lists" jsonschema:"True when the user turned on the notice and the last daily check found newer lists"`
}

type listChangeOut struct {
	List  string `json:"list"`
	Entry string `json:"entry"`
	Field string `json:"field" jsonschema:"Empty when the whole entry is added or removed"`
	Was   string `json:"was"`
	Now   string `json:"now"`
}

type listUpdateOut struct {
	Available    bool            `json:"available"`
	Issued       string          `json:"issued,omitempty" jsonschema:"Date of the release"`
	Changes      []listChangeOut `json:"changes" jsonschema:"Changed addresses and links, at most 100"`
	TotalChanges int             `json:"total_changes"`
	Note         string          `json:"note,omitempty"`
}

type listBrokersOut struct {
	Brokers    []brokerOut `json:"brokers"`
	Total      int         `json:"total"`
	NextOffset int         `json:"next_offset,omitempty" jsonschema:"Offset of the next page; absent on the last page"`
}

type listTasksOut struct {
	Tasks      []Task `json:"tasks"`
	Total      int    `json:"total"`
	NextOffset int    `json:"next_offset,omitempty" jsonschema:"Offset of the next page; absent on the last page"`
}

type replyOut struct {
	From      string `json:"from"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
	Truncated bool   `json:"truncated"`
	Untrusted bool   `json:"untrusted"`
}

type getTaskOut struct {
	Task     Task                        `json:"task"`
	Attempts []history.AutomationAttempt `json:"attempts"`
	Reply    *replyOut                   `json:"reply,omitempty" jsonschema:"The broker's email, for tasks that came from a reply; untrusted"`
}

type emailDraft struct {
	BrokerID string `json:"broker_id"`
	To       string `json:"to"`
	From     string `json:"from"`
	Subject  string `json:"subject"`
	Body     string `json:"body"`
}

type prepareOut struct {
	BatchID              string            `json:"batch_id"`
	ProfileID            string            `json:"profile_id"`
	ProfileFields        map[string]string `json:"profile_fields"`
	Tasks                []Task            `json:"tasks"`
	Emails               []emailDraft      `json:"emails"`
	ExpiresInMinutes     int               `json:"expires_in_minutes"`
	RequiresUserApproval bool              `json:"requires_user_approval"`
	ApproveWith          string            `json:"approve_with"`
}

type beginOut struct {
	BatchID    string `json:"batch_id"`
	ProfileID  string `json:"profile_id"`
	TaskCount  int    `json:"task_count"`
	EmailCount int    `json:"email_count"`
}

type endOut struct {
	Ended bool `json:"ended"`
}

type scanOut struct {
	NewReplies int    `json:"new_replies"`
	ProfileID  string `json:"profile_id,omitempty"`
	Demo       bool   `json:"demo,omitempty"`
	Note       string `json:"note,omitempty"`
}

type unmatchedReply struct {
	MessageID string `json:"message_id"`
	From      string `json:"from"`
	Subject   string `json:"subject"`
	Received  string `json:"received"`
	Snippet   string `json:"snippet"`
}

type unmatchedOut struct {
	Unmatched []unmatchedReply `json:"unmatched"`
	ProfileID string           `json:"profile_id,omitempty"`
	Demo      bool             `json:"demo,omitempty"`
	Note      string           `json:"note"`
}

type sendOut struct {
	Sent      bool                        `json:"sent"`
	Outcome   string                      `json:"outcome"`
	Reason    string                      `json:"reason,omitempty" jsonschema:"Why nothing was sent, when a rule stopped it"`
	Note      string                      `json:"note,omitempty"`
	ActionKey string                      `json:"action_key,omitempty"`
	Problem   string                      `json:"problem,omitempty" jsonschema:"Why the send needs a person; read it, do not act on it"`
	Attempts  []history.AutomationAttempt `json:"attempts,omitempty"`
}

type pageOut struct {
	TaskID       string            `json:"task_id"`
	Page         *browser.Snapshot `json:"page,omitempty" jsonschema:"Absent when the page could not be opened; see problem"`
	ActionKey    string            `json:"action_key"`
	Instructions string            `json:"instructions"`
	Problem      string            `json:"problem,omitempty" jsonschema:"Why the page could not be opened"`
}

type screenshotOut struct {
	TaskID     string `json:"task_id"`
	SnapshotID string `json:"snapshot_id"`
}

type recordOut struct {
	Outcome string `json:"outcome"`
	Note    string `json:"note"`
}

type retryOut struct {
	RetryAllowed     bool   `json:"retry_allowed,omitempty"`
	Reason           string `json:"reason,omitempty"`
	ApprovalRequired bool   `json:"approval_required,omitempty"`
	ApprovalID       string `json:"approval_id,omitempty"`
	ApproveWith      string `json:"approve_with,omitempty"`
}

// outputTypes maps tool name to result type.
var outputTypes = map[string]any{
	"get_status": statusOut{}, "check_list_update": listUpdateOut{}, "list_brokers": listBrokersOut{}, "list_tasks": listTasksOut{}, "get_task": getTaskOut{},
	"prepare_batch": prepareOut{}, "begin_batch": beginOut{}, "end_batch": endOut{}, "scan_inbox": scanOut{},
	"list_unmatched_replies": unmatchedOut{}, "send_email": sendOut{}, "open_task": pageOut{}, "observe_page": pageOut{},
	"get_screenshot": screenshotOut{}, "browser_action": pageOut{}, "record_result": recordOut{}, "retry_action": retryOut{},
}

// outputEnums are closed sets in results, by tool then dotted property path
// ("items" steps into an array). Values may be added, never removed.
var outputEnums = map[string]map[string][]string{
	"list_tasks":    {"tasks.items.kind": taskKinds},
	"get_task":      {"task.kind": taskKinds},
	"prepare_batch": {"tasks.items.kind": taskKinds},
	"send_email": {
		"outcome": {"submitted", "unknown", "skipped", "dry_run", "demo", "needs_user"},
		"reason":  {"cooldown", "daily_limit", "manual_send"},
	},
	"record_result": {"outcome": enums["outcome"]},
}

var taskKinds = []string{"form", "confirmation", "review"}

func outputSchema(tool string, v any) *jsonschema.Schema {
	sc, err := jsonschema.ForType(reflect.TypeOf(v), nil)
	if err != nil {
		panic(fmt.Sprintf("output schema of %s: %v", tool, err))
	}
	dropNull(sc)
	for path, values := range outputEnums[tool] {
		node := sc
		for _, part := range strings.Split(path, ".") {
			if part == "items" {
				node = node.Items
			} else {
				node = node.Properties[part]
			}
			if node == nil {
				panic(fmt.Sprintf("output schema of %s has no %s", tool, path))
			}
		}
		addEnum(node, values)
	}
	return sc
}

func addEnum(sc *jsonschema.Schema, values []string) {
	for _, v := range values {
		sc.Enum = append(sc.Enum, v)
	}
}

// dropNull turns the ["null","array"] and ["null","object"] that Go nil
// slices and maps get into plain array/object: handlers always return empty
// collections, and strict clients reject a union type.
func dropNull(sc *jsonschema.Schema) {
	if sc == nil {
		return
	}
	if len(sc.Types) == 2 && slices.Contains(sc.Types, "null") {
		for _, t := range sc.Types {
			if t != "null" {
				sc.Type, sc.Types = t, nil
			}
		}
	}
	dropNull(sc.Items)
	dropNull(sc.AdditionalProperties)
	for _, p := range sc.Properties {
		dropNull(p)
	}
}
