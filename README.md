# Delistd

[![CI](https://github.com/drumandbytes/delistd/actions/workflows/ci.yml/badge.svg)](https://github.com/drumandbytes/delistd/actions/workflows/ci.yml)
[![Coverage](https://codecov.io/gh/drumandbytes/delistd/graph/badge.svg)](https://codecov.io/gh/drumandbytes/delistd)
[![Go Reference](https://pkg.go.dev/badge/github.com/drumandbytes/delistd.svg)](https://pkg.go.dev/github.com/drumandbytes/delistd)
[![Release](https://img.shields.io/github/v/release/drumandbytes/delistd)](https://github.com/drumandbytes/delistd/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/drumandbytes/delistd)](go.mod)
[![Docker image](https://img.shields.io/badge/ghcr.io-drumandbytes%2Fdelistd-2496ED?logo=docker&logoColor=white)](https://github.com/drumandbytes/delistd/pkgs/container/delistd)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/18041/badge)](https://www.bestpractices.dev/projects/18041)
[![GitHub stars](https://img.shields.io/github/stars/drumandbytes/delistd?style=social)](https://github.com/drumandbytes/delistd/stargazers)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)

**Ask the data brokers to delete what they hold on you.**

> [!IMPORTANT]
> Running a version older than 3.8.0? Older versions email companies that cannot act on your request. Upgrade, or run `delistd update-brokers --force` (older versions refuse the new list without `--force`).

Delistd emails over 800 data brokers a GDPR or CCPA removal request from your own mailbox and tracks every reply. Companies you have never heard of collect your home address, phone number and relatives' names, and sell them on; this asks them to stop. It is free and open source, and your details stay on your computer until you send them to a broker.

1. Answer a few questions in the setup wizard (about ten minutes): your name, where you live and an email account to send from.
2. Check the scope and send. Delistd shows how many companies would get an email and which of your details each letter carries, then emails every broker in scope using the GDPR or CCPA template you pick.
3. Follow up in one place. It reads the replies and shows only what needs you, like a confirmation link or an opt-out form, and re-sends later because brokers re-list you: after a month if a broker has not answered, after six months if it confirmed.

<video src="https://github.com/drumandbytes/delistd/raw/main/.github/images/demo.mp4" width="800" autoplay loop muted playsinline>
  <img src=".github/images/demo.gif" alt="Screen recording: setup wizard, test email, then sending a removal request to Spokeo" width="800">
</video>

If Delistd saves you time, [star the repo](https://github.com/drumandbytes/delistd): it helps other people find it.

Works worldwide, with a focus on the EU/EEA, the UK and the US. The web interface comes in 35 languages, and GDPR letters go out in the broker's own language where a translation exists ([docs/languages.md](docs/languages.md)). Brokers that only hold one country's data are hidden for everyone else, and credit bureaus are included for access and correction requests; they will not delete real credit history.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/images/dashboard-dark.webp">
  <img src=".github/images/dashboard-light.webp" alt="Delistd dashboard" width="800">
</picture>

Brokers such as Spokeo, BeenVerified and Whitepages sell this data usually without people knowing. Services like Incogni and DeleteMe send opt-outs for roughly €72 to €144 (Incogni) or $129 (DeleteMe) a year and hold your details to do it. Delistd sends the same kind of requests from your own account, so nobody else holds them. See [how it compares](https://delistd.dev/compare/?ref=delistd-readme).

[delistd.dev](https://delistd.dev/?ref=delistd-readme) has the broker directory, opt-out guides and the list of EU/EEA data protection authorities. [More Drumandbytes projects](https://drumandbytes.com/projects/?ref=delistd-readme).

<a href="https://alternativeto.net/software/delistd/about/?utm_source=badge&utm_medium=referral" target="_blank"><img src="https://alternativeto.net/static/badges/badge-wide-color.svg" alt="delistd | AlternativeTo" width="320"></a>

Not technical? Start with the [step-by-step setup guide](docs/getting-started.md): it covers downloading Delistd, a Gmail app password, the setup wizard, and a fix for every common error.

> Formerly Eraser. Upgrading from 2.x? The `eraser` command, `ERASER_*` variables and `ghcr.io/drumandbytes/eraser` image are gone in 3.0; your data is unchanged. See [docs/upgrading-to-3.0.md](docs/upgrading-to-3.0.md).

## What to expect

Many brokers act on the email alone. Others reply with a confirmation link, an opt-out form or an identity check. Delistd sends the emails, reads the replies, and shows exactly what needs you (the Pipeline and Tasks pages, or `delistd pipeline`). With the whole list selected, it emails over 800 of the 1,400+ brokers and lists the ones that only take a form. The others handle different countries or need a manual step. Setup in an EU, EEA or UK country starts with European and worldwide brokers only; you can switch to the whole list before the first send.

- Most brokers comply. GDPR and CCPA oblige them, and many honour requests anyway.
- It takes time. Brokers have 30-45 days depending on the law.
- Repeat it. Brokers re-list you as they buy and sell data. Delistd re-sends 31 days after a request that got no answer, and 180 days after a broker confirmed deletion or said it holds nothing (`options.resend_after_days` changes that; `delistd schedule install` automates it). With `options.followup` on, a GDPR, UK GDPR or Turkish KVKK request that got no reply at all is followed up with a short reminder after the deadline instead of repeating it (a KVKK profile gets the Turkish letter, 7 days to answer instead of 14). An Australian Privacy Act request is followed up after 30 days with a formal complaint to the company, 30 days to answer.

## Before you send

- Delistd does not know who holds your data. It asks, and many companies will answer that they hold nothing.
- Every company you email receives your name, email address and the other profile details you filled in, including companies that hold nothing ([what each company receives](docs/security.md#what-each-company-receives)).
- A sent email cannot be recalled.
- Some replies need you: a confirmation link, a form or an ID request.
- You choose how wide to go (a new EU, EEA or UK setup starts with European and worldwide brokers): `options.regions`, `--category`, `--list verified`, `--broker` and `options.minimal_details`. Preview with `--dry-run`. `options.daily_send_limit` only paces the sending.

## Install

| | |
|---|---|
| **Homebrew** (macOS, Linux with cask support) | `brew tap drumandbytes/tap && brew install --cask drumandbytes/tap/delistd`. If Homebrew 6+ asks you to trust the tap, run `brew trust drumandbytes/tap` and retry. |
| **Prebuilt binary** | Download your OS's file from [Releases](https://github.com/drumandbytes/delistd/releases); the broker list is built in. Windows: the `.exe` or `.zip`. macOS/Linux: `tar xzf` and run `./delistd`. The macOS binary is unsigned: right-click, *Open* once, or `xattr -dr com.apple.quarantine ./delistd`. |
| **Docker** | `docker compose up -d`, then open <http://localhost:8080>; or pull `ghcr.io/drumandbytes/delistd`. Keep the port published to `127.0.0.1`: the web UI has no login. Data, backups, LAN access and scheduling: [docs/docker.md](docs/docker.md). |
| **From source** | With [Go](https://go.dev/dl/): `git clone https://github.com/drumandbytes/delistd.git && cd delistd && go build -o delistd ./cmd/delistd` (on Windows, `-o delistd.exe`). |

`delistd fill` (browser automation for opt-out forms) needs Chrome or Chromium; nothing else does. Opening confirmation links does not.

## Quick start

**Web interface:** run `./delistd serve` (Windows: `.\delistd.exe serve`) and open <http://localhost:8080>. The wizard asks for the details brokers need to find your records and sets up email; then you can browse brokers, send one by one or in bulk, track status, exclude brokers, mark bounces, export an evidence report for a complaint to your data protection authority, and add brokers of your own. Setup takes about ten minutes.

**Command line:**

```bash
./delistd init            # interactive setup
./delistd send --dry-run  # preview; nothing is sent
./delistd send            # send to every broker that is due
./delistd pipeline        # stats and what needs you
```

Everything in the web interface has a command-line twin and the other way round (apart from a few maintainer commands and `fill`, which drives Chrome): [docs/ui-cli-parity.md](docs/ui-cli-parity.md).

## Email account

Delistd sends from your own account over SMTP and can read replies over IMAP. Pick your provider in the wizard (or `delistd init`); you enter your address and an **app password**, a separate password your provider generates for apps. Never use your main password.

Gmail, Proton Mail (via Bridge), Fastmail, mailbox.org, Posteo, iCloud, Amazon SES and Outlook.com (Sign in with Microsoft) are built in, and any other SMTP server works. The provider table, sending limits, the 6-hour automation and the no-credentials mode where you send by hand are in [docs/email-providers.md](docs/email-providers.md).

## Let a local AI agent handle follow-ups (experimental)

`delistd mcp` connects Delistd to Codex over local STDIO. Ask it to "handle my pending removal tasks", review the proposed batch, and approve it in Delistd (the web UI's **Automation** page, or `delistd mcp approve`). The agent can open confirmation links, fill forms, inspect receipts and save notes and screenshots in the **Tasks** page; email sending uses your settings, templates, limits and history. Codex supplies the AI, so there is no separate API key. CAPTCHAs, logins, identity checks, uncertain submissions and unexpected destinations still need you, and a completed form means the request was accepted, not that data was erased. Chrome or Chromium is required for forms. Experimental: commands and tools may change in a minor release.

Setup, the fake-data demo, the tool list and how approval works: [docs/mcp.md](docs/mcp.md). Tried it? [Tell us how it went](https://github.com/drumandbytes/delistd/issues/new?template=mcp_feedback.yml).

## Command line

| Command | What it does |
|---|---|
| `delistd init` | Interactive config setup |
| `delistd send` | Send removal requests (capped at `daily_send_limit`/day, resumable). `--dry-run` previews, `--resend` ignores the resend wait, `--ignore-daily-limit` ignores the cap, `--manual` walks the list for hand-sending |
| `delistd draft` / `mark-sent` | Write the emails as `.eml` files to send by hand, then record them as sent |
| `delistd pipeline` / `pipeline requests` | History and stats; which brokers need follow-up |
| `delistd monitor` | Read your inbox (IMAP) for broker replies; `--reclassify` re-runs the classifier over saved replies, `--watch` keeps running |
| `delistd confirm` / `fill` | Open the confirmation links from broker emails (the web UI does too); fill opt-out forms with a browser |
| `delistd export` | Evidence report (HTML/JSON) of every request and reply, for a DPA or noyb complaint |
| `delistd brokers list` | Show the 1,400+ brokers minus those that only handle other countries than your profile's (`--all-countries` shows all) |
| `delistd config list` / `get` / `set` | Read and change settings without editing `config.yaml` |
| `delistd brokers add` / `update` | Add a broker of your own; refresh the list from this repo |
| `delistd bounces mark` / `bounces clear` | Correct the record for brokers whose email bounced; clear dead addresses (keeps the entry) |
| `delistd audit-brokers` / `validate-brokers` | Check broker sites and domains for signs of life; structural check of a list |
| `delistd schedule` / `auto` | Run sends and inbox checks every `schedule.interval_hours` hours (6 by default) via the OS, or in the foreground |
| `delistd passphrase set` / `clear` | Add or remove a passphrase on stored mail passwords ([security](#security)) |
| `delistd profile add` / `list` / `edit` / `remove` | Extra profiles, e.g. a household member ([docs/multi-profile.md](docs/multi-profile.md)) |
| `delistd oauth login` | Sign in to Outlook.com |
| `delistd mcp` | Local AI-agent server (experimental) |
| `delistd social` | The account deletion checklist: where to delete an account, 1,589 services ([docs/account-checklist.md](docs/account-checklist.md)) |
| `delistd complaint` | GDPR Article 77 complaint letters to your authority for brokers that ignored you, in 24 languages |
| `delistd serve` | The web interface (port 8080; `-p 3000` for another port) |

Full reference: [docs/commands.md](docs/commands.md).

## Configuration

Your config lives at `~/.delistd/config.yaml`; [config.example.yaml](config.example.yaml) and [docs/commands.md](docs/commands.md#configuration) document every key. The essentials:

```yaml
profiles:
  - id: default
    first_name: Jane
    last_name: Doe
    email: jane@example.com
    country: US          # ISO 3166-1 alpha-2; the wizard and `init` accept a name

email:
  from: jane@example.org
  smtp: { host: smtp.fastmail.com, port: 465, username: jane@example.org, password: your-app-password }

options:
  template: gdpr         # gdpr, ccpa, cpa (Colorado), generic or custom (BR/MX/AR/ZA profiles get their own law's letter)
  daily_send_limit: 450  # keep under your provider's cap
```

Every key, the templates ([docs/templates.md](docs/templates.md)), the inbox section, broker filters, the verified list (344 brokers), how a broker entry looks and the Pipeline page: [docs/configuration.md](docs/configuration.md). EU residents should pick the `gdpr` template: see [EU-NOTES.md](EU-NOTES.md).

## Account deletion checklist

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/images/accounts-dark.webp">
  <img src=".github/images/accounts-light.webp" alt="The Accounts tab: services grouped by category, with My accounts marked" width="800">
</picture>

Many services (social media, shopping, dating, travel) don't take a removal email. Delistd keeps a checklist of where to delete the account or ask for your data to be deleted on each one: `delistd social` on the command line, or the Accounts tab in the web UI. It shows what applies in your country first and lets you mark the accounts you have. Nothing is sent anywhere. It is a list of links, not legal advice. For the ten services that take a deletion request by email, there is an optional composer (off by default; you edit and click send, once per service per 25 days) that also reads the replies and can file, mark read or label them (`inbox.account_replies`). [docs/account-checklist.md](docs/account-checklist.md), or [browse it online](https://delistd.dev/accounts/?ref=delistd-readme).

## Security

- Your config holds personal data. Don't commit it. It's created readable only by you.
- Mail passwords are never stored in plain text. `smtp.password` and `inbox.password` are saved as `enc:v1:...` (AES-256-GCM, key from this machine's ID and your user). A copied config or synced dotfile can't be decrypted elsewhere, so after moving machines re-enter the passwords (`delistd init` or Settings). Anyone logged in as you can still use Delistd, and so the password, unless you add a passphrase: `delistd passphrase set` makes the passwords undecryptable without it. With one set, unattended runs can't unlock them: `delistd schedule install` is refused, and `delistd auto` and `delistd serve` ask once at startup. There is no recovery; if you forget it, re-enter the passwords.
- Use app passwords, and consider a dedicated mailbox to keep removal traffic out of your main inbox.
- Replies are untrusted. A reply that reads as success or "no data held" but comes from a sender no receiving server vouched for (no DMARC/DKIM pass) and doesn't quote your email is held for review and changes no status until you mark it reviewed. `delistd update` refuses a list that changes more than 20% of the entries (email, links or ids) unless you pass `--force`, and `fill` and `confirm` only open `https` pages on the broker's own domain.
- The web UI binds to localhost and has no login. The full model is in [docs/security.md](docs/security.md).

## How it compares

| | Incogni | DeleteMe | Delistd |
|---|---|---|---|
| Price | €71.88/year (Standard) or €143.88/year (Unlimited), billed annually | $129/year for one person | Free, MIT licence |
| Who sends the requests | Incogni | DeleteMe | You, from your own email account |
| Where your details are kept | With the service | With the service | On your machine only |
| Coverage | 420+ broker sites | Automated plus manual custom removals | 1,400+ brokers worldwide in a published list you can extend (it emails over 800 of them with the whole list selected) |

A paid service saves you time and handles replies and ID checks; Delistd is free and you stay in control. Prices read on 3 December 2026 from each service's own pricing page (Incogni shows euros, DeleteMe the US dollar price); the [full comparison](https://delistd.dev/compare/?ref=delistd-readme) has the details, sources and when a paid service is the better choice.

Other open-source tools make different trade-offs: [OpenOptOut](https://github.com/rlnunez/OpenOptOut) scans for your listings and submits forms from a self-hosted web app, and [f*ck data brokers](https://github.com/gary23w/f-ck_data_brokers) is a single Python file. The [open-source comparison](https://delistd.dev/compare/?ref=delistd-readme#open-source-tools) sets out the differences, including where Delistd is weaker.

## More

- **EU / GDPR:** read [EU-NOTES.md](EU-NOTES.md) first: which template, safe send volume, and what to do if a broker ignores you.
- **Contributing:** brokers, fixes, templates and docs are welcome: [CONTRIBUTING.md](CONTRIBUTING.md). How decisions are made: [GOVERNANCE.md](GOVERNANCE.md).
- **Code layout and CI:** [docs/architecture.md](docs/architecture.md).
- **What's next:** the [roadmap](https://delistd.dev/roadmap/?ref=delistd-readme) and the [changelog](https://delistd.dev/changelog/?ref=delistd-readme).
- **Reference:** [commands](docs/commands.md), [templates and authorities](docs/templates.md), [languages](docs/languages.md), [security model](docs/security.md) and its [assurance case](docs/assurance-case.md), [using AI assistants (risks first)](docs/ai-assistants.md), [stability promise](docs/stability.md).

Stuck on setup? [We can help](https://delistd.dev/support/?ref=delistd-readme). Found Delistd useful? Please **star the repo**, share it, or leave [a few words of feedback](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml) (or email support@drumandbytes.com if you don't use GitHub).

## License

MIT.

## Disclaimer

Delistd sends legitimate data removal requests based on privacy laws. You decide which companies receive your details. It isn't legal advice; not every broker must comply with every request, and response times vary.

You are responsible for the accuracy of the data you enter, for your email provider's terms and sending limits, and for anything you submit to a data protection authority. The templates and the `export` report are starting points, not advice on your situation.

## How it was made

Built with the help of an AI coding assistant (Claude). I review and test what gets published.
