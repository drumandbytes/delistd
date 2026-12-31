# Security and privacy model

What Delistd stores, what leaves your machine, and which checks stand between untrusted input (broker replies, the downloaded broker list, a web page) and your personal data. Everything here is enforced in code; the packages are named so you can check. [assurance-case.md](assurance-case.md) argues why these checks are enough: the threat model, the trust boundaries and the design principles behind them.

## What leaves your machine

| To | What | When |
|---|---|---|
| Your mail provider | The removal emails (SMTP); a read-only login for replies (IMAP) | Sending and scanning |
| The brokers | The request: your name and the details you entered. Forms and confirmation links open on the broker's own site | Sending, `fill`, `confirm` |
| GitHub | A conditional download of the public `brokers.yaml`; none of your details | Only when you run `delistd update` or press the Settings button |
| Microsoft | The OAuth sign-in, for Outlook.com accounts | `oauth login` and token refresh |
| Your AI agent | What the MCP tools return | Only with `delistd mcp` running and a batch you approved |

There is no account, sync or telemetry. The project never receives anything. The website's own analytics are described on the [privacy page](https://delistd.dev/privacy/).

### What each company receives

The letter carries your name, email address and the date, and each of these when your profile has it: other names, other email addresses, phone numbers, street address, city, state or province, postal code, country, previous addresses and date of birth. Only the Turkish KVKK letter also carries a national ID or passport number and nationality. Advertising IDs are never part of a request. With `options.minimal_details: true` the letter carries only your name, email address and country. A follow-up letter carries your names, email addresses and country.

## Verify a download

Release archives, the Windows binaries and `checksums.txt` carry a signed build provenance attestation from the release workflow. To check that a file was built from this repository by that workflow:

```
gh attestation verify delistd_<version>_<os>_<arch>.tar.gz --repo drumandbytes/delistd
```

## What is stored

Everything is under `~/.delistd` (or the directory in `--config`):

- `config.yaml`, mode 0600 in a 0700 directory: your profiles, options and mail settings. Loading it warns and corrects looser permissions.
- `history.db` (SQLite): requests, replies, tasks, pipeline stage, account checklist marks, the account emails you sent and your "still listed?" checks, per profile. Account marks and listing checks live here and never in the config, because they show where you have accounts or where your data is.
- `brokers.yaml`, `brokers.local.yaml`, `dead-emails.yaml`, `brokers.stamp`, `brokers.etag`: the downloaded list, your own entries, cleared addresses and update bookkeeping.
- `auto.lock`, `auto-state.json`, `auto.log`: unattended cycles.

Settings, Danger Zone, "Clear selected data" deletes history and checklist data.

## Mail passwords

`smtp.password` and `inbox.password` are saved as `enc:v1:...`, AES-256-GCM under a key derived from the machine ID and your user. A config copied to another machine does not decrypt there, so re-enter the passwords after moving. Anyone logged in as you can still run Delistd. `delistd passphrase set` (Settings, Passphrase) adds a second gate: the passwords then cannot be decrypted without it. With a passphrase set, `schedule install` is refused, and `auto` and `serve` ask for it once at startup (the web UI shows an `/unlock` page). There is no recovery for a forgotten passphrase. For Outlook.com the stored value is the OAuth refresh token, encrypted the same way. SMTP and IMAP use TLS: port 465 or 993 is implicit TLS, other ports require STARTTLS, and `use_tls: false` is accepted only for a local relay without a username. Loopback hosts such as Proton Mail Bridge skip certificate verification.

## The web UI

- It binds to `127.0.0.1` by default. `--listen 0.0.0.0` is for a container whose port is published to the host's loopback only: the UI has no login ([docker.md](docker.md)).
- The `Host` header must be loopback or listed in `--allowed-hosts` (or `DELISTD_ALLOWED_HOSTS`), which blocks DNS rebinding.
- `/handoff` lets whoever can open the UI see and control a form page in a remote Chrome, but only a page that waits for a person at that moment, never another tab. Requests from other sites are refused, and an uploaded file passes through memory into the form without being written to disk.
- State-changing requests are checked with `Sec-Fetch-Site`, so a page on another site cannot post to it.
- Agent batch approval (`/automation/approve`) only accepts a same-origin browser request.
- Cookies (the language, the active profile and the setup session) carry no credentials. They get the `Secure` flag when the page is served over TLS, directly or through a proxy that sends `X-Forwarded-Proto: https`; on plain loopback HTTP a `Secure` cookie would never be sent back, so it is left off there.

