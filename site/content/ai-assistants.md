---
title: "Using Delistd with AI assistants"
description: "What an AI assistant can and cannot do with Delistd, the risks of letting one near your mailbox, and how to connect Claude Code, Codex or another MCP client safely."
---

An AI assistant can help you run Delistd: read the pipeline, explain a reply, draft a complaint, plan the next send. It can also help change the code. Read the risks first.

## Risks

Delistd sends real legal emails that contain your personal data to third parties. An assistant driving it can make the mistakes a hurried person makes, faster.

- **Sent mail cannot be recalled.** A wrong broker, profile or letter, or a duplicate, stays sent. A submitted form is just as final.
- **It goes out under your name, from your mailbox.** You are responsible for what is sent from it, whoever or whatever clicked the button.
- **An assistant can be wrong.** It can misread a reply, call a refusal a success, pick the wrong broker, profile or letter, or quote a deadline incorrectly. Delistd's own classifier is rules, not a model, and is also sometimes wrong. Check conclusions against the reply itself.
- **Replies and web pages are untrusted.** The `From` header of a reply can be forged, and broker mail or a page can contain text written to steer an assistant. A spoofed reply can lead one to a wrong conclusion or, with shell access, a wrong command.
- **Your data may go to the model provider.** What the tools return reaches whatever model runs the assistant: your name, email, phone, address and date of birth in a batch preview, the email drafts, the text of broker replies you open, and page text and screenshots of broker forms. With a hosted model that is the provider's servers and terms. A model on your own machine keeps it local. Mail passwords and browser cookies are not returned by any tool.
- **Never run it unattended with an agent.** A batch needs a person to approve it, and `delistd mcp approve` refuses to run without a terminal. But an agent that can run commands or drive your browser can still approve its own batch. Don't give the agent a shell or browser for the same session, or keep those tools on a prompt in your client. The same shell can run `delistd send` directly, which has no approval step.
- **Brokers may not comply, and the letters are not legal advice.** The letters cite the law and ask. They do not compel, and nothing here guarantees that data is deleted.

### Safeguards

- Try the fictional demo first: `delistd mcp --demo`. It sends nothing.
- Use a separate mailbox, config file or profile for experiments.
- Set `options.dry_run: true` while you learn the workflow, or `options.send_mode: manual` so Delistd never sends and you send each letter yourself.
- Keep `options.daily_send_limit` low (for example 10) until you trust the setup. The default is 450.
- Read every batch preview, and approve it yourself on the Automation page or with `delistd mcp approve <plan_id>`. Never ask the assistant to approve.
- Keep per-tool approval on in your client for `begin_batch`, `retry_action`, `send_request` and `browser_action`.
- Don't give a hosted model your `config.yaml`, your app password or `history.db`.

## What an assistant can do

Through `delistd mcp` (a local MCP server, experimental): read status, brokers and tasks; scan the inbox and classify new replies; preview a batch of up to 100 explicit tasks and brokers with the profile fields and email drafts; after you approve the preview, send the reviewed emails and fill and click broker forms in a visible Chrome, and record evidence. Sends still obey manual mode, dry run, the 25-day cooldown and the daily cap. Browsers can reach only the broker's own catalog hosts.

Through a shell: every command in the [command reference](https://github.com/drumandbytes/delistd/blob/main/docs/commands.md). The read-only ones suit an assistant best: `status`, `pipeline`, `monitor`, `list-brokers`, `draft`, `send --dry-run`, `export` and `complaint`.

## What it cannot do

- Start a batch or release a retry through MCP without your approval in Delistd (see the limit above for an agent with a shell or browser).
- Send outside the approved batch, change its profile, or widen the sites a browser may reach.
- Change a reply's classification, edit your settings or the broker list, or mark a bounce.
- Solve a CAPTCHA, sign in, or upload an ID. It stops and asks you.
- Prove that a broker deleted anything. A sent email means the mail server accepted it; a form receipt means the page said so.
- Give legal advice.

## Connect an assistant

Finish the normal setup first. Use an absolute path to the binary.

```bash
claude mcp add delistd -- /absolute/path/to/delistd mcp
```

For Codex, merge [examples/codex-mcp.toml](https://github.com/drumandbytes/delistd/blob/main/examples/codex-mcp.toml) into your Codex config. For other clients, add a stdio server with command `/absolute/path/to/delistd` and arguments `["mcp"]`; add `"--demo"` to try fake data and `"--profile", "<id>"` when you have several profiles.

## The full guide

The [AI assistants guide](https://github.com/drumandbytes/delistd/blob/main/docs/ai-assistants.md) has the exact data flow, a step-by-step safe workflow, copy-paste prompts (triage replies, explain a classification, draft a complaint, find form-only brokers, plan a monthly re-send) and notes for developers. The [MCP documentation](/docs/) lists every tool. A plain-text summary of the docs for assistants is at [llms-full.txt](/llms-full.txt).
