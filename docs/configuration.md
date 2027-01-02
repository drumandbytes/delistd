# Configuration, brokers and the To do page

## Configuration

Your config lives at `~/.delistd/config.yaml`; [config.example.yaml](../config.example.yaml) and [docs/commands.md](commands.md#configuration) cover the keys. The essentials:

```yaml
profiles:
  - id: default
    first_name: Jane
    last_name: Doe
    email: jane@example.com
    country: US          # ISO 3166-1 alpha-2; the wizard and `init` accept a name
    # address, city, state, zip_code, phone, date_of_birth, additional_emails,
    # name_variants, previous_addresses, additional_phones help brokers find you

email:
  from: jane@example.org
  smtp: { host: smtp.fastmail.com, port: 465, username: jane@example.org, password: your-app-password }

options:
  template: gdpr         # gdpr, ccpa, cpa or generic
  rate_limit_ms: 2000    # pause between emails
  daily_send_limit: 450  # keep under your provider's cap
  # resend_after_days: 180  # re-check brokers that confirmed deletion after this many days
  # regions: [eu]   # written by setup for a new EU, EEA or UK profile; applies to every profile. eu or us brokers plus global ones; "global" next to another region adds nothing, and [global] alone means only the global brokers
  # excluded_brokers: [spokeo]
  # excluded_categories: [requires-id]   # brokers that demand an ID document
  # broker_list: verified                # or broker_file: /path/to/your-list.yaml

# inbox:                 # replies, for `delistd monitor`
#   enabled: true
#   provider: fastmail   # or server + port
#   email: jane@example.org
#   password: your-app-password
```

**Templates.** `gdpr` invokes Article 17 (right to erasure) under EU law, `ccpa` the California Consumer Privacy Act, `cpa` the Colorado Privacy Act (C.R.S. § 6-1-1301 et seq.), and `generic` references several laws and works anywhere. EU residents should pick `gdpr`: see [EU-NOTES.md](../EU-NOTES.md).

## Every key

The file is YAML. Unknown keys are ignored, so a newer config still loads on an older build. [config.example.yaml](../config.example.yaml) is the commented starting point.

| Key | Meaning |
|---|---|
| `profiles[]` | One entry per person. `id` (stable, stored in history; `default` for the first), `first_name`, `middle_name`, `last_name`, `email`, `address`, `city`, `state`, `zip_code`, `country` (ISO 3166-1 alpha-2), `phone`, `date_of_birth`, `national_id` (Turkish ID or passport number, printed only in the Turkish KVKK letter; `--national-id` or the web profile form; never in minimal letters), `nationality` (the same: KVKK letters only, `--nationality`, never in minimal letters), and the lists `additional_emails`, `name_variants`, `previous_addresses`, `additional_phones` for records indexed under an old identity |
| `profiles[].mail` | Optional per-profile `email` and/or `inbox` blocks that replace the shared ones ([multi-profile.md](multi-profile.md#per-profile-email-accounts)) |
| `passphrase_protected` | Set by `delistd passphrase set`; mail passwords then need the passphrase |
| `email.from` | Sender address |
| `email.smtp` | `host`, `port`, `username`, `password`, `use_tls`, `auth` (`oauth2` for Outlook.com), `client_id`. Port 465 is implicit TLS, any other port is STARTTLS; `use_tls: false` is accepted only without a username |
| `options.template` | `gdpr` (default), `ccpa`, `cpa`, `generic`, a local-law letter (`ukgdpr`, `lgpd`, `lfpdppp`, `lpdp`, `popia`, `appi`, `pipa`, `kvkk`, `fz152`, `pipl`, `pdpatw`, `pdpams`, `uupdp`, `pdplvn`, `pdplsa`, `pdplae`, `pdpleg`, `pdpasg`, `pdpohk`, `privacyau`) or `custom` |
| `options.custom_template` | Your own text for `template: custom` (Go template; an optional first line `Subject: ...`) |
| `options.no_local_law` | `true` keeps the GDPR letter for a profile in one of the 20 local-law countries (see [templates.md](templates.md)) |
| `options.followup` | `true` sends a short follow-up letter instead of repeating the request to a broker that has not replied at all once the legal deadline of its last GDPR, UK GDPR or KVKK request, or the 30 days asked for in its last Australian one, has passed (a KVKK request only up to day 53; see [templates.md](templates.md#request-templates)). One per request; a broker silent after it is left alone for `resend_after_days` (180). Default `false`. Settings, "Send a follow-up letter when a broker never replies" |
| `options.ai_providers` | `true` includes the brokers of category `ai-provider` (OpenAI, Anthropic and other AI companies; they get the English GDPR access, erasure and objection letter) in `send`, `auto`, `draft`, `mark-sent`, `brokers list`, the web broker list and counts, and the agent tools. Default `false`, because most people never used these services and a sent letter cannot be recalled. `--category ai-provider` or `--broker <id>` selects them for one run without the option. Category `device-id-only` (no email, known only by device or cookie ID) is skipped the same way, with no option to include it: use `--category device-id-only` or `--broker <id>`. |
| `options.b2b` | `true` includes the brokers marked `b2b: true`, which hold people only in their work role (name, job title, work email and phone), everywhere the default list is used. Default `false`. The setup wizard and `delistd init` ask about it, and Settings has a checkbox. `--category b2b` or `--broker <id>` selects them for one run without the option; naming their own category (`--category marketing`) does not. |
| `options.update_notice` | `true` asks GitHub at most once a day whether newer lists are out and says so (Home, `send`, `pipeline`, `brokers list`, `auto`, MCP `get_status`). Nothing is installed until you update. Default `false`; Home offers it once |
| `options.minimal_details` | `true` puts only name, email and country in the letters: no address, phone, date of birth, previous addresses, other emails or name variants. Default `false`. Settings, "Send only the details needed to find my records" |
| `options.english_copy` | List of `removal`, `followup`, `complaint`: the translated letters that also carry the English text. Off by default. Details: [templates.md](templates.md#request-templates) |
| `options.notices_seen` | Notices dismissed in the web UI; written by the app |
| `options.send_mode` | `manual`: Delistd never sends; no `email:` block needed |
| `options.dry_run` | Render only, send nothing |
| `options.rate_limit_ms` | Pause between emails (default 2000) |
| `options.daily_send_limit` | Emails per rolling 24 hours (default 450). Counted per mailbox: profiles that send through the same SMTP host and username share it, and account deletion emails count too |
| `options.bcc_self` | `true` also sends each email to your own sending address (`email.from`), as a copy the brokers do not see: removal letters, account deletion emails and answers to broker replies, but not the setup test. Providers can count both, so the daily limit is halved while it is on: 450 becomes 225. The saved `daily_send_limit` does not change. Default `false`. Settings, "Send me a copy of each email". Filtering the copies: [email-providers.md](email-providers.md#a-copy-of-each-email) |
| `options.resend_after_days` | Days before re-sending to a broker that confirmed deletion or says it holds no data (0 or unset: 180). A broker that has not replied is asked again after 31 days; a bounce after 25. `--resend` ignores both |
| `options.broker_list` | `full` (default) or `verified` |
| `options.broker_file` | Path to your own broker list |
| `options.regions`, `excluded_brokers`, `excluded_categories` | Selection filters; `excluded_brokers` takes ids or names |
| `inbox.enabled`, `provider`, `server`, `port`, `email`, `password` | IMAP account for replies. Port 993 is implicit TLS, any other port is STARTTLS. `auth: oauth2` and `client_id` for Outlook.com |
| `inbox.auth_server_id` | Optional. The authserv-id your inbox server writes in `Authentication-Results`, for a host Delistd does not recognise (Fastmail users: set it, the id is a messagingengine.com host such as the one in your raw headers). Without it, replies on such an inbox are held for review ([commands.md](commands.md#configuration)) |
| `inbox.folder` | Folder to scan (default `INBOX`) |
| `inbox.auto_archive`, `archive_folder` | Move processed replies to a folder (default name `Delistd`) |
| `inbox.account_replies` | What a scan does with replies to account deletion emails: `folder` (default), `read`, `label` or `leave` |
| `pipeline.browser_headless` | Run Chrome without a window for `fill` (default true; `--headless` wins) |
| `pipeline.browser_timeout_sec` | Per browser operation |
| `schedule.enabled` | A running `delistd serve` runs a cycle every `schedule.interval_hours` hours, 6 by default (ignored while the OS job is installed) |
| `social.enabled` | `false` turns the account checklist off in the web UI and CLI; unset means not asked yet, treated as on |
| `social.categories` | Categories the default checklist views show (empty = all) |
| `social.email` | Allow the account deletion email composer (default off) |

Mail passwords are stored encrypted (`enc:v1:...`); see [security.md](security.md). A password you write into the file by hand is encrypted the next time a command that uses it runs; the original stays as `config.yaml.bak` with its passwords blanked. A config from 1.x is no longer read; see [upgrading-to-4.0.md](upgrading-to-4.0.md#1x-config-files).

### Timeouts and limits

- IMAP: 30 seconds to connect and greet, 60 seconds per command, and 5 minutes for one inbox scan, so a hung server cannot stall `monitor`, `auto` or the web UI. `monitor --watch` lifts the per-command limit while it waits for new mail.
- `send` stops after three authentication failures in a row.
- The daily limit is a rolling 24 hours, not a calendar day.

## Brokers

The broker database (`data/brokers.yaml`) is compiled into the binary; `delistd update` fetches a signed newer copy into `~/.delistd/data-release.json`. Add one with `delistd brokers add` or by hand:

```yaml
- id: example-broker
  name: Example Broker
  email: privacy@example.com
  opt_out_url: https://example.com/optout
  region: us            # us, eu or global
  countries: [DE]       # optional: only people connected to these countries
  category: people-search   # people-search, marketing, background-check, financial-b2b, data-intermediary, device-id-only, requires-id, ai-provider
  b2b: true             # optional: holds people only in their work role; skipped unless options.b2b is on
```

`financial-b2b` covers credit reference, fraud prevention, identity verification and B2B company data, where erasure is usually refused (a request can still get you access or correction). To leave these out, set `options.excluded_categories: [financial-b2b]`.

`id` matches `[A-Za-z0-9][A-Za-z0-9._-]*`; the shipped ids are lowercase and hyphenated. Draft and screenshot files are named from the id lower-cased, with a short hash added when it has capitals.

`countries` is for brokers that hold one market's data (a German or Mexican credit bureau) and ask not to be sent requests from elsewhere. They're skipped for profiles whose `country` is outside the list; `send --broker <id>` overrides that.

**A smaller list.** The full list carries some noise (dead addresses, companies that turn out not to be brokers). The *verified* list holds only confirmed data brokers with a current first-party privacy contact, built from registries and privacy notices across the US, EU, Latin America, New Zealand and Kenya (US entries are also checked against California's registry). It does not promise that a broker acts on a request; `pipeline replies` shows what each one actually does. A weekly CI audit keeps the full list from rotting, clearing dead email domains and opening a PR.

```bash
./delistd send --list verified                   # one run (or options.broker_list: verified)
./delistd send --broker spokeo,pipl              # explicit IDs
./delistd send --region eu --category financial-b2b
./delistd send --exclude broker-id --status never
```

`--broker`, `--region`, `--category` and `--exclude` repeat or take commas. `--status eligible` (the default) skips brokers still inside their resend wait (31 days without a reply, 180 once confirmed or no data held, 25 after a bounce); `never`, `failed` and `all` select by history. The web Brokers page has the same filters.

## The To do page

The To do page (or `delistd pipeline tasks`) lists what needs you: forms, confirmation links, CAPTCHAs, replies to review and batches an AI agent prepared. The number in the menu is how many wait. Its **Replies** tab lists every reply, with a filter by type and a search over broker names, subjects and saved email bodies. **Inbox tools** at the bottom of the page scans your inbox, reads saved replies again, checks for bounces and finds replies that match no broker.

Where each request stands is under Brokers → **Requests**, and everything ever sent is under Brokers → **History**. Filters live in the URL, so refresh and back/forward keep them. Clear "no records for you" replies show as **No data held**.
