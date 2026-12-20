// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT
// Second-client check of `delistd mcp --demo` (fake data, no network beyond
// loopback). usage: node smoke.mjs <delistd-binary>
// Inspector CLI: one fresh server per call, so it covers the stateless calls.
// The TypeScript SDK client holds one session, for the approval gate.
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";
import assert from "node:assert/strict";
import { Client } from "@modelcontextprotocol/client";
import { StdioClientTransport } from "@modelcontextprotocol/client/stdio";

const here = dirname(fileURLToPath(import.meta.url));
const bin = process.argv[2];
assert.ok(bin, "usage: node smoke.mjs <delistd-binary>");
const golden = JSON.parse(readFileSync(join(here, "../../internal/mcpserver/testdata/surface.golden.json"), "utf8"));
const TIMEOUT = 60_000;

// Nothing may touch a real home or catalog.
const home = mkdtempSync(join(tmpdir(), "mcp-interop-"));
const env = { ...process.env, HOME: home, USERPROFILE: home, MCP_CATALOG_PATH: join(home, "catalog.json"), NO_COLOR: "1" };
const server = [bin, "mcp", "--demo", "--headless"];

function cli(...extra) {
  const r = spawnSync(join(here, "node_modules/.bin/inspector"), ["--cli", ...(extra.includes("tools/list") ? ["--strict"] : []), ...server, ...extra], { env, encoding: "utf8", timeout: TIMEOUT, killSignal: "SIGKILL" });
  if (r.error) throw r.error;
  // --strict prints each schema lint finding as "Warning|Error: tool "x"", then "Path:" and "Issue:"
  const findings = [...r.stderr.matchAll(/^(Warning|Error): tool "(.+)"\n  Path: (.+)\n  Issue: (.+)$/gm)].map((m) => `${m[1]} ${m[2]} ${m[3]}: ${m[4]}`);
  return { ...r, findings };
}
const call = (name, ...args) => cli("--method", "tools/call", "--tool-name", name, ...args.flatMap((a) => ["--tool-arg", a]));
const payload = (r) => JSON.parse(JSON.parse(r.stdout).content[0].text);
const byName = (a, b) => (a.name < b.name ? -1 : 1);
let n = 0;
const step = (s) => console.log(`${++n}. ${s}`);

step("tools/list matches the golden names and input schemas");
const list = cli("--method", "tools/list");
assert.equal(list.status, 0, list.stderr);
// Inspector's schema lint must be clean: errors always fail, and so do warnings
// (today they are all nullable-array portability issues, fixed in mcpserver.portable).
console.log(`  inspector schema findings: ${list.findings.length}`);
for (const f of list.findings) console.log(`  ${f}`);
assert.deepEqual(list.findings, [], "Inspector schema lint is not clean");
const got = JSON.parse(list.stdout).tools.sort(byName);
const want = [...golden].sort(byName);
assert.deepEqual(got.map((t) => t.name), want.map((t) => t.name));
for (let i = 0; i < want.length; i++) assert.deepEqual(got[i].inputSchema, want[i].inputSchema, `inputSchema of ${want[i].name}`);

step("get_status succeeds and says demo");
const st = call("get_status");
assert.equal(st.status, 0, st.stdout + st.stderr);
assert.equal(payload(st).demo, true);

step("list_tasks returns the 5 demo tasks");
const lt = call("list_tasks");
assert.equal(lt.status, 0, lt.stdout + lt.stderr);
const tasks = payload(lt).tasks;
assert.equal(tasks.length, 5);

step("prepare_batch previews and asks for approval");
const ids = tasks.map((t) => t.id).sort().slice(0, 2);
const pb = call("prepare_batch", `task_ids=${JSON.stringify(ids)}`);
assert.equal(pb.status, 0, pb.stdout + pb.stderr);
assert.equal(payload(pb).requires_user_approval, true);

step("one session: begin_batch and open_task fail without approval");
const client = new Client({ name: "delistd-interop", version: "1" });
const transport = new StdioClientTransport({ command: server[0], args: server.slice(1), env, stderr: "ignore" });
const opts = { timeout: TIMEOUT };
try {
  await client.connect(transport, opts);
  const text = (r) => JSON.parse(r.content[0].text);
  const batch = text(await client.callTool({ name: "prepare_batch", arguments: { task_ids: ids } }, opts));
  const begin = await client.callTool({ name: "begin_batch", arguments: { batch_id: batch.batch_id } }, opts);
assert.equal(begin.isError, true, "begin_batch must refuse an unapproved batch");
  console.log("  begin:", begin.content[0].text);
  const open = await client.callTool({ name: "open_task", arguments: { batch_id: batch.batch_id, task_id: ids[0] } }, opts);
assert.equal(open.isError, true, "open_task must refuse an unapproved batch");
  console.log("  open:", open.content[0].text);
  const tl = (await client.listTools(undefined, opts)).tools.sort(byName);
  assert.deepEqual(tl.map((t) => t.name), want.map((t) => t.name));
} finally {
  await client.close();
}
console.log("ok");