## Replies are untrusted

A reply is mail from the internet and the `From` header is free to forge.

- **Unverified senders.** A reply that reads as "success" or "no data held" is held: stored with Needs review, confidence capped at 0.5, and no change to the request's status, unless the receiving server vouched for the sender or the reply quotes the `Message-ID` of an email you sent that broker. The vouching is `dmarc=pass`, or `dkim=pass` signed by the sender's domain (`header.d`, relaxed alignment), from an `Authentication-Results` header that is believed only when its authserv-id matches the inbox host's domain, a known provider or `inbox.auth_server_id`; otherwise a sender could have written the header. "Mark Reviewed" is your decision: it applies the status and the reply is not flagged again ([broker-replies.md](broker-replies.md)).
- **Bounces.** A bounce for a real broker address counts only with a DMARC or DKIM pass or when it quotes a `Message-ID` Delistd sent. Any other is reported as unverified and not cleared unless you run `bounces clear --include-unverified`, so a forged bounce cannot dead-list a working address.
- **Profile attribution.** With several profiles on one mailbox, a reply is assigned to the profile whose email carried the `Message-ID` it quotes, and only otherwise to the profile that last emailed that broker.
- **Links.** `confirm` opens only `https` links, only on the sending broker's own domain, follows at most 10 redirects, checks every hop, refuses private and localhost addresses and never counts a page that reports a failure. `fill` visits only `https` pages on that broker's domains. `confirm --pending` and `fill --pending` skip brokers already past that stage, and both exit non-zero when every item failed.
- **Account emails.** The recipient is always the address in the checklist, never typed or taken from a reply. Delistd shows confirmation links from those replies and never opens them. Automation never sends them.

## The broker list

The list decides where your personal data is mailed, so updates are guarded:

- A downloaded list is validated (structure, ids, a minimum entry count, plausible addresses and URLs) before it replaces anything, and is capped at 8 MiB.
- `delistd update` refuses an update in which more than 20% of the existing entries changed their email, `opt_out_url` or website domains, counting every id added or removed, and says to run `delistd update --force` if that is expected. An update that adds over 20% new brokers needs `--force` too. The web UI has no force button; it shows the refusal.
- A downloaded `brokers.yaml` is stamped with the embedded list it was fetched next to. After you upgrade the binary, a stamp that no longer matches means the newer embedded list wins (with a one-line hint on stderr) until the next `delistd update`, so an old download cannot pin the list. A file with no stamp loses when it is older than the newest `researched` date in the embedded list. A stamp that cannot be written is an error.
- `bounces clear` and `audit-brokers --fix` clear dead addresses only; they never add one.

## Sending limits

`daily_send_limit` is a rolling 24 hours counted per mailbox: profiles that send through the same SMTP host and username share it, and account deletion emails and sends that went out but could not be recorded (kept in `unrecorded-sends.jsonl` next to `history.db`, which also blocks a second send to that broker for the cooldown) count too. Brokers still inside their resend wait (31 days without a reply, 180 once confirmed or no data held) are skipped. `send` stops after three authentication failures in a row so a wrong password does not lock the account.

## Agent access

`delistd mcp` is experimental. Batches and retries start only after you approve a stored preview, once and for 15 minutes, bound to the preview's contents. Browser actions are limited to the selected broker's own hosts. See [mcp.md](mcp.md).

## Reporting a problem

Open a GitHub issue, or write to support@drumandbytes.com if you don't use GitHub. Never paste a password or token.

### A security vulnerability

Don't open a public issue. Use [private vulnerability reporting](https://github.com/drumandbytes/delistd/security/advisories/new) on GitHub, or email contact@drumandbytes.com. You get an acknowledgement within 5 working days and an initial assessment within 10. The full policy is in the [Drumandbytes security policy](https://github.com/drumandbytes/.github/blob/main/SECURITY.md).
