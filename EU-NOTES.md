# GDPR (EU / EEA) notes

Delistd suits an EU/EEA resident exercising GDPR rights (Article 17, erasure); CCPA requests are supported too. It defaults to the `gdpr` template, and this file covers the EU-specific details.

## Setup

1. Install Delistd ([README](README.md#install)).
2. `delistd init`, and when it asks for a template pick **gdpr** (not `ccpa` or `generic`): Article 17 is the right legal basis to cite.
3. `delistd send --dry-run` to preview, then `delistd send`.

## Brokers

The list is mostly US-region on purpose: US platforms, ad-tech and breach-sourced people-search sites hold EU residents' data too. A new setup for an EU, EEA or UK country writes `regions: [eu]`, and the first-send card offers the whole list; existing configs are not changed. With no `options.regions`, an EU profile therefore emails mostly `us` entries; `regions: [eu]` limits sending to `eu` and `global` entries (`delistd list-brokers` prints both counts). EU and UK entries with a direct opt-out address are added as they are found (`delistd list-brokers --region eu` shows them), among them credit bureaus (SCHUFA, Creditreform, CRIF, Creditsafe, Dun & Bradstreet), address-marketing and list brokers (Deutsche Post Direkt, bpost, Ediscom, QUADRESS, TwentyCi, Data HQ and many smaller UK, German, Nordic and Southern European list sellers) and ad-tech (Adform, Criteo, RTB House, Teads, Equativ). The exact count moves as entries are added and dead ones removed, so the docs quote a round floor ("1,400+"); `grep -c '^    - id:' data/brokers.yaml` gives the true one (1,371 at 3.7.0, of which 1,093 take email and 278 are form-only). Most EU entries are also in the smaller `data/brokers-verified.yaml` (354 entries) (`send --list verified`; see [architecture.md](docs/architecture.md)).

**Country-scoped brokers.** About 230 entries carry `countries:` (`schufa`: `[DE]`, `regis24`: `[DE, AT]`, `192-com`: `[GB]`, plus credit bureaus and directories in Latin America, Africa, Asia, Oceania and across Europe). The list covers people worldwide, but most of these brokers hold one market's data, and requests from elsewhere only produce no-match replies, so Delistd skips them for profiles whose `country` is outside the list. Most US brokers are deliberately not scoped. If you lived in a scoped country before, name the broker: `send --broker <id>`.

**Brokers without an email.** Many brokers, in the US and the EU alike, don't take a removal email: they want an Article 15/17 request through their own form or DSR portal (often Termly, OneTrust or saymine.io). About a fifth of the list is already like that (an `opt_out_url` and no `email`): `send` skips them and prints the form link, and the brokers page shows them as needing action. An EU or UK broker with a real DSR page belongs in `brokers.yaml` the same way, with `countries:` when it states it holds one market's data. Delistd doesn't auto-fill portals: that isn't safe to automate.

Left out of `brokers.yaml`: ad-tech whose deletions are cookie-identifier based (they don't apply if you aren't carrying their cookies), brokers with no stable DSR page or address, and EU Data Governance Act "data intermediation services" (data wallets, personal data spaces), which hold your profile only if you signed up. Track those yourself (a spreadsheet works) rather than in this repo.

## If a company ignores or refuses a request

Controllers have one month to respond, extendable to three for complex requests. If they miss that or refuse without a valid legal basis, you can complain (Article 77) to the supervisory authority of the EU/EEA country where you live, work, or where the infringement happened. The authorities and their websites (30 EU/EEA authorities, the UK Information Commission (ICO) and 19 more worldwide) are in [data/authorities.yaml](data/authorities.yaml) and on [delistd.dev/authorities](https://delistd.dev/authorities/); `delistd export` also names the one for your profile's `country` (an ISO code, e.g. `LV`).

Expect DPAs to be slow: noyb.eu shows some of its own complaints pending for years. The request itself, and the liability it creates, usually gets compliance. [noyb.eu](https://noyb.eu) has complaint templates and occasionally takes cases.

`delistd export` builds the evidence to attach: per broker, what was sent and when, the reconstructed request, every reply with its date, and the controllers past the one-month deadline with no substantive answer. `--format html` opens in a browser and prints to PDF.

- **Germany:** a complaint against a private company normally goes to the supervisory authority of your own federal state (Land), not the federal BfDI; the [BfDI site](https://www.bfdi.bund.de) links all 16.
- **UK:** outside GDPR and the EDPB since Brexit, but the UK GDPR mirrors the right to erasure, and a profile in GB sends the `ukgdpr` letter (UK GDPR, Articles 12A and 12(4)). Complain to the Information Commission (ICO, formerly the Information Commissioner's Office): <https://ico.org.uk/make-a-complaint/>.

## Letters in your language

Brokers that work in a language Delistd has a translation for get the GDPR letter in that language (Czech, Danish, German, Spanish, Estonian, Finnish, French, Italian, Dutch, Norwegian, Polish, Portuguese, Slovak, Swedish, Bulgarian, Greek, Croatian, Hungarian, Lithuanian, Latvian, Romanian, Slovenian, Icelandic), set per broker with `language:`; the rest get English. Complaint letters to the supervisory authorities are written in 24 languages, in the authority's own language where Delistd has one (`delistd complaint --lang en` forces English). The web UI itself comes in 35 languages. All translations are AI drafts: check the wording before you rely on it, and see [docs/languages.md](docs/languages.md) and [docs/templates.md](docs/templates.md).

## Accounts you delete yourself

Social media, shopping and most other services don't take a removal email. The Accounts tab (or `delistd social`) lists 1,589 services with the page to delete an account or request erasure under Article 17, EU and EEA services first when your profile's country is in the EU: [docs/account-checklist.md](docs/account-checklist.md).

## Sending by hand

A request sent from your own mail client is exactly as valid as one Delistd sends. To avoid configuring an app password, set `options.send_mode: manual` (or choose "Skip" in the web setup): `delistd draft` and `delistd send --manual` render the emails, you send them, and `delistd mark-sent` records them so `export` and `pipeline` still work.

## Sending a thousand emails safely

`send` caps itself at `options.daily_send_limit` (450 by default, under Gmail's ~500/day; lower it if your provider caps lower) per rolling 24 hours, and skips any broker it already emailed successfully until its wait is over: 31 days (one month plus a day, so the first request's deadline has passed) for a broker that has not replied or has rejected, and 180 days for one that confirmed deletion or says it holds nothing (`options.resend_after_days` changes the 180). So just run `delistd send` again, the same day or the next, until it reports nothing left, or let `delistd schedule install` run it every 6 hours. It resumes where it stopped without double-emailing anyone. `--ignore-daily-limit` sends everything in one run (only if your provider can take that volume); `--resend` re-sends even inside the wait.

## Recurring maintenance

Brokers re-scrape and re-list you continuously. Re-run `delistd send` and revisit unresolved manual items (portal and DSR brokers, form-required replies) every 60-90 days.
