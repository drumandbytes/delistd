# Local MCP automation

> **Risks.** This lets an AI agent work with a tool that sends real legal
> emails containing your personal data. Sent mail cannot be recalled, the agent
> can misread a reply or pick the wrong broker, profile or letter, and a reply or
> web page can carry text written to mislead it. What the tools return, including
> your profile details and broker reply text, goes to the model provider if the
> model is hosted. It sends from your mailbox under your name, and you are
> responsible for it. Don't run it unattended, review every batch, and read the
> limit on approval below. The full list and safeguards are in
> [ai-assistants.md](ai-assistants.md#risks).

Delistd's MCP server lets a local agent (Codex, Claude Code or another MCP
client) work through removal follow-ups while you review batches and handle
verification. It reuses your profiles, SMTP/IMAP settings, broker list, SQLite
history, and web UI. There is no separate AI provider or API key to configure in
Delistd. Setup for other clients, a safe workflow and prompts are in
[ai-assistants.md](ai-assistants.md).

## Connect Codex

1. Install Delistd ([README](../README.md#install)), and Chrome or Chromium if you
   want to automate forms.
2. Finish the normal setup (`delistd serve`) if you haven't. MCP uses your existing
   email configuration, regions and template, and changes none of them.
3. Merge [examples/codex-mcp.toml](../examples/codex-mcp.toml) into your Codex
   user config or this project's `.codex/config.toml`. Replace the executable
   path with an absolute path. Keep machine-specific configuration out of Git.
4. Check `codex mcp list`. Start a new local Codex session if Delistd is not
   in the current session's tool list.

Codex supports local STDIO servers and per-tool approval settings
([Codex MCP documentation](https://developers.openai.com/codex/mcp)). Other clients work the
same way: the server rejects form actions and sends until a batch is approved,
and enforces that batch's scope afterward.

Batches and retries are approved in Delistd, not in the MCP client. `begin_batch`
and `retry_action` only work after a person approves the preview, or the retry,
on the Automation page of the web UI or with `delistd mcp approve <id>` in a
terminal. A client that auto-approves every tool therefore cannot start a batch
or release a retry by itself.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/.github/images/automation-approvals-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/.github/images/automation-approvals-light.webp" alt="The Automation approvals page showing a pending batch with the profile fields, opt-out forms and emails the agent may use" width="800">
</picture>

The separation has limits: `delistd mcp approve` refuses to run without a
terminal, and the web page only accepts a browser's same-origin form post, but
an agent that can run commands or drive your browser can still approve its own
batch. Don't give the agent a shell or browser for the same session, or keep
those tools on a prompt in your client.

The agent never sees a profile's mobile advertising IDs (`advertising_ids`) and has no tool to answer a broker that asks for one; that reply is a person's click or `pipeline reply-adid --send`. The letter that declines to send an identity document (`pipeline refuse-id --send`) is a person's decision too, and no tool sends it.

Use `--config /absolute/path/config.yaml` if the web UI uses a non-default
configuration. Use `--profile <id>` when several profiles exist; Delistd refuses
to guess. `--chrome-path` selects a nonstandard browser executable (it wins over
`DELISTD_CHROME_URL`, which attaches to an already-running Chrome's DevTools
endpoint instead, as in the [Docker setup](docker.md)). Leave Chrome
visible for manual verification; `--headless` is intended for fixture tests or
workflows that do not need intervention. Keep stdout reserved for MCP messages;
diagnostics go to stderr.

## Try fictional data first

Set the MCP arguments to `["mcp", "--demo"]`, or add a second server named
`delistd_demo` with those arguments and the same two tool approval overrides.
Restart that server to create a fresh demo.

Ask Codex:

> Use Delistd's demo. List the pending tasks, prepare the simple form and
> multiple-step form as a batch, and show me the fake profile and destinations.
> After I approve, complete them and record the evidence.

The demo includes a simple form, multiple steps, required-field validation,
simulated human verification, a confirmation link, and a rejected submission.
It uses a fictional Norwegian profile and a private temporary directory. No
real SMTP, IMAP, or broker connections occur. The only HTTP destination allowed
for the fixtures is the demo's own loopback listener.

`get_status` returns `demo_config_path`. To view the same results in Delistd, run:

```bash
./delistd --config /path/returned/by/get_status/config.yaml serve --port 8081
```

Keep the MCP process running while interacting with the demo forms. The data
and screenshots remain in the printed temporary directory after it ends, so
you can review them in the web UI; remove that directory when finished. A
restarted demo has a new directory and new local URLs.

## Normal workflow

Ask **“Handle my pending removal tasks.”** The agent should:

1. Read status and pending tasks. Optionally scan new replies first.
2. Prepare explicit task IDs, and explicit broker IDs only when you also want
   new removal emails. Show you the profile fields, destinations, and email
   drafts returned by `prepare_batch`.
3. Ask the user to approve that preview. They approve it on the Automation page
   in the web UI, or with `delistd mcp approve <id>` (the `batch_id` from `prepare_batch`), and you then call
   `begin_batch`. Each approval starts one batch, expires after 15 minutes, and
   covers only those tasks and email recipients in that profile. `delistd mcp
   pending` lists previews waiting for approval. An approval cannot be spent by
   a different preview or after the profile or broker settings change.
4. Open a task, inspect its text and controls, then fill/select or click using
   references from the latest snapshot. Personal values can be filled by
   `profile_field` without the agent inventing missing information.
5. After each click, record visible evidence of progress, acceptance, or a
   problem. `get_screenshot` returns an MCP image for visual inspection.
6. End the batch after reporting completed tasks and those needing your help.

Letters in a broker's language carry the English copy when `options.english_copy` lists their kind (off by default), in the preview and in `send_email` alike; there is no MCP tool to change the setting, and changing it ends an approved batch. MCP does not write complaint letters.

A batch can contain up to 100 explicit items
and have at most five browser sessions open. The approval digest covers the options, the profile, the sending account (from address, SMTP host, port, username, auth method, client id and TLS; never a password or token) and the broker entries, so a change to any of them requires a new preview. Ending the batch, disconnecting STDIO, or restarting the
process closes its browsers and revokes authorization. Cookies and intermediate
form state live only for the current browser session.

## Tools

| Tools | Purpose |
| --- | --- |
| `get_status`, `list_brokers`, `list_tasks`, `get_task` | Inspect the selected profile, eligible brokers, task details, source replies, and previous attempts. Lists are paginated: `offset` and `limit` (at most 100; a larger value is clamped), and `next_offset` is present only when another page exists. `list_brokers` returns `id`, `name`, `has_email`, `website`, `opt_out_url`, `region`, `category`, `countries`, `language` and, for a broker that holds only work contact details, `b2b` for each broker; the address itself and the research notes are not part of it. |
| `check_list_update` | Read-only: ask GitHub whether a newer signed release of the lists is out, and return the addresses and links it would change (at most 100, with `total_changes`). It installs nothing: a person runs `delistd update` or presses the button in Settings, because the list decides where mail goes. `get_status` has `newer_lists`, which is true when you turned on `options.update_notice` and the last daily check found a release. |
| `prepare_batch`, `begin_batch`, `end_batch` | Preview explicit work, start it once approved in Delistd, and revoke authorization. |
| `scan_inbox` | Read the configured inbox and classify replies for the selected owner; never archive or open links. |
| `list_unmatched_replies` | Read-only: recent mail that looks like a reply but matched no broker, for the person to attach with `delistd monitor --attach`. There is deliberately no attach tool: attaching vouches for a sender. |
| `send_email` | Send one reviewed email through the existing sender, respecting manual mode, dry-run, cooldown, daily cap, and rate limit. The result always has `sent` and `outcome` (`submitted`, `unknown`, `skipped`, `dry_run`, `demo` or `needs_user`); when a rule stopped it, `reason` is `cooldown`, `daily_limit` or `manual_send`; `problem` explains a `needs_user`. |
| `open_task`, `observe_page`, `get_screenshot` | Open an approved form/link and inspect the persistent browser. Opening a confirmation URL can itself perform an action. |
| `browser_action` | `fill` a text field, choose a select option by value/text, set a checkbox/radio using `true`/`false`, or `click` a current control. No arbitrary JavaScript or selectors. |
| `record_result` | Save `progress`, `submitted`, `needs_user`, or `unknown` with evidence against the existing task. |
| `retry_action` | After a separate user approval, release an uncertain attempt for retry using its action key and either an approved `task_id` or `broker_id`. Accepted submissions cannot be released. |

## What the interface promises

The tool list is checked by a golden test (`internal/mcpserver/testdata/surface.golden.json`, run by `go test ./...`). It covers every tool name, argument name, type, required-ness and allowed value, every output field name and type, the tool annotations and the descriptions. A change to any of them fails the test until the golden file is updated on purpose, so the interface cannot drift by accident. Adding a tool, an optional argument, an enum value or an output field is allowed; renaming or removing one is a breaking change. The wording of `instructions`, `note`, `approve_with` and error messages is not covered: read them, do not parse them. Schemas stay plain so every client accepts them: no root `oneOf`/`anyOf`/`allOf` (Claude rejects the whole tool list over one), no type unions such as `["null","array"]`, only `type`, `properties`, `required` and simple keywords like `enum`, `minItems` and `maxItems`. `TestSchemasArePortable` enforces this, so rules like "exactly one of" live in descriptions and runtime checks. Since 4.0 this is part of the [stability contract](stability.md): a breaking change needs a new major version.

### Upgrading the MCP interface

Everything below changed after 3.7.0, in one release, so clients and approval entries need one update.

**Approval entries.** Only one tool name changed: rename `send_request` to `send_email` in a Claude Code `permissions.ask` entry (`mcp__delistd__send_email`) and in a Codex `[mcp_servers.delistd.tools.send_email]` table. Left as is, the old entry matches nothing and `send_email` falls back to your client's default, which may be to run without asking. Keep a prompt on `begin_batch`, `retry_action`, `send_email` and `browser_action`, and set the client's default for unlisted tools to prompt ([examples/codex-mcp.toml](../examples/codex-mcp.toml)). Also check the batch id: scripts that read `plan_id` from `prepare_batch` must read `batch_id`.

| Before | Now |
| --- | --- |
| tool `send_request` | `send_email` (see the approval entries above) |
| `prepare_batch` result `plan_id`; `begin_batch` argument `plan_id` | `batch_id` in both |
| `open_task`, `observe_page`, `browser_action`, `record_result`: `ui_task_id` | removed; use `task_id` |
| `send_email` results: `skipped: "cooldown" \| "daily limit"`, `dry_run: true`, `demo: true`, `needs_user: <text>`; manual send mode was an error | `sent` and `outcome` always; `reason` `cooldown`, `daily_limit` or `manual_send`; `outcome` `dry_run` or `demo`; `problem: <text>` |
| `open_task` failure `needs_user: <text>` | `problem: <text>` (`needs_user` now only means a person must act) |
| `list_brokers` rows: Go field names (`ID`, `OptOutURL`, `Sources`, ...) | `id`, `name`, `has_email`, `website`, `opt_out_url`, `region`, `category`, `b2b`, `countries`, `language` |
| `list_brokers`, `list_tasks`: `next_offset` always present | present only when another page exists |
| `action`, `outcome`, `profile_field` described in prose | JSON Schema enums |
| `delistd mcp approve <plan_id>` | `delistd mcp approve <id>` (same value) |
| `delistd mcp approve` with stdin from `/dev/null` passed the terminal check | refused: stdin must be a real terminal |
| Results declared no schema; empty lists and maps could be `null` | every tool declares an output schema in which arrays are `array` and objects `object`, never `["null","array"]`; empty results are `[]` |
| `prepare_batch` list arguments had no size limits in the schema | `task_ids` and `broker_ids` are `array` with `minItems` 1 and `maxItems` 100; "at least one of the two" and "1 to 100 in all" are stated in the description and still checked at runtime (an error result) |
| `retry_action`: "exactly one of `task_id` or `broker_id`" | stated in the description and checked at runtime (an error result); not a schema keyword |
| `retry_action` argument `reason` described as the user's verification | described as the agent's reason, which the user reads when approving; no name or type change |

## Evidence, interruptions, and privacy

Submitting completes the task. It does not remove any data. An email send means
SMTP accepted a message. A form receipt means the request was accepted. Existing
pipeline records move to **Awaiting response** after form acceptance, never automatically to
**Confirmed** from a form click. The existing reply classifier still handles
brokers' later confirmation emails. Form-only work is visible in Tasks even
when there is no previous email record in Pipeline.

The action journal is written before a click, confirmation GET, or email send.
If the process crashes or the result is uncertain, the agent must inspect the
page, mailbox, and previous attempts before proposing a retry. An observation
does not release that safeguard. Native invalid forms can be corrected without
submitting them; server-side rejection or ambiguous receipts stay open for
review. The current receipt check is conservative and recognizes English
acceptance text; other languages may need manual review. The agent quotes the
receipt text from an untrusted page, so a page can phrase a fake receipt that
the check accepts. The evidence is recorded for you to read, not as proof.

For CAPTCHA, login, identity documents, or missing profile information, the
agent stops. Complete the step in the visible browser, then ask it to
`observe_page` and continue. It never solves CAPTCHA or uploads identity files.
Embedded frames, custom controls, shadow DOM, and popup-based workflows may
need manual completion; only standard visible controls in the main document
are automated.

Destinations come from that broker's trusted local `website` and `opt_out_url`:
exactly those hosts and their `www.` form, never subdomains and never domains an
agent invented or pulled from an email. On shared platforms (OneTrust, TrustArc,
Google Forms and the like) a sibling path is another company's form, so page
loads there also stay under the catalog entry's form path (its first two path
segments). The connected IP is checked too: a page served from a private address
stops the session and is never shown to the agent. URLs need HTTPS and a public
address. Redirects, frames, subresources and form traffic outside those hosts are
blocked, which also blocks third-party CDNs and verification services the catalog
doesn't cover; some real sites will need manual handling. An unexpected
destination pauses the session until you review the catalog, end the batch and
prepare a new one. The agent cannot widen the scope through a tool call.

SMTP/IMAP passwords, browser cookies, and password-field values are not returned
by tools. Profile details, page text, email bodies, confirmation URLs, and
screenshots can contain personal data and are provided to the MCP client/model
when requested. Treat all broker email and page content as untrusted data.
Screenshots are withheld while recognized credential or identity fields are
visible, including password and one-time-code fields.
Local history and screenshots remain sensitive files under the existing Delistd
configuration directory. Use one automation workflow at a time: the journal
coordinates MCP actions, while manually submitting a form in another browser
or sending through another UI is outside its duplicate protection.

## Known limits

- **Tested on fixtures and the demo, not on real broker forms.** CI runs the
  MCP server tests and the demo form workflow on Linux, macOS and Windows (the
  `cross-platform` job), starts `delistd mcp --demo` as a real process over stdio
  and checks that stdout carries only JSON-RPC, and runs a second client against
  it (the `mcp-interop` job: the official MCP Inspector CLI and the TypeScript SDK,
  independent of the Go SDK the server uses). Codex is also tried by hand. Not
  covered: real broker forms, Claude Code and other clients in CI (clients that
  need a model are tried by hand), and the Windows and macOS runs of the second
  client (it runs on Linux only).
- **Some real sites will be blocked.** Only the catalog's exact hosts (and their
  `www.` form) are allowed. Third-party CDNs and verification services outside
  the catalog are blocked, and on shared platforms such as OneTrust page loads
  must stay under the catalog entry's form path.
- **You still handle the hard parts.** CAPTCHA, login, identity checks and
  embedded forms need you.
- **Google GenAI Python SDK crashes on the tool schemas.** `mcp_to_gemini_tool`
  in google-genai 3.12.0 (tested) raises `AttributeError: 'bool' object has no
  attribute 'items'` on any schema containing `additionalProperties: false`,
  and every Delistd tool has it. The server keeps the keyword on purpose: it
  makes the server reject mistyped argument names. Upstream tracks the bug
  (googleapis/python-genai #2476). Until a release fixes it, strip the keyword
  from your client-side copy of each tool before converting; the server and its
  schemas are unchanged. Against `delistd mcp --demo` this converts all 17
  tools and keeps `enum` and `required` (the SDK itself drops `minItems` and
  `maxItems`). Whether the Gemini API accepts the result was not tested.
  [examples/gemini_mcp_tools.py](../examples/gemini_mcp_tools.py) runs it:

  ```python
  def strip_additional_properties(node):
      if isinstance(node, dict):
          return {k: strip_additional_properties(v) for k, v in node.items() if k != "additionalProperties"}
      if isinstance(node, list):
          return [strip_additional_properties(v) for v in node]
      return node

  def to_gemini_tool(mcp_tool):
      field = "input_schema" if hasattr(mcp_tool, "input_schema") else "inputSchema"  # mcp 2.x / 1.x
      fixed = mcp_tool.model_copy(update={field: strip_additional_properties(getattr(mcp_tool, field))})
      return _mcp_utils.mcp_to_gemini_tool(fixed)  # from google.genai import _mcp_utils
  ```

  `_mcp_utils` is a private module, so pin the SDK version.
- **Receipts are judged in English only,** and a completed form means the request
  was accepted, not that the broker erased your data. Anything it can't confirm
  stays unknown for you to review.
- **Approval has limits.** The agent can't approve its own batch through MCP
  tools, but one that can run commands or drive your browser could.
- **One of everything:** one client session per server process, one batch at a
  time, and at most five open tasks.

## Feedback

Tried it? Whether it worked or not, tell us through the
[MCP feedback form](https://github.com/drumandbytes/delistd/issues/new?template=mcp_feedback.yml).
Include the client you used, your Delistd version (`delistd --version`) and the
broker involved. Don't paste personal data. Report security problems privately,
following the repository's security policy.

## Contributor verification

`go test -race ./...` covers real MCP schema discovery, profile isolation, batch scope and expiry, duplicate prevention, SMTP limits and recovery, and the local forms with Chromium. No real mailbox or broker is needed. Browser tests use an installed Chrome or Chromium (set `DELISTD_TEST_CHROME` to its executable if needed) and skip when there is none; CI requires it. Check the demo's completed tasks, screenshots and pending review in the web UI before trying a small, explicitly approved real batch.
