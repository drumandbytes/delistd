# Web UI and CLI parity

Everything a person needs should be doable from either surface. What each surface can do, and what is deliberately one-sided.

## Both

The web UI is available in 35 languages (footer picker, else the browser's language). The CLI's own output is English only; that is deliberate, not a gap. Removal letters and complaint letters follow the broker's and the authority's language on both surfaces, and a profile in one of the 20 local-law countries (see [templates.md](templates.md)) gets its own law's letter on both (the CLI prints a notice, the web UI shows a dismissible banner). `options.english_copy` (translated letters also carry the English text) is one setting on both: `delistd config set options.english_copy ...` and three Settings checkboxes. It applies to `draft`, the web previews and downloads, `send`, the MCP tools and `complaint` alike.

| Task | CLI | Web UI |
|---|---|---|
| First-time setup | `init` | Setup wizard |
| Profiles (add, edit, delete) | `profile add\|edit\|remove`, a flag for every field and for the profile's own mail account | Settings, Profiles |
| Country (stored as ISO code) | prompts accept a name or code | dropdown |
| Account deletion checklist, with "I have it" / "deleted" marks per profile, for any country | `social` (`--mark`, `--mine`, `--country`) | Accounts tab (country picker, "Checked ... from ..." line) |
| Check whether a broker you contacted still lists you: a search link opened in your own browser, then your own mark (listed, not found, unsure) | `listed`, `listed mark <broker> --listed\|--not-found\|--unsure` | Brokers page, "Check if listed" (not built yet) |
| Account deletion email for services that take requests by email (opt-in), with replies matched in a scan | `social <name> --email [--send]` | Accounts tab, "Write the deletion email" |
| Browse brokers, with country scope | `brokers list` (hides out-of-scope for `--profile`; `--all-countries`) | Brokers (badges, "N hidden", "Include other countries") |
| First-send step | prints a notice, never asks, so unattended runs keep working | every bulk send goes through the review page (`/send`); a profile's first send must, before a single Send or automation works |
| Send removal requests | `send` (`--dry-run`, `--ignore-daily-limit`, `--broker`, `--exclude`, `--status`, `--resend`, `--manual`) | Send on a broker's row; the review page (`/send`) for more than one, with the same filters, counts, letter and daily-limit checkbox; a broker named by id is sent to even outside the profile's country |
| Hand-send requests, one or many | `draft`, `mark-sent` (broker ids, `--region`, `--category`, `--dry-run`) | per-broker email page and Mark sent in either send mode; Mark all shown as sent (with a preview); drafts download follows the filter |
| Mark a bounce, with a note | `bounces mark [--note]` | Mark bounced (asks for a note) |
| Add brokers | `brokers add` | Add broker |
| Check for and apply broker list updates | `update --check`, `--force` | Settings, Broker List: Check, Update, and Apply anyway after a refusal |
| See which addresses and links an update changes | `update --check`, `update` | Settings, Broker List, after Check and Update |
| Notice when newer lists are out (off by default) | `config set options.update_notice true`; printed by `send`, `pipeline`, `brokers list` and `auto` | Settings, "Tell me when new lists are out"; asked once on Home, then shown there |
| Read replies | `monitor [--days]` | Inbox scan and rescan, with a days field |
| Attach an unmatched reply to a broker | `monitor --unmatched`, `monitor --attach <message-id> --broker <id>` | To do, Inbox tools, Unmatched replies lists them; File under this broker attaches one after you type the broker's name. MCP can list them (`list_unmatched_replies`) but never attach: attaching vouches for a sender |
| Where the requests stand | `pipeline` | Home; Brokers, Requests |
| What needs you: forms, confirmation links, tasks, replies to review | `pipeline tasks`, `pipeline task <id> complete\|skip`, `pipeline form <broker> complete\|skip` | To do |
| Answer a broker that asks for a mobile advertising ID | `pipeline reply-adid <id> [--label] [--send]` | Response review, "Reply with advertising ID" |
| Decline a broker's demand for an identity document | `pipeline refuse-id <id> [--send]` | Response review, "Decline to send an ID document" |
| Read stored replies, accept a held one, or set its type by hand | `pipeline replies`, `pipeline review <id> [--type]` | To do, Replies, response review |
| Open the confirmation links brokers emailed | `confirm --broker\|--pending\|--dry-run` | To do: "Open it for me" on a reply, "Open the waiting confirmation links" |
| Delete failed send records, or all history / account marks | `history delete-failed`, `history clear [--what]` | Settings, Danger Zone |
| Check the mail settings work | `test-email [--to]` | Setup wizard, test email step |
| Evidence report | `export [--since]` | History, Export (with a since date) |
| Complaint letters to the authority | `complaint [--lang] [broker...]` | History, complaint form (language, broker pick) |
| Automation | `auto`, `schedule` | Settings, Automation |
| Passphrase for mail passwords | `passphrase set\|clear` | Settings, Passphrase; `/unlock` page |
| Solve a CAPTCHA by hand | `fill --wait` (in the open Chrome window) | Finish a form (`/handoff`), only with a remote Chrome |
| Agent batch approvals | `mcp approve` | To do, Automation approvals |
| Re-run the reply classifier | `monitor --reclassify` | To do, Inbox tools, Reclassify |
| Clear dead broker addresses (bounces) | `bounces clear [--days] [--remove] [--include-unverified]` | To do, Inbox tools, Check bounces, Clear; an unverified bounce is cleared only after you tick it |
| A copy of each sent email to yourself (`options.bcc_self`) | `config set options.bcc_self true`; applies to `send`, `auto`, `social --email` and the letters that answer a broker's reply; `send` prints the halved limit | Settings, "Send me a copy of each email"; the review page (`/send`) says so and shows the halved limit. MCP `send_email` follows the saved setting |
| English text after translated letters (removal, follow-up, complaint) | `config set options.english_copy removal,followup,complaint` (`none` = off); applies to `draft`, `send`, `complaint` | Settings, three "Add the English text to translated ..." checkboxes; applies to previews, downloads, sends and the complaint zip. MCP has no settings tools: its previews and `send_email` follow the saved setting, and changing it ends an approved batch |
| Drafts to send by hand, in bulk | `draft -o dir` | Brokers, Download drafts (.zip) |
| Settings (`options.*`, `inbox.*`, `pipeline.*`, `schedule.*`, `social.*`, `email.*`) | `config list\|get\|set`, `config add\|rm` for lists, `config secret` for mail passwords | Settings (Request Options, Browser Automation, Inbox Monitoring, Automation, Edit Email Settings) |
| Config edited elsewhere | read on each run | reloaded automatically while serving |

## Through MCP

`delistd mcp` covers less than the CLI and the web UI: an agent works through removal tasks inside a batch a person approved. `cmd/delistd/parity_test.go` gives every command its MCP tools or the reason there are none.

| CLI | MCP tools |
|---|---|
| `pipeline` | `get_status` |
| `pipeline tasks`, `pipeline task`, `pipeline form` | `list_tasks`, `get_task`, `record_result` |
| `brokers list` | `list_brokers` |
| `draft`, `send` | `prepare_batch`, `begin_batch`, `send_email`, `retry_action`, `end_batch` |
| `fill`, `confirm` | `open_task`, `observe_page`, `get_screenshot`, `browser_action`, `record_result` |
| `monitor`, `monitor --unmatched` | `scan_inbox`, `list_unmatched_replies` |
| `update --check` | `check_list_update`; `get_status` has `newer_lists` |

Not offered to an agent, on purpose:

- **Installing lists, settings, profiles, passwords, adding brokers.** They decide where mail goes and what the agent may do.
- **Your own marks and approvals**: `mark-sent`, `bounces`, `listed`, `social`, `pipeline review`, `pipeline reply-adid`, `pipeline refuse-id`, `history`, `mcp approve`.
- **Reports for you**: `export`, `complaint`, `pipeline replies`, `pipeline requests`.
- **Setup and scheduling**: `init`, `schedule`, `auto`, `test-email`.

## Web UI pages

| Page | What it is | CLI counterpart |
|---|---|---|
| Home (`/`) | The one thing to do now, where your requests stand, the latest requests | `pipeline` |
| Brokers (`/brokers`) | List with filters, per-broker send, exclude, mark sent or bounced, the email page (`/brokers/<id>/email`), drafts download, "+ Add broker" (`/brokers/new`) | `brokers list`, `send`, `draft`, `mark-sent`, `bounces mark`, `brokers add` |
| Requests (`/brokers/requests`) | The newest request to each broker, by stage | `pipeline` |
| Review before sending (`/send`) | Who gets an email, which details, the letter and the pace, recounted on every change; Send starts it | `send`, `send --dry-run` |
| To do (`/todo`) | What needs you: batches an MCP agent proposed, forms, confirmation links, notes and replies to review, with a helper per task (`/tasks/<id>`); complete or skip. Inbox tools: scan, reclassify, bounce check, unmatched replies and filing one under a broker. The menu shows how many wait | `pipeline tasks`, `monitor`, `bounces clear`, `mcp approve`, `mcp pending`, `fill` |
| Replies (`/todo/replies`) | Every stored reply with filters and search, response review and setting a reply's type by hand (`/pipeline/responses/<id>`) | `pipeline replies`, `pipeline review` |
| History (`/brokers/history`) | Every request; Export evidence (`/export`), Complaint letters (`/export/complaints.zip`) | `pipeline requests`, `export`, `complaint` |
| Accounts (`/accounts`) | The account deletion checklist, marks, the optional deletion email (`/accounts/<id>/email`) | `social` |
| Finish a form (`/handoff`) | The page a form stopped on in a remote Chrome, to click, type and add a file by hand; opened from the address `fill --wait` prints | the Chrome window |
| Settings (`/settings`) | Mail account and inbox, request options, broker list update, Profiles, Automation, Account Checklist, Passphrase, Danger Zone | `init`, `profile`, `passphrase`, `schedule`, `update` |
| Setup wizard (`/setup`) | Welcome, your information, email, test email, complete | `init` |
| Unlock (`/unlock`) | Asks for the passphrase when one is set | prompt at startup |

The language picker is in the footer on every page. There is also `/healthz` for health checks.

## One-sided today

`cmd/delistd/parity_test.go` walks every command and flag. A new one fails the test until it is mapped to a web counterpart or listed here with a reason, and the test fails if this page stops naming a one-sided item. The rule behind it: choosing the CLI or the web UI must never limit what a person can do.

| Task | Where | Why |
|---|---|---|
| `fill` | CLI or MCP | It drives Chrome on this machine. The web UI's To do page walks a person through the same forms by hand. Confirmation links are different: `confirm` is a plain HTTPS request and the web UI does it |
| `audit-brokers`, `validate-brokers`, `guides` | CLI only | List maintenance and website generation from a source checkout, not end-user tasks |
| `serve`, `mcp`, `healthcheck` | CLI only | They start the other surfaces, or probe them |
| `update --url` | CLI only | A list source the user picks is a trust risk; the web UI fetches only the official address |
| `confirm --url`, `confirm --validate-domain` | CLI only | Opening an arbitrary link, or skipping the broker-domain check, stays a deliberate command-line act; the web UI opens only links a stored reply carried, on that broker's own domain |
| `pipeline reply-adid --reset` | CLI only | Frees a stuck send slot after a timed-out advertising-ID reply that was not delivered. A rare repair, so not a web button |
| `pipeline refuse-id --reset` | CLI only | The same repair for the letter that declines an ID document |
| `monitor --watch` | CLI only | A long-lived live watch. The web UI scans on demand and the scheduler scans every hour |
| `auto --every` | CLI only | A custom foreground-loop interval. The web UI offers the intervals that divide a day (`schedule.interval_hours`) |
| `send --list` | CLI only | A one-run list override. Settings (`options.broker_list`) gives the same capability |
| `listed --format json` | CLI only | Machine-readable form of the same list; the Brokers page is the readable one |
| `pipeline requests --limit` | CLI only | Brokers, History pages through every request, 50 at a time |
| The CLI's own output language | CLI only | English only; letters follow the broker's and the authority's language on both surfaces |
