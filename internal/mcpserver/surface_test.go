// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/drumandbytes/delistd/internal/browser"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var updateSurface = flag.Bool("update-surface", false, "rewrite testdata/surface.golden.json from the current tools/list")

const surfaceGolden = "testdata/surface.golden.json"

// TestSurfaceGolden pins what tools/list advertises: tool names, descriptions,
// annotations, input schemas and output schemas. Clients key approval prompts
// and parsing on these, so a change must be deliberate.
//
// To change the interface on purpose: edit the code, run
//
//	go test ./internal/mcpserver -run TestSurfaceGolden -update-surface
//
// review the diff of testdata/surface.golden.json, and describe the change
// (a rename or removed field is breaking for clients) in the commit body and in
// docs/mcp.md. The surface is stable (docs/stability.md):
// additions are allowed; renames, removals and re-typing need a major version.
func TestSurfaceGolden(t *testing.T) {
	s := testService(t)
	ctx := context.Background()
	a, b := mcp.NewInMemoryTransports()
	ss, err := s.MCP.Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ss.Close() }()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cs.Close() }()
	list, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	type tool struct {
		Name         string               `json:"name"`
		Description  string               `json:"description"`
		Annotations  *mcp.ToolAnnotations `json:"annotations"`
		InputSchema  any                  `json:"inputSchema"`
		OutputSchema any                  `json:"outputSchema"`
	}
	tools := []tool{}
	for _, x := range list.Tools {
		tools = append(tools, tool{x.Name, x.Description, x.Annotations, x.InputSchema, x.OutputSchema})
	}
	slices.SortFunc(tools, func(x, y tool) int { return strings.Compare(x.Name, y.Name) })
	var got bytes.Buffer
	enc := json.NewEncoder(&got)
	enc.SetIndent("", "  ")
	if err := enc.Encode(tools); err != nil {
		t.Fatal(err)
	}
	if *updateSurface {
		if err := os.MkdirAll("testdata", 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(surfaceGolden, got.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(surfaceGolden)
	if err != nil {
		t.Fatalf("%v (create it with -update-surface)", err)
	}
	if !bytes.Equal(got.Bytes(), want) {
		t.Errorf("the MCP tool surface changed (tool, argument or result field names, types, enums, annotations or descriptions).\n"+
			"If that is intended, run: go test ./internal/mcpserver -run TestSurfaceGolden -update-surface\n"+
			"then review the diff of %s and note the change in the commit body and docs/mcp.md.\n"+
			"first difference near byte %d", surfaceGolden, firstDiff(got.Bytes(), want))
	}
}

func firstDiff(a, b []byte) int {
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			return i
		}
	}
	return min(len(a), len(b))
}

