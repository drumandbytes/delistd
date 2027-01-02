# Handling broker replies

What to do when a data broker answers a removal request. Most replies need no repo
change; the ones that do are broker-level facts, recorded in `data/brokers.yaml`.

## How replies reach you

Replies land in the mailbox you sent from. `delistd monitor` pulls broker-domain
mail over IMAP, classifies each one (`internal/inbox/classify.go`) and writes the
history and pipeline rows; `delistd pipeline` shows what still needs a human.
Reading the inbox by hand is the same job without the database writes.

Per-request status (sent, acknowledged, confirmed, overdue) lives in your mailbox and the
SQLite history; not in this repo. Only facts about the *broker itself* go in
`data/brokers.yaml`. See [EU-NOTES.md](../EU-NOTES.md) for why there's no
review-status file here.

**Unverified senders.** The `From` header can be forged, so a reply that reads as success or "no data held" is trusted only when the receiving server vouched for the sender (`dmarc=pass`, or `dkim=pass` for the sender's domain) or the reply quotes the `Message-ID` of an email Delistd sent that broker. Otherwise it is held: stored with "needs review" and its confidence capped at 0.5, with no change to the request's status; the To do page shows it for you to read. The `Authentication-Results` header is believed only when its authserv-id matches the inbox host's domain, a known provider or `inbox.auth_server_id`, and DKIM must be signed by the sender's domain (`header.d`; `header.i` only as a fallback; relaxed alignment). Mail with no trusted header counts as unverified, not as forged. "Mark Reviewed" clears the flag and, for a success or no-data reply, applies the status; a reviewed reply is not flagged again by a rescan or `monitor --reclassify`. Bounce notices get the same check, and a bounce that quotes a `Message-ID` Delistd sent also counts as verified; any other for a real broker address is reported as unverified and cleared only with `bounces clear --include-unverified`. The reply's page and `delistd pipeline replies` say why its sender was not verified.

**Setting a reply's type yourself.** When the classifier cannot tell what a reply means ("We do not hold any personal data about you", "The data related to the details you provided has been deleted"), open it from Needs review and use "Set the type yourself" on the review page: completed, no data held, form required, confirmation required or rejected. The type is stored with full confidence, the flags clear, a rescan or `delistd monitor --reclassify` leaves it alone, and the broker's latest request moves to the matching stage, the same as if the reply had arrived classified that way (a reply older than the latest send leaves the stage alone). The CLI does the same with `delistd pipeline replies --needs-review` to list them and `delistd pipeline review <id> [--type t]` to settle one.

**Follow-up letters.** With `options.followup` on, a broker with no reply at all after the deadline gets a follow-up letter (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`) on the next send; it shows in history and the evidence report under that template name. Any reply, including a bounce or an unclassified one, makes the next send a plain request again, so classify replies before the next cycle. A KVKK request older than 53 days is not followed up (the 60-day complaint window would run out first); the next send is a fresh `kvkk` request. A broker still silent after its follow-up is not asked again until `resend_after_days`; draft a complaint with `delistd complaint` instead. After `privacyau-followup`, which is itself the complaint to the company, wait 30 days before complaining to the OAIC.

**Minimal letters.** With `options.minimal_details` on, letters carry only name, email and country, so expect more "we need more information to find you" replies. Answer those by hand with the extra detail the broker asks for; that is the intended trade-off, not a broker fault.

**Replies from another domain.** A reply is matched to a broker by its sender's domain first, then by a subdomain of it (`mg.mailer.intelius.com` for `intelius.com`). The nearest indexed parent wins, and shared platforms such as `hubspot.com` own no subdomains.

A privacy platform or helpdesk (OneTrust, Zendesk, Jira) answering from its own domain is matched through the `Message-ID` it quotes in `In-Reply-To` or `References`: the broker is the one whose request carried that id. The quoted id is how the reply was found, so a success or "no data held" from such a sender still needs a passing `dmarc` or `dkim` result, or it is held for review.

When none of that matches, `delistd monitor --unmatched` lists recent mail that looks like a reply (a privacy platform's domain or a privacy-ish subject), and `delistd monitor --attach <message-id> --broker <id>` files one under the broker you name. On the To do page the same is Inbox tools → Unmatched replies, then File under this broker. You read it, so it counts as vouched for, and its own `Message-ID` is kept so the platform's next reply in that thread matches by itself. Nothing is stored until you attach.

Still not matched: a reply from another domain that quotes nothing of ours (many ticket systems send their first acknowledgement as a new thread), and one for a request without a stored `Message-ID`, such as one marked sent by hand.

**Which profile gets a reply.** When several profiles share a mailbox, a reply is filed under the profile whose email carried the `Message-ID` it quotes (`In-Reply-To` or `References`). A reply that quotes none goes to the profile that most recently emailed that broker.

**Connection limits.** `monitor` gives each inbox 30 seconds to connect, 60 seconds per IMAP command and 5 minutes in all, so a hung server cannot stall a scan.

Once you've actioned a reply, move it out of the inbox (Trash is fine: it's
reversible, and nothing here empties the trash).

## Response → action

Classifications match `ResponseType` in `internal/inbox/response.go`.

| Reply says | Type | Action |
|---|---|---|
| Deletion done / suppressed / "we no longer hold your data" | `success` | none: archive the mail |
| "No record / no match for you" from a genuine broker | `no_data_held` (No data held) | none: they're still a real broker, a future re-scrape may list you again |
| "We are not a data broker" / "B2B only, not in scope" | `rejected` | check its privacy notice and its sales pages, not just the reply. If it holds no data on people beyond its own customers: remove the entry from `data/brokers.yaml`, then check the count floor (below). If it holds people only in their work role: set `b2b: true` and add a dated `notes:` line; that includes a former broker that still advertises such data. If a B2B company asks to be taken off the list: remove it and record it in [broker-leads.md](broker-leads.md#removed-at-the-companys-request) |
| "We won't process this by email - use our web form / portal" | `form_required` | set `email: ""`, set/refresh `opt_out_url` to the form they name, add a dated `notes:` line |
| "We only hold data for country X; stop sending us requests from elsewhere" | - | set `countries: [XX]` (ISO code) and add a dated `notes:` line; remove the entry instead if they ask for removal |
| Won't act without a government-ID document | any (a flag, not a type) | Flagged "asks for an ID document". Decline first with `delistd pipeline refuse-id <id> --send` or the "Decline to send an ID document" box on the review page (GDPR and UK GDPR requests; replies stored earlier get the flag after `delistd monitor --reclassify`). If they insist: set `category: requires-id`, add a dated `notes:` line (users exclude this category in bulk) |
| Confirmation / identity link to click | `confirmation_required` | click it (or run `delistd confirm`): no data change. `confirm` opens only `https` links on the broker's own domain |
| "We hold only mobile advertising IDs; send your MAID / IDFA / AAID" | any (a flag, not a type) | Flagged "asks for an advertising ID". Answer with `delistd pipeline reply-adid <id> [--label phone] --send` or the "Reply with advertising ID" box on the review page. The ID comes from the profile's `advertising_ids` and goes once, to the broker's own address. Never put it in a request template or `notes:`. Replies stored earlier get the flag after `delistd monitor --reclassify` |
| Bounce / dead address | `bounced` | `delistd bounces mark <id>`, or set `email: ""` + dated note by hand. Never delete a real broker over a bounce: `MarkEmailUnreachable` in `internal/broker/broker.go` exists so the record survives for a later working address |
| Refuses on a real statutory exemption (FCRA / GLBA / DPPA), genuine dead end | `rejected` | set `email: ""`, add a dated `notes:` line citing the basis; keep the row (see the `goodhire` entry) |

A `no_data_held` reply needs no action, but check it first: the request moves to "No data held" only when the reply is confident (at least 0.7) and not flagged for review. Subject lines like "not found" or "no record" don't count as rejections on their own; the body decides. Use the reclassify action (`monitor --reclassify`) on an older reply that still shows `rejected` and reads as no-record. Conditional replies and identity-verification requests still need review.

Reclassifying works from the stored text, without fetching mail. It resolves the current request and superseded pending work only when the latest reply is confident, and keeps newer requests and tasks, completed or skipped work, manual pipeline progress, the original messages and the task notes.

"Remove the entry" vs. "blank the email" is a judgement call: delete when the
company is genuinely not a broker and there's nothing to come back to; blank +
note when they're a broker you just can't reach by email, or a dead end worth
remembering.

## Editing `data/brokers.yaml`

- **Dated notes**: `notes: '<summary> (YYYY-MM-DD): <detail, quoting the reply where useful>'`. Append to an existing note rather than replacing its history.
- **Commits**: one entry's worth of change per commit where practical, scoped `fix(brokers):` or `chore(brokers):`. Conventional Commits; release-please reads them.
- **Generated files**: `site/data/brokers.json` and `site/data/guides.json` are produced by `delistd guides` and git-ignored; Hugo builds the guide pages from them (`site/content/brokers/_content.gotmpl`). Don't regenerate them for a data edit.
- **Count floor**: after any add/remove, run `grep -c '^    - id:' data/brokers.yaml`. `README.md`, `docs/architecture.md`, `EU-NOTES.md`, the website and the web setup page claim "1,400+": keep the true count at or above 1,400 or fix them all ([auditing.md](auditing.md#the-public-count-claim)). `internal/broker` CI also fails below `MinSaneBrokerCount` (200).
