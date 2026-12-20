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
// docs/mcp.md. Additions are allowed; renames, removals and re-typing are not,
// once the surface is promoted from experimental.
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
	o, err = s.send(ctx, sendInput{id, "one"})
	check("send_email", o, err)
}