// Every tool's result must match its declared output schema. Over the wire the
// SDK enforces this on each call; this checks the result shapes directly,
// including the soft-failure ones a transport test does not reach.
func TestResultsMatchOutputSchemas(t *testing.T) {
	s := testService(t)
	ctx := context.Background()
	check := func(tool string, out map[string]any, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", tool, err)
		}
		delete(out, "_image")
		raw, _ := json.Marshal(out)
		var v any
		_ = json.Unmarshal(raw, &v)
		resolved, rerr := outputSchema(tool, outputTypes[tool]).Resolve(&jsonschema.ResolveOptions{})
		if rerr != nil {
			t.Fatal(rerr)
		}
		if verr := resolved.Validate(v); verr != nil {
			t.Errorf("%s result %s does not match its output schema: %v", tool, raw, verr)
		}
	}
	o, err := s.status(ctx, emptyInput{})
	check("get_status", o, err)
	o, err = s.listBrokers(ctx, listInput{Limit: 1})
	check("list_brokers", o, err)
	o, err = s.listTasks(ctx, listInput{})
	check("list_tasks", o, err)
	o, err = s.getTask(ctx, taskInput{TaskID: "broker:one"})
	check("get_task", o, err)
	o, err = s.prepare(ctx, prepareInput{TaskIDs: []string{"broker:one"}, BrokerIDs: []string{"one"}})
	check("prepare_batch", o, err)
	s.endBatch()

	id := beginTestBatch(t, s, prepareInput{BrokerIDs: []string{"one"}})
	o, err = s.send(ctx, sendInput{id, "one"}) // manual send mode
	check("send_email", o, err)
	o, err = s.retryApproval("alice", "send:one", retryInput{ActionKey: "k", Reason: "reason long enough"})
	check("retry_action", o, err)
	o, err = s.end(ctx, batchInput{id})
	check("end_batch", o, err)
	s.demo = &demoState{}
	preview, err := s.prepare(ctx, prepareInput{BrokerIDs: []string{"one"}})
	if err != nil {
		t.Fatal(err)
	}
	id = preview["batch_id"].(string)
	approveTestPlan(t, s, id)
	o, err = s.begin(ctx, beginInput{id})
	check("begin_batch", o, err)
	o, err = s.scan(ctx, emptyInput{})
	check("scan_inbox", o, err)
	o, err = s.listUnmatched(ctx, emptyInput{})
	check("list_unmatched_replies", o, err)
	o, err = s.checkListUpdate(ctx, emptyInput{})
	check("check_list_update", o, err)
	o, err = s.send(ctx, sendInput{id, "one"})
	check("send_email", o, err)
}

func resolveSchema(t *testing.T, raw any) *jsonschema.Resolved {
	t.Helper()
	b, _ := json.Marshal(raw)
	var sc jsonschema.Schema
	if err := json.Unmarshal(b, &sc); err != nil {
		t.Fatal(err)
	}
	r, err := sc.Resolve(&jsonschema.ResolveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// Sample arguments are checked against each tool's advertised input schema, as
// a strict client (MCP Inspector, an IDE) would before calling; bad ones must fail.
func TestInputSchemasAcceptSamples(t *testing.T) {
	s := testService(t)
	ctx := context.Background()
	a, b := mcp.NewInMemoryTransports()
	ss, err := s.MCP.Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ss.Close() }()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cs.Close() }()
	list, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	ids := func(n int) []any {
		out := make([]any, n)
		for i := range out {
			out[i] = "x"
		}
		return out
	}
	type m = map[string]any
	good := map[string][]m{
		"get_status": {{}}, "list_brokers": {{}, {"offset": 0, "limit": 10}}, "list_tasks": {{}}, "get_task": {{"task_id": "t"}},
		"prepare_batch": {{"task_ids": ids(1)}, {"broker_ids": ids(100)}, {"task_ids": ids(1), "broker_ids": ids(1)}},
		"begin_batch":   {{"batch_id": "b"}}, "end_batch": {{"batch_id": "b"}}, "scan_inbox": {{}}, "list_unmatched_replies": {{}}, "check_list_update": {{}},
		"send_email": {{"batch_id": "b", "broker_id": "x"}}, "open_task": {{"batch_id": "b", "task_id": "t"}},
		"observe_page": {{"batch_id": "b", "task_id": "t"}}, "get_screenshot": {{"batch_id": "b", "task_id": "t"}},
		"browser_action": {{"batch_id": "b", "task_id": "t", "snapshot_id": "s", "ref": "r", "action": "fill", "profile_field": "email"}},
		"record_result":  {{"batch_id": "b", "task_id": "t", "snapshot_id": "s", "outcome": "submitted", "evidence": "e"}},
		"retry_action": {
			{"batch_id": "b", "task_id": "t", "action_key": "k", "reason": "r"},
			{"batch_id": "b", "broker_id": "x", "action_key": "k", "reason": "r", "approval_id": "a"},
		},
	}
	bad := map[string][]m{
		"prepare_batch": {{}, {"task_ids": []any{}}, {"broker_ids": ids(101)}, {"task_ids": ids(60), "broker_ids": ids(60)}},
		"retry_action": {
			{"batch_id": "b", "action_key": "k", "reason": "a reason long enough"},
			{"batch_id": "b", "task_id": "t", "broker_id": "x", "action_key": "k", "reason": "a reason long enough"},
		},
		"browser_action": {{"batch_id": "b", "task_id": "t", "snapshot_id": "s", "ref": "r", "action": "type"}},
	}
	for _, tool := range list.Tools {
		in := resolveSchema(t, tool.InputSchema)
		if len(good[tool.Name]) == 0 {
			t.Errorf("no sample arguments for %s", tool.Name)
		}
		for _, args := range good[tool.Name] {
			if err := in.Validate(args); err != nil {
				t.Errorf("%s rejects valid arguments %v: %v", tool.Name, args, err)
			}
		}
		// the schema carries no combinators, so bad combinations are refused by
		// the schema's plain keywords or by the handler; either way, an error
		for _, args := range bad[tool.Name] {
			res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: tool.Name, Arguments: args})
			if err == nil && !res.IsError {
				t.Errorf("%s accepted invalid arguments %v", tool.Name, args)
			}
		}
	}
}

