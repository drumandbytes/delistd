# Web UI and CLI parity

Everything a person needs should be doable from either surface. What each surface can do, and what is deliberately one-sided.

## Both

The web UI is available in 35 languages (footer picker, else the browser's language). The CLI's own output is English only; that is deliberate, not a gap. Removal letters and complaint letters follow the broker's and the authority's language on both surfaces, and a Brazil, Mexico, Argentina or South Africa profile gets its own law's letter on both (the CLI prints a notice, the web UI shows a dismissible banner).

| Task | CLI | Web UI |
|---|---|---|
| First-time setup | `init` | Setup wizard |
| Profiles (add, edit, delete) | `profile add\|edit\|remove`, a flag for every field and for the profile's own mail account | Settings, Profiles |
| Country (stored as ISO code) | prompts accept a name or code | dropdown |
| Account deletion checklist, with "I have it" / "deleted" marks per profile | `social` (`--mark`, `--mine`) | Accounts tab |
| Account deletion email for services that take requests by email (opt-in), with replies matched in a scan | `social <name> --email [--send]` | Accounts tab, "Write the deletion email" |
| Browse brokers, with country scope | `list-brokers` (hides out-of-scope for `--profile`; `--all-countries`) | Brokers (badges, "N hidden") |
| Send removal requests | `send` | Send, Send to All |
| Hand-send a request | `draft`, `mark-sent` | per-broker email page, Mark sent |
| Mark a bounce | `mark-bounced` | Mark bounced |
| Add / update brokers | `add-broker`, `update-brokers` | Add broker, Settings, Broker List |
| Read replies | `monitor` | Inbox scan, rescan |
| Pipeline and form tasks | `pipeline`, `fill` | Pipeline, Tasks, Forms |
| Evidence report | `export` | Export |
| Complaint letters to the authority | `complaint` | History, Complaint letters (.zip) |
| Automation | `auto`, `schedule` | Settings, Automation |
| Passphrase for mail passwords | `passphrase set\|clear` | Settings, Passphrase; `/unlock` page |
| Agent batch approvals | `mcp approve` | Automation approvals |
| Re-run the reply classifier | `monitor --reclassify` | Pipeline, Reclassify |
| Clear dead broker addresses (bounces) | `cleanup-bounces [--remove]` | Pipeline, Check bounces, Clear |
| Drafts to send by hand, in bulk | `draft -o dir` | Brokers, Download drafts (.zip) |
| Settings (`options.*`, `inbox.*`, `pipeline.*`, `schedule.*`, `social.*`, `email.*`) | `config list\|get\|set`, `config add\|rm` for lists, `config secret` for mail passwords | Settings (Request Options, Browser Automation, Inbox Monitoring, Automation, Edit Email Settings) |
| Config edited elsewhere | read on each run | reloaded automatically while serving |

## Web UI pages

| Page | What it is | CLI counterpart |
|---|---|---|
| Dashboard (`/`) | Welcome, response pipeline, coverage progress, recent activity | `status`, `pipeline` |
| Brokers (`/brokers`) | List with filters, per-broker send, exclude, mark sent or bounced, Send to All, the email page (`/brokers/<id>/email`), drafts download, "+ Add broker" (`/brokers/new`) | `list-brokers`, `send`, `draft`, `mark-sent`, `mark-bounced`, `add-broker` |
| Pipeline (`/pipeline`) | Status cards, response filters and search, response review and setting a reply's type by hand (`/pipeline/responses/<id>`), inbox scan, rescan, reclassify, bounce check | `pipeline`, `monitor`, `cleanup-bounces` |
| Tasks (`/tasks`) and Forms (`/forms`) | What needs you: forms, confirmation links, notes, screenshots, a helper per task; complete or skip | `fill`, `pipeline` |
| History (`/history`) | Every request; Export evidence (`/export`), Complaint letters (`/export/complaints.zip`) | `status`, `export`, `complaint` |
| Accounts (`/accounts`) | The account deletion checklist, marks, the optional deletion email (`/accounts/<id>/email`) | `social` |
| Automation (`/automation`) | Approve or review batches an MCP agent proposed | `mcp approve`, `mcp pending` |
| Settings (`/settings`) | Mail account and inbox, request options, broker list update, Profiles, Automation, Account Checklist, Passphrase, Danger Zone | `init`, `profile`, `passphrase`, `schedule`, `update-brokers` |
| Setup wizard (`/setup`) | Welcome, your information, email, test email, complete | `init` |
| Unlock (`/unlock`) | Asks for the passphrase when one is set | prompt at startup |

The language picker is in the footer on every page. There is also `/healthz` for health checks.

## One-sided today

| Task | Where | Why |
|---|---|---|
| `confirm` (open confirmation links in a browser) | CLI only | Needs the headless-browser automation, which the web server doesn't drive; the web UI lists confirmation links as tasks to do by hand |
| `audit-brokers`, `validate-brokers`, `guides` | CLI only | List maintenance and site generation, not end-user tasks |
| `serve`, `mcp` server | CLI only | They start the other surfaces |
| `fill` (web side) | Web: Tasks and Forms pages guide you, but the browser automation is CLI or MCP | The server does not drive Chrome |
| `update-brokers --force`, `--check`, `--url` | CLI only | The Settings button never forces: if over 20% of entries changed (emails, links, ids) it shows "Update failed" with the reason, and you run `update-brokers --force` yourself |
| Mark a reply reviewed, or set its type by hand | Web only (review page) | The CLI has no review queue; `monitor` prints what it found and the Pipeline page is where a held or unclear reply is settled |
| `cleanup-bounces --include-unverified` | CLI only | Clearing a bounce nobody vouched for is your call. The web bounce check accepts a bounce that quotes a `Message-ID` Delistd sent, but cannot be told to include unverified ones |
