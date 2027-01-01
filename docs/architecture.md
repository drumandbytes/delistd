# Architecture

## Tech stack

Go 1.26+ with Cobra for the CLI, SMTP for sending (`internal/email`; SendGrid and Resend were removed, see [auditing.md](auditing.md#dead-code)), SQLite for history (`modernc.org/sqlite`, pure Go), YAML config (`gopkg.in/yaml.v3`), chromedp for `fill`/`confirm`/CAPTCHA detection, the official Go MCP SDK over STDIO for `delistd mcp`, and chi + html/template + HTMX for the web UI. The website is Hugo.

## Project structure

```
cmd/delistd/       main.go wires the root command and shared helpers; one cmd_*.go per command
internal/
  broker/          Broker struct, YAML loading, filtering, add/remove
  browser/         chromedp: form filling, CAPTCHA detection, confirmation links, the MCP
                   automation session, and the broker-domain allowlist (domain.go)
  config/          config.go (schema, Load/Save, validation), profiles.go, mail.go (email,
                   inbox, SMTP), providers.go (mail presets), secret.go (password encryption)
  email/           SMTP sender; removal.go renders + sends + builds the history record;
                   batch.go runs a list of them (used by the CLI send loop and the web job)
  history/         SQLite: requests, replies, tasks, pipeline status, per-profile scoping
  inbox/           IMAP scan + reply classification (rules.go, classify.go, response.go)
  evidence/        the export report (requests, replies, deadlines, authority)
  i18n/            web UI translation: rendered HTML is translated against per-language catalogs (catalogs/<lang>.json)
  social/          the account deletion checklist: embedded social.yaml, country scoping, draft.go for the email composer
  accountmail/     account deletion emails: compose, send, 25-day cooldown, reply matching to the account
  complaint/       Art. 77 complaint letters, one embedded template per language (authority code -> language map in complaint.go)
  schedule/        unattended cycles: shared lock, state file, launchd/systemd install
  mcpserver/       profile-scoped MCP tools, reviewed batches, persistent browser sessions
  oauth/           Outlook.com device-code sign-in
  template/        email template rendering (templates/: gdpr, ukgdpr, ccpa, cpa, generic, gdpr.<lang>, lgpd, lfpdppp, lpdp, popia, appi, pipa, kvkk, fz152, pipl, pdpatw, pdpams, uupdp, pdplvn, pdplsa, pdplae)
  web/             server.go + routes.go; handlers_*.go by resource; pages*.go build page
                   data; templates/ and static/ are embedded
  bounces, country, dpa, datadir, fsutil, reclassify   small helpers
  imaptest, smtptest, testenv                          test-only servers and helpers
data/              brokers.yaml (1,642 entries on 2027-01-01: 1,088 with an email, 554 without, 352 scoped
                   by country; embedded via embed.go), brokers-verified.yaml (344), authorities.yaml (61),
                   social.yaml (account deletion checklist, 1,589 services)
scripts/           covgate (CI coverage gate), site-docs, import-registries,
                   a11y/ (axe scan)
site/              the Hugo site (delistd.dev)
docs/              reference docs; EU-NOTES.md has the GDPR notes
```

## CI and releases

`ci.yml` runs `go build`, `go vet`, `go test -race` and `golangci-lint` (`.golangci.yml`) on every push and PR, with `zizmor` and `actionlint` when workflows change, plus coverage (`scripts/covgate`) and an accessibility scan. A change to only `data/` or `scripts/` skips the macOS, Windows and Linux arm64 tests, the fuzzing and the MCP check. The slow suites (race detector, Windows and Intel macOS, fuzzing, layout check) are split over several runners. `go-cache.yml` keeps Go caches on `main` for macOS, Windows, Linux arm64 and the race detector, since a PR cannot read another PR's cache, and deletes outdated caches (`scripts/prune-caches.sh`). `release-please.yml` keeps an open release PR (version bump and `CHANGELOG.md`) from Conventional Commits on `main`; merging it tags `vX.Y.Z` and fires `release.yml`: GoReleaser cross-compiles `linux/darwin/windows x amd64/arm64` (`CGO_ENABLED=0`) and attaches archives and checksums, and a `docker` job pushes the distroless image to `ghcr.io/drumandbytes/delistd` (`vX.Y.Z`, `X.Y`, `latest`, with provenance and SBOM) and smoke-tests it per architecture. The smoke jobs alarm without gating the release. `main.version` is set by `-ldflags`; it is `dev` otherwise. `deploy.yaml` builds and publishes the site.

## Key concepts

### MCP automation

`cmd_mcp.go` exposes `internal/mcpserver` through the official Go MCP SDK. The
server is local and serves one client session. The client supplies the AI.
`begin_batch` and `retry_action` work only after a person approves a stored
preview (`batch_approvals`: single use, expiring, bound to the preview's digest)
on the web UI's Automation page or with `delistd mcp approve`; the server then
enforces the resulting profile/task/broker scope. Changing settings invalidates
that scope.

Browser tools use `internal/browser/automation.go`, retaining Chrome between
calls and referencing controls from fresh snapshots in an isolated JavaScript
world. Destinations are the selected broker's catalog hosts and their `www.`
form, nothing broader; on shared platforms (`sharedPlatforms` in `automation.go`)
page loads also stay under the catalog entry's form path, and a response from a
non-public address stops the session. Request interception checks redirects and
form traffic; a cumulative document CSP blocks popups, workers, and out-of-scope
connections. This deliberately limits
compatibility with embedded forms and external dependencies.

`internal/history/automation.go` adds an action journal. An action is claimed
before external work; interrupted submissions remain unknown and cannot be
automatically replayed. Notes, screenshots, and completion use `pending_tasks`,
which gains `actor` (`human` or `mcp:<client>`) and `review_reason`;
`removal_requests` gains `pipeline_actor`. Accepted requests remain awaiting a
response in the pipeline. Email uses `email.SendRemoval` and the existing
profile-scoped limits; inbox replies use the existing classifier with an
explicitly resolved owner. See [mcp.md](mcp.md) for operational limits.

### Broker
`data/brokers.yaml` is compiled into the binary (`data/embed.go`, `//go:embed`).
`broker.Load(override)` resolves it from `--brokers`, then `~/.delistd/brokers.yaml`
(written by `delistd update --url <file>`), then `dataset.Current()`: the signed
release `delistd update` saved in `~/.delistd/data-release.json`, else the embedded
copy; no implicit `./data` scanning. `brokers add`/`bounces clear` write to a
real path via `resolveBrokerWritePath()`. On an installed copy, `withLocal`
(`internal/broker/local.go`) merges `~/.delistd/brokers.local.yaml` over the list
and then clears every email listed in `~/.delistd/dead-emails.yaml`
(`internal/broker/dead.go`, written by `bounces.Clear`); it also migrates the
whole-entry copies older versions (then `cleanup-bounces`) pinned into the local file.

**Signed releases.** `internal/dataset` holds the release format, the trusted keys and the download. `dataset.Current()` returns the four lists in use, and `internal/broker`, `internal/social` and `internal/dpa` parse them through `dataset.Parsed`, which caches until the lists change. `broker.Update` installs a release after `CheckLists` accepts every list in it. `scripts/data-release` signs one ([data-releases.md](data-releases.md)). A URL that does not end in `/` is one unsigned YAML file, and the stamp below applies only to that.

**Update safety.** `broker.Update` (`internal/broker/update.go`) validates the download, then compares it with the copy now in use. `emailsChanged` counts entries whose email, `opt_out_url` or website domains (`Domains`, the `fill`/`confirm` allowlist) changed, plus every id added or removed. If that is more than `MaxEmailChangeShare` (20%) of the current entries it refuses unless `delistd update --force` is given: the list decides where personal data is mailed, so an honest update that adds over a fifth new brokers needs `--force` too. The web UI never forces; it shows the refusal. After a successful write it saves `brokers.stamp`, the hash of the embedded list it was fetched next to (`internal/broker/load.go`); a stamp that cannot be written is an error (the stamp is removed so the file is judged by its age). When the binary is upgraded the stamp no longer matches and the embedded list wins, with a one-line stderr hint, until the next `delistd update`. A file with no stamp (fetched by an older version) is stale when its mtime is older than the newest `researched` date in the embedded list, else kept.

`data/brokers-verified.yaml` is a second embedded list: a smaller set built from
public registries and authoritative privacy notices, where every entry is a
confirmed data broker with a current first-party privacy email or rights portal.
The send-family commands (`send`, `draft`, `mark-sent`, `brokers list`, `fill`, `confirm`, `monitor`, `export`, `complaint`, `serve`) call
`broker.LoadList(flag, cfg.Options.BrokerFile, cfg.Options.BrokerList)` instead of
`broker.Load`, adding two steps ahead of the `~/.delistd` fallback: an
`options.broker_file` path, then the verified list when `options.broker_list`
(or `send --list`) is `verified`. Everything else stays on the full list. Grow
the verified list with `scripts/import-registries`; see
[auditing.md](auditing.md).

Each broker in `data/brokers.yaml` (top-level key `brokers:`) has:
- `id`: Unique identifier matching `[A-Za-z0-9][A-Za-z0-9._-]*` (`internal/broker/validate.go`); the shipped ids are lowercase and hyphenated (e.g., `spokeo`, `been-verified`). Draft and screenshot file names come from `broker.FileName`: the id lower-cased, with a short hash suffix when it had capitals, so ids differing only by case cannot overwrite each other
- `name`: Display name
- `email`: Privacy/removal contact email (may be empty string; see below)
- `website`: Company website (optional)
- `opt_out_url`: Direct opt-out link (optional)
- `region`: `us`, `eu`, or `global`. It says whose data the broker holds, not where it is incorporated: a `us` entry can hold EU and UK people (Acxiom, LiveRamp, B2B contact databases), so tag by the dataset and use `countries` for single-market bureaus. `options.regions` keeps brokers whose region is listed plus every `global` one; `global` next to another region adds nothing, so `[eu, global]` is `[eu]`, and `[global]` alone keeps only the global ones. Empty means all
- `category`: `people-search`, `marketing`, `background-check`, `financial-b2b`, `data-intermediary`, `ai-provider` (an AI company holding your account, chat and training data; always gets the English `ai-provider` letter and its own guide page), `device-id-only` (knows people by cookie, device or hashed IDs and does not say it stores names or email addresses, so a name-and-email request has nothing to match; never has an email and is left out of default lists), or `requires-id` (won't act on a request without a government-issued ID document or similar heavyweight identity verification; this tool won't supply one on your behalf). `financial-b2b` covers credit reference agencies, fraud-prevention databases, identity verification and B2B company data. Erasure there is usually refused (legal basis, fraud prevention), so a request mostly yields access or correction; a bureau's marketing side belongs in its own `marketing` entry. Users can skip the category with `options.excluded_categories`
- `b2b`: Optional, `true` for a broker that holds people only in their work role (name, job title, work email or phone). Not a category: the broker keeps its own. `Broker.InCategories` makes the mark match the pseudo-category `b2b`, so `Config.DefaultGate` skips it everywhere until `options.b2b` is on, `--category b2b` is given or the broker is named. Leave it off a broker that also holds consumer data, and off credit bureaus. A company with no data on named people does not belong in the list at all.
- `countries`: Optional list of upper-case ISO 3166-1 alpha-2 codes (e.g. `[DE]`). When set, the default selection in `send`, `draft`, `mark-sent`, the web UI (list, send, email page) and the MCP server only includes the broker for profiles whose `country` is one of them. An empty or unrecognised profile country never hides a broker, and naming a broker with `send --broker` bypasses the scope (for example when you have a past address in that country). `brokers list` shows the scope and the web list marks scoped brokers and says how many are hidden. For brokers that only hold one market's data and ask not to be sent requests from elsewhere.
- `language`: Optional lower-case ISO 639-1 code (e.g. `de`) of the language the broker works in. `gdpr` requests to it go out in that language when a `gdpr.<code>` template exists, otherwise in English. Set it from the broker's own country and site, not from the profile; the template test fails if a tagged code has no template.
- `search_url`: Optional https template for the broker's own name-search page, used only for the "still listed?" check (`delistd listed`). Placeholders `{first}` `{last}` `{city}` `{state}` `{country}`, each path-escaped (query-escaped after a `?`). The host must be the broker's website domain or a subdomain; no credentials; unknown placeholders are a validation error, and the loader drops an invalid one. Add it only for a pattern read on the broker's own public pages, and record the page and date in `sources` and `researched`. A value left empty in the profile makes the link fall back to the website. Delistd never fetches it; the person opens it in their own browser. Older 3.x loaders ignore the field.
- `notes`: Free-text, optional, used to record why an entry looks unusual (e.g. "use the form, not email")

**Brokers with `email: ""`** can't be reached by `send` at all; they only take requests through a web form/DSR portal, or the address bounced and was cleared by `bounces clear`/`bounces mark`. Use `delistd brokers list --missing-email` to see them; they need manual follow-up outside the tool.

### Templates
Built-in email templates (`internal/template/templates/`):
- **GDPR**: Invokes EU Article 17 "Right to Erasure", the correct default for EU users
- **CCPA**: Invokes California Consumer Privacy Act
- **CPA**: Invokes Colorado Privacy Act (C.R.S. § 6-1-1301 et seq.) and the Colorado Attorney General's rules (4 CCR 904-3); `evidence` names the Colorado Attorney General as the authority for a Colorado profile or a `cpa` request
- **Generic**: General privacy request referencing multiple laws

Counts: 25 base letters (`gdpr`, `ukgdpr`, `ccpa`, `cpa`, `generic`, `lgpd`, `lfpdppp`, `lpdp`, `popia`, `appi`, `pipa`, `kvkk`, `fz152`, `pipl`, `pdpatw`, `pdpams`, `uupdp`, `pdplvn`, `pdplsa`, `pdplae`, `pdpleg`, `pdpasg`, `pdpohk`, `privacyau`, `ai-provider`), 23 `gdpr.<lang>` translations, 4 follow-up letters (`gdpr-followup`, `ukgdpr-followup`, `kvkk-followup`, `privacyau-followup`) with 23 `gdpr-followup.<lang>` translations, 2 ID refusal letters (`gdpr-idrefusal`, `ukgdpr-idrefusal`) with 23 `gdpr-idrefusal.<lang>` translations, `custom`, and 39 complaint letters (24 languages plus 15 local-law). [templates.md](templates.md) is the user-facing overview.

**Local-law letters.** `ukgdpr`, `lgpd`, `lfpdppp`, `lpdp`, `popia`, `appi`, `pipa`, `kvkk`, `fz152`, `pipl`, `pdpatw`, `pdpams`, `uupdp`, `pdplvn`, `pdplsa`, `pdplae`, `pdpleg`, `pdpasg`, `pdpohk` and `privacyau` are written for the United Kingdom, Brazil, Mexico, Argentina, South Africa, Japan, South Korea, Turkey, Russia, mainland China, Taiwan, Malaysia, Indonesia, Vietnam, Saudi Arabia, the United Arab Emirates, Egypt, Singapore, Hong Kong and Australia (each its own text, not a GDPR translation; `ukgdpr` and `privacyau` are English, dates as "2 January 2006"; a GB complaint already uses the UK GDPR complaint letter, so its `Authority` is empty). `config.RequestTemplate(country)` turns the default `gdpr` into the profile country's letter unless `options.no_local_law`; every send, draft and manual path calls it, and history records the resolved name. `complaint` finds the authority from the template a request used (`Authority` in `config.LocalLaws`; `complaint.<template>.tmpl`). To add a country: write both letters from a verified reading of the law, add one row to `LocalLaws` in `internal/config/locallaw.go` (country, letter language, display name, subject, deadline citation, and the complaint authority; leave the authority empty, and skip the complaint letter, where none is confirmed: Taiwan, Indonesia). `BuiltinTemplates`, the subject, the web notice and the evidence citation all read that row. Unverified legal points are phrased as requests, never as law.

**Follow-up letters.** `gdpr-followup[.<lang>]`, `ukgdpr-followup`, `privacyau-followup` (English, the complaint to the company that Privacy Act s 40(1A) asks for before the OAIC; 30 days to answer; `complaint.NewData` cites it) and `kvkk-followup` (Turkish, 7 days to answer, ID number and nationality printed only when the profile has `national_id` and `nationality`, postal address when it has one) are not selectable as `options.template`. `email.ChooseLetter` is the single place that swaps one in for the configured letter (every send, preview, draft and manual path calls it): it needs `options.followup`, `history.Store.FollowUpOriginal` (latest request sent, not a follow-up, stage email_sent/awaiting_response, no stored reply since) and `evidence.DeadlineFor` past; for `kvkk` also no later than day 53 after the original (`kvkkFollowUpMaxAge`: the art. 14 complaint window closes at day 60 and the follow-up gives 7 days, so later sends are a plain `kvkk` request). `Engine.RenderFollowUp` takes the original request's date (`EmailData.OriginalDate`); history records `gdpr-followup.de`, and `history.IsFollowUp`, `evidence.baseTemplate` and `complaint.localLaw` all treat the `-followup` suffix as "the original's law". Follow-ups are excluded from the evidence deadline anchor. To add a language, add `gdpr-followup.<lang>.tmpl` next to the `gdpr.<lang>` one (`TestLocalizedFollowUp` checks the pair).

**ID refusal letters.** `gdpr-idrefusal[.<lang>]` and `ukgdpr-idrefusal` answer a reply that asks for an identity document. They are not selectable as `options.template` and no send path swaps them in: only `internal/idrefusal` renders them (`Engine.RenderIDRefusal`, `template.IDRefusalName` picks one from the template of the request the reply answers). History does not record them as requests; the `id_refusals` table holds who got one, once per request.

**Localized GDPR letters.** `gdpr.<lang>.tmpl` (bg, cs, da, de, el, es, et, fi, fr, hr, hu, is, it, lt, lv, nl, no, pl, pt, ro, sk, sl, sv) are translations of `gdpr.tmpl` with the same optional fields and a line inviting a reply in that language or English. `Engine.Render("gdpr", ...)` swaps one in when `broker.language` matches, uses an ISO date and the country name in that language, and history records the template actually used (`gdpr.de`; `template.ResolveName` for the manual paths), so evidence reconstruction shows the language that was sent. A plain `gdpr` record is rebuilt in English (it predates localization), and the English guide pages always show the English letter (the translated guides show the localized one, see below). `ccpa`, `generic` and custom templates are never localized. To add a language: write `gdpr.<lang>.tmpl` (keep the field blocks identical to English), add its subject to `subjects` in `internal/template/template.go`, then tag brokers with `language: <lang>`. The translations were drafted without native review; fix wording in the template, it is not covered by [stability.md](stability.md).

### The website

`delistd guides` writes `site/data/brokers.json` and `guides.json` (broker facts, editorial text and the request letters rendered with the real templates); Hugo builds the directory and the per-broker guide pages from them (`site/content/brokers/_content*.gotmpl`, `site/layouts/partials/guide-pages.html`, `guide-body.md`). `deploy.yaml` runs both. See [site/README.md](../site/README.md).

Guides are translated for the languages where the broker applies. `delistd guides` writes data only: facts, the English and localized GDPR letters, and per guide a `langs` list (`guideLangs` in `cmd/delistd/guide_langs.go`: no `countries` and not US means all 34 languages, `countries` set means just those EU/EEA countries' languages, US-only or non-EU means English only), country names per language, and `window`/`route_kind` that pick the sentences. The localized letters go to `site/data/guide_letters/<lang>.json`, and `guides.json` also carries `eu_langs` for the directory link. One content adapter per language (`site/content/brokers/_content.<lang>.gotmpl`, English is `_content.gotmpl`) calls `partials/guide-pages.html`, which builds each page from `partials/guide-body.md` and the `guide_*` keys of `site/i18n/<lang>.toml`. English goes through the same path, so there is one template and one set of sentences per language. Every translated guide opens with a notice (`guide_translation_notice`): AI-drafted, no native or legal review, not legal advice, the English guide prevails, no liability. Keep it on any new guide template. `notes`, `holds` and `verification` stay English. Translated pages show the GDPR letter only (localized for the 13 languages with a `gdpr.<lang>.tmpl`, English with a note for the rest); the CCPA letter is on the English page.

### Web UI languages
The UI is written in English and translated at response time, so templates and snapshots stay English. `translate` middleware (`internal/web/lang.go`) picks the language (`delistd_lang` cookie, else `Accept-Language`, else English), buffers HTML responses and passes them through `i18n.Translate`, which walks the HTML tokens and swaps text nodes and `title`/`placeholder`/`aria-label`/`alt`/button values for the catalog entry whose key is the English text (whitespace-collapsed; dates, numbers, emails and URLs become `{}` so "Showing 1–4 of 4" is one entry). `script`, `style`, `code`, `pre`, `textarea` and `translate="no"` are skipped; country names come from the CLDR display names, not the catalogs; English dates are rewritten per language (`dates.go`). Text assembled by JavaScript lives in `<template id="js-strings">` in `layout.html` and is read through `t()` in `app.js`. The footer picker posts to `/api/lang`. 35 languages (English plus 34 catalogs, listed in [languages.md](languages.md)): `internal/i18n/catalogs/<lang>.json`; a string missing from a catalog just shows in English. After changing UI text run `go test ./internal/web -run TestUpdateI18nKeys -update-i18n-keys` to refresh `catalogs/keys.json`, then translate the new keys into every catalog (`TestCatalogsComplete` fails until you do). Handler error text sent as plain text, and JSON messages shown by scripts, stay English.

### Web UI static assets
`internal/web/static/` (embedded via `//go:embed static/*`) holds:
- `js/htmx.min.js`: vendored as-is.
- `css/tokens.css`: design tokens for both themes: colour and elevation, the type scale
  (`--fs-*`, in rem) and the corner radii (`--radius-*`). The only place raw colour values
  and font sizes are named. Linked first in `layout.html`.
- `css/app.css`: the component classes (`.btn`, `.card`, `.badge`, `.nav-link`, ...), the
  status tints (`.tint-*`, `.bg-*`, `.border-*`) and the page layouts, written against the tokens.
- `css/utilities.css`: a small, hand-written reset plus the layout / spacing / sizing /
  flex / grid utilities the templates use (`.p-4`, `.flex`, `.gap-2`, ...). There is no
  Tailwind or any other CSS toolchain: add a rule by hand when a template needs one, and
  size it from the scale in `tokens.css`. No inline `style=` attributes: name a class.

`css_utilities_test.go` keeps the three in step: it fails on a utility class a template
uses without a rule, and on a rule nothing uses. `utilities.css` is linked *after*
`app.css` on purpose: same-specificity rules are decided by source order, and a utility
like `.w-auto` has to win over a component class like `.input { width: 100% }`.


### Authorities
`data/authorities.yaml` (61 entries, `internal/dpa`): 30 EU/EEA supervisory authorities, the UK Information Commission (ICO), five North America entries (FTC, California, Colorado, other states, Canada) and 25 elsewhere. `dpa.ForCountry` accepts an ISO code or a country name; `evidence.Build` and `complaint` use it, and the website renders the table from a copy made by `site/build.sh`.

### Account deletion checklist
`data/social.yaml` is embedded and read by `internal/social` (1,589 services in 13 categories; 865 carry `countries:`; `popular` / `popular_in` choose the default view; 10 carry a verified `email:` route). `social.Partition(country)` puts a profile's services first and the rest after, never hiding any. The marks ("have", "deleted"), logins, sent emails and matched replies live in `history.db` per profile. `internal/accountmail` composes and sends the optional deletion email: off unless `social.email: true`, only for an account marked "have", recipient fixed from the checklist, 25-day cooldown per service, counted in the same rolling `daily_send_limit` as broker emails (so profiles sharing one SMTP account share it), never sent by `auto`. Replies are matched by `In-Reply-To`/`References`, then address, then domain; a domain-only match is kept only if it reads like a reply. `inbox.account_replies` (`folder`, `read`, `label`, `leave`) decides what a scan does with them. See [account-checklist.md](account-checklist.md).

### Reply handling
The inbox scan (`internal/inbox/scan.go`) picks out broker mail and calls `RecordReplyForProfile`. The owner comes from `history.ResolveProfileForReply` (the `Message-ID` a reply quotes, else the last profile that emailed that broker). Before a verdict is stored, `markUnverified` (`internal/inbox/verify.go`) checks `Authentication-Results` and whether the reply quotes a recorded `Message-ID`. The header counts only when `trustedAuthResults` accepts its authserv-id: the inbox host's own registrable domain, a known provider for that host, or `inbox.auth_server_id`. Only the topmost header is read, because a sender can supply the ones below it; iCloud writes one header per check, so `receiverAuthResults` reads down to the SPF header and accepts the block only when DMARC, DKIM (one or more) and SPF are all there in that order, with BIMI and ARC optional above them. Then `dmarc=pass` passes, or `dkim=pass` whose `header.d` (`header.i` only when there is no `header.d`) equals the From domain or a parent of it (DMARC relaxed alignment). A success or no-data reply failing both tests is stored `needs_review` and `unverified` with confidence capped at 0.5 and changes no status. "Mark Reviewed" (`MarkBrokerResponseReviewed`) clears the flags, sets `reviewed` and applies the status for a success or no-data reply; a reviewed reply is not re-flagged by a rescan or `monitor --reclassify`. `internal/bounces` applies the same test, also counts a bounce as verified when it quotes a `Message-ID` we sent, and reports an `Unverified` kind that is never cleared unless `bounces clear --include-unverified`. The web bounce check accepts the quoted `Message-ID` too; `--include-unverified` is CLI only.

IMAP timeouts (`internal/inbox/monitor.go`): 30 seconds to dial, TLS and read the greeting, 60 seconds per command, 5 minutes per FETCH batch and 5 minutes per inbox scan (`Watch` lifts the command limit for IDLE). When the context ends the connection is closed.

### Browser commands
`fill` and `confirm` read stored links from `history` (`history.StoredLinks`, wrapped by `storedLinksFor` in `cmd/delistd/links.go`). `confirm` is a plain HTTPS request, not Chrome: `browser.ConfirmationHandler.Confirm` does the check, the click and the verdict for both the CLI and the web UI (`internal/web/handlers_confirm.go`: one reply's link, or all waiting ones, a second apart). `--pending` skips any broker whose pipeline stage is already at or past the one the command produces. Links come from email, so the browser only visits `https` pages on the broker's own domains (`domainsFor`), and `confirm` follows at most 10 redirects and checks every hop. When every item in a run fails the command exits non-zero (`all N forms failed`, `all N confirmation links failed`); a partial failure exits 0.

### Send flow
1. Load `~/.delistd/config.yaml` and resolve the active profile ([multi-profile.md](multi-profile.md)).
2. Load the broker list, then narrow it by region, category, exclusions and the profile's country (`broker.Select`, `broker.ForCountry`).
3. Keep brokers that match the `--status` filter (`history.MatchesFilter`, shared with the web Brokers page) and order them never-sent first, then oldest send (`history.SortBySendPriority`).
4. Cap the list at `options.daily_send_limit` per rolling 24h, counting sends from every profile that shares the SMTP account (`Config.MailboxProfileIDs`).
5. `email.Batch` renders each email, sends it over SMTP, stores the result in SQLite tagged with the profile, paces the sends, and stops after three authentication failures in a row. The CLI `send` and the web UI's bulk send both run on it.

`send` skips brokers still inside their resend wait (per profile), so re-running is always safe. The wait follows the latest request's pipeline stage (`history.MatchesFilter`): 31 days (`AwaitingWait`) when awaiting a reply or rejected, 180 days (`ConfirmedRecheck`, or `options.resend_after_days`) once `confirmed` or `no_data_held`, and the 25-day `ResendCooldown` after a bounce. `ResendCooldown` itself still guards the paths with no pipeline to consult: account mail, the unrecorded-send journal, batch and MCP sends.
