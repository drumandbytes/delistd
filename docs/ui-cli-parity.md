# Web UI and CLI parity

Everything a person needs should be doable from either surface. What each surface can do, and what is deliberately one-sided.

## Both

The web UI is available in 25 languages (footer picker, else the browser's language). The CLI's own output is English only; that is deliberate, not a gap. Removal letters and complaint letters follow the broker's and the authority's language on both surfaces, and a Brazil, Mexico, Argentina or South Africa profile gets its own law's letter on both (the CLI prints a notice, the web UI shows a dismissible banner).

| Task | CLI | Web UI |
|---|---|---|
| First-time setup | `init` | Setup wizard |
| Profiles (add, edit, delete) | `profile` | Settings, Profiles |
| Country (stored as ISO code) | prompts accept a name or code | dropdown |
| Account deletion checklist, with "I have it" / "deleted" marks per profile | `social` (`--mark`, `--mine`) | Accounts tab |
| Account deletion email for services that take requests by email (opt-in), with replies matched in a scan | `social <name> --email [--send]` | Accounts tab, "Write the deletion email" |
| Browse brokers, with country scope | `list-brokers` (hides out-of-scope; `--all-countries`) | Brokers (badges, "N hidden") |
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
| Config edited elsewhere | read on each run | reloaded automatically while serving |

## One-sided today

| Task | Where | Why |
|---|---|---|
| `confirm` (open confirmation links in a browser) | CLI only | Needs the headless-browser automation, which the web server doesn't drive; the web UI lists confirmation links as tasks to do by hand |
| `audit-brokers`, `validate-brokers`, `guides` | CLI only | List maintenance and site generation, not end-user tasks |
| `serve`, `mcp` server | CLI only | They start the other surfaces |