// No advertised schema may use a ["null", X] union: handlers return empty
// collections, and strict clients reject the union.
func TestOutputSchemasHaveNoNullUnions(t *testing.T) {
	for tool, typ := range outputTypes {
		raw, _ := json.Marshal(outputSchema(tool, typ))
		if bytes.Contains(raw, []byte(`"null"`)) {
			t.Errorf("%s output schema contains a null type: %s", tool, raw)
		}
	}
}

// A page snapshot with nil controls (and the empty lists elsewhere) must come
// out as [], which the array-only schema requires.
func TestNilPrefersEmptyArrays(t *testing.T) {
	tp := &taskPage{task: Task{ID: "t"}, page: &browser.Snapshot{ID: "s"}}
	raw, _ := json.Marshal(pageOutput(tp))
	var v any
	_ = json.Unmarshal(raw, &v)
	r, err := outputSchema("open_task", outputTypes["open_task"]).Resolve(&jsonschema.ResolveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Validate(v); err != nil {
		t.Errorf("nil controls: %v (%s)", err, raw)
	}
}

// Claude rejects a root oneOf/anyOf/allOf (HTTP 400 for the whole request), OpenAI
// strict and Gemini reject a root anyOf, and Gemini dislikes type unions. Keep
// every schema to plain keywords so every client accepts every tool.
func TestSchemasArePortable(t *testing.T) {
	s := testService(t)
	ctx := context.Background()
	a, b := mcp.NewInMemoryTransports()
	ss, err := s.MCP.Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ss.Close() }()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cs.Close() }()
	list, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	rootOK := map[string]bool{"type": true, "properties": true, "required": true, "description": true, "additionalProperties": true, "$schema": true, "title": true}
	var walk func(tool, where string, v any)
	walk = func(tool, where string, v any) {
		switch x := v.(type) {
		case map[string]any:
			for k, c := range x {
				if k == "anyOf" || k == "oneOf" || k == "allOf" || k == "not" {
					t.Errorf("%s %s uses %s", tool, where, k)
				}
				if k == "type" {
					if _, isList := c.([]any); isList {
						t.Errorf("%s %s has a type array %v", tool, where, c)
					}
				}
				walk(tool, where+"."+k, c)
			}
		case []any:
			for _, c := range x {
				walk(tool, where, c)
			}
		}
	}
	for _, tool := range list.Tools {
		for name, sc := range map[string]any{"inputSchema": tool.InputSchema, "outputSchema": tool.OutputSchema} {
			raw, _ := json.Marshal(sc)
			var v map[string]any
			if err := json.Unmarshal(raw, &v); err != nil {
				t.Fatal(err)
			}
			for k := range v {
				if !rootOK[k] {
					t.Errorf("%s %s has root key %q", tool.Name, name, k)
				}
			}
			if v["type"] != "object" {
				t.Errorf("%s %s root type is %v, want object", tool.Name, name, v["type"])
			}
			walk(tool.Name, name, v)
		}
	}
}
