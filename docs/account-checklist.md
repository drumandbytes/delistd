# Account deletion checklist

Most services don't take a removal email. You delete the account, or ask for your data to be deleted, in their own settings or privacy form. The checklist (`data/social.yaml`, 1,589 services in 13 categories: social, messaging, professional, video, community, dating, gaming, streaming, shopping, travel, finance, tools and other) collects those pages. It is a list of links, not legal advice. The pages change, and every entry records when it was last checked and from which sources.

Delistd does not delete anything for you here. Each step is a link you open yourself. The one exception is optional: a few services take deletion requests by email, and for those Delistd can write and send the email for you (see below).

## Using it

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/drumandbytes/delistd/main/.github/images/accounts-dark.webp">
  <img src="https://raw.githubusercontent.com/drumandbytes/delistd/main/.github/images/accounts-light.webp" alt="The Accounts tab: services grouped by category, with My accounts marked" width="800">
</picture>

**Web UI:** the Accounts tab. It shows the popular services for your profile's country, grouped by category. Search or pick a category to reach everything. Services tied to another country come after yours, under "The rest", marked with their countries, so nothing is hidden. "I have an account" and "I deleted it" on a row keep a list under "My accounts".

**CLI:** `delistd social` prints the categories and the popular names. `delistd social <name>` shows the steps in order (export your data, deactivate, delete, request deletion). `--all`, `--category` and `--country` list more; `--mark have|deleted|clear` and `--mine` track your accounts. See [commands.md](commands.md).

## Emailing a service (optional)

A small number of entries carry a verified `email:` address, because the service's own page says to email a request there. For those, and only for accounts you marked "I have an account", Delistd can write the email, let you edit it, and send it from your sending account. It is off until you turn it on: Settings, Account Checklist, "Allow account deletion emails" (`social.email: true`).

- **Web:** a "Write the deletion email" link appears on the row. The page asks for the email or username the account was made with (stored per profile in `history.db`), shows an editable draft, and sends only when you click Send. Without a sending account, or in manual mode, it gives a mail-app link and an "I sent it" button.
- **CLI:** `delistd social <name> --email` prints the draft (`--login` saves the account's login). `--send` sends it after you answer `y`. `--sent` records an email you sent yourself.
- **Limits:** the recipient is always the checklist's address, never typed. A second email to the same service waits 25 days. Account emails count against `daily_send_limit` with the broker emails, and that limit is per mailbox: profiles that send through the same SMTP account share it. `delistd auto` and the schedule never send them. Ten services carry a verified email route today.
- **The draft** is short and neutral. It cites GDPR Article 17 only when the profile's country is in the EU, the EEA or the UK.
- **Replies:** a scan of your inbox (`delistd monitor`, or Scan in the web UI) matches replies to what you sent by the `In-Reply-To` and `References` headers, then by the address you wrote to, then by its domain. A domain-only match is a guess (it may be a newsletter), so it is kept only when it reads like a reply, and it is never moved or marked read. They are classified like broker replies and shown on the account's row and on its email page: waiting, deleted, needs you (a confirmation link or a form), or refused. Delistd shows confirmation links and never opens them. What a scan does with these replies is `inbox.account_replies` (Settings, Account Checklist): `folder` (default) moves them to the archive folder, `read` marks them read in place, `label` adds a Gmail label named like the archive folder and leaves them in the inbox (on a server that isn't Gmail it marks them read), `leave` does nothing. Outlook categories are not supported: they need Microsoft's Graph API and a permission the shared app doesn't have.

### What each mail provider supports

Sending needs SMTP. Everything after that needs inbox monitoring (IMAP) on the mailbox the replies arrive in. "Tested" means the code runs against a test server in `go test`; nothing here has been run against the live provider unless it says so.

| Provider | Send | Read replies | Match by thread, address, domain | Move to folder | Mark read | Label, stays in inbox | Category |
|---|---|---|---|---|---|---|---|
| Gmail (app password) | yes | yes | yes | yes | yes | yes, over IMAP (`X-GM-LABELS`); not yet tried on a live Gmail account | no |
| Outlook.com, Hotmail, Live (OAuth) | yes | yes | yes | yes | yes | no: falls back to mark read | no: needs Microsoft Graph and a permission the shared app lacks |
| Fastmail, iCloud, mailbox.org, Posteo, other IMAP | yes | yes | yes | yes (`MOVE`, or copy and delete) | yes | no: falls back to mark read | no |
| Proton Mail (Bridge) | yes | yes, through Bridge on this machine | yes | yes | yes | no: falls back to mark read | no |
| Amazon SES (send only) | yes | no inbox, so replies are not read | no | no | no | no | no |
| Microsoft 365 work or school | not supported by Delistd | | | | | | |

`inbox.account_replies` picks one of `folder`, `read`, `label` or `leave`.

Only entries whose own page names the address get an `email:` block; a service that also wants ID or a form is not an email route. Details in [Keeping it honest](#keeping-it-honest).

## Scope and country

865 of the 1,589 entries carry `countries:` and apply to people connected to those countries (for example a service that only operates in China). The rest apply everywhere. 100 are marked popular everywhere and 60 are popular in particular countries only. Your profile's country (or `--country`) decides what comes first. `delistd social` with no argument prints the categories with their counts, the popular names for your country and how many more are tied to other countries; `--all` lists everything.

## Choices

In Settings, Account Checklist (or `social:` in `config.yaml`): turn the checklist on or off for both the web UI and the CLI, and pick the categories the default views show. Search, `--all` and `--category` always reach everything. The first time you open the web UI after an upgrade, it asks once whether you want the checklist.

## What is stored where

- Your choices (on or off, categories, account emails, reply handling) are in `config.yaml`.
- Your "have an account" and "deleted" marks, the logins you gave for the draft, the emails you sent and the replies are in `history.db`, per profile. They show where you have accounts, so they never go into the config file. "Clear selected data" in Settings, Danger Zone, deletes them.
- The checklist itself is embedded in the program and is read-only. The web UI is rendered by your own `delistd serve`; nothing is sent anywhere. The checklist is also published as a [browsable page](https://delistd.dev/accounts/).

## Keeping it honest

Entries record only what was actually seen on the service's own pages. A step that could not be read is left out. An entry with no `countries:` applies everywhere; one with `countries:` is shown first to people in those countries and after the rest to everyone else; `regions:` hold routes that differ by country. An `email:` block (`address`, `needs`, `verified`) is added only where the service's own page names the address; `needs` is any of `account_email`, `username`, `phone` or `name`. `popular` and `popular_in` decide what the default view shows. To add or fix a service, [open a social service issue](https://github.com/drumandbytes/delistd/issues/new?template=social_service.yml) or edit `data/social.yaml` and run `go test ./internal/social`.
