// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package main

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

const reexecEnv = "DELISTD_TEST_REEXEC"

// The test binary doubles as the delistd binary: a subprocess started with
// reexecEnv set runs main() instead of the tests.
func TestMain(m *testing.M) {
	if os.Getenv(reexecEnv) == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// Real stdio, real process: stdout must carry JSON-RPC and nothing else (a
// stray log line breaks every client), and tools/list must equal the golden file.
func TestMCPStdioProcess(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	cmd := exec.Command(exe, "mcp", "--demo", "--headless") //nolint:gosec // our own test binary
	cmd.Env = append(os.Environ(), reexecEnv+"=1", "HOME="+home, "USERPROFILE="+home)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })

	lines := make(chan string)
	go func() {
		sc := bufio.NewScanner(stdout)
		sc.Buffer(nil, 16<<20)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()

	rpc := func(id int, method string, params any) map[string]any {
		t.Helper()
		req, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
		if _, err := stdin.Write(append(req, '\n')); err != nil {
			t.Fatal(err)
		}
		for {
			select {
			case line, ok := <-lines:
				if !ok {
					t.Fatalf("server closed stdout before answering %s", method)
				}
				var msg map[string]any
				if err := json.Unmarshal([]byte(line), &msg); err != nil || msg["jsonrpc"] != "2.0" {
					t.Fatalf("stdout carries something that is not JSON-RPC: %q", line)
				}
				if got, _ := msg["id"].(float64); msg["method"] == nil && int(got) == id {
					if msg["error"] != nil {
						t.Fatalf("%s: %v", method, msg["error"])
					}
					return msg["result"].(map[string]any)
				}
			case <-time.After(30 * time.Second):
				t.Fatalf("no answer to %s within 30s", method)
			}
		}
	}

	init := rpc(1, "initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "stdio-test", "version": "1"}})
	if name := init["serverInfo"].(map[string]any)["name"]; name != "delistd" {
		t.Errorf("serverInfo.name = %v", name)
	}
	if _, err := stdin.Write([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n")); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile("../../internal/mcpserver/testdata/surface.golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var want any
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	tools := rpc(2, "tools/list", map[string]any{})["tools"].([]any)
	sortByName(tools)
	sortByName(want.([]any))
	if !reflect.DeepEqual(tools, want) {
		t.Errorf("tools/list over stdio differs from internal/mcpserver/testdata/surface.golden.json")
	}

	call := rpc(3, "tools/call", map[string]any{"name": "get_status", "arguments": map[string]any{}})
	if call["isError"] == true {
		t.Fatalf("get_status failed: %v", call)
	}
	if demo, _ := call["structuredContent"].(map[string]any)["demo"].(bool); !demo {
		t.Errorf("get_status did not report demo mode: %v", call["structuredContent"])
	}

	// end of input is the clean shutdown path on every OS
	_ = stdin.Close()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		_ = err
	case <-time.After(15 * time.Second):
		t.Error("server did not exit after stdin closed")
	}
}

func sortByName(ts []any) {
	name := func(v any) string { s, _ := v.(map[string]any)["name"].(string); return s }
	slices.SortFunc(ts, func(a, b any) int { return strings.Compare(name(a), name(b)) })
}
