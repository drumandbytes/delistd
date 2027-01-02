# Email account and sending

How Delistd sends your requests and reads replies, which providers work, and the sending limits.

Delistd sends from your own account over SMTP and can read replies over IMAP. Pick your provider in the wizard (or `delistd init`); it fills in the servers. You enter your address and an **app password**, a separate password your provider generates for apps. Never use your main password.

| Provider | What you need | Notes |
|---|---|---|
| Gmail | [App password](https://myaccount.google.com/apppasswords) (needs 2-Step Verification) | ~500 emails/day ([step by step](getting-started.md#step-2-get-an-app-password-gmail)) |
| Proton Mail | [Proton Mail Bridge](https://proton.me/mail/bridge) on the same machine, paid plan | Use the password Bridge shows; its self-signed certificate is accepted because it only listens on localhost. Proton has hourly and daily sending limits that depend on your account ([details](https://proton.me/support/email-sending-limits)); lower `daily_send_limit` if you hit them |
| Fastmail | App password with IMAP + SMTP | |
| mailbox.org | Application password | |
| Posteo | Your address and password | |
| iCloud Mail | App-specific password | SMTP on port 587 (STARTTLS) |
| Amazon SES | SES SMTP credentials, From address/domain verified in SES | Send-only: monitor replies on a separate mailbox; change the region in the host if yours isn't `eu-west-1` |
| Outlook.com / Hotmail / Live | **Sign in with Microsoft** (OAuth) in setup, or `delistd oauth login` | Microsoft ended password sign-in for personal accounts; see [docs/outlook.md](outlook.md). Microsoft 365 work accounts aren't covered. |
| Anything else | Choose "Other" and enter the SMTP (and optionally IMAP) server | |

Ports 465 (SMTP) and 993 (IMAP) use TLS from the start; any other port must support STARTTLS. Delistd never sends your password unencrypted. Provider missing or broken? [Open a mail provider issue](https://github.com/drumandbytes/delistd/issues/new?template=mail_provider.yml) or [add it](../CONTRIBUTING.md#adding-a-mail-provider).

**Limits.** Delistd caps itself at 450 emails per rolling 24 hours (`options.daily_send_limit`), under Gmail's ~500. Check your provider's cap and lower it if needed; if the provider refuses a send because a cap was hit, Delistd says so (and names the provider) instead of blaming your settings. A run resumes where the last stopped, so re-running `delistd send` until nothing is left is safe. The limit belongs to the mailbox: profiles that send through the same SMTP host and username share one count, and account deletion emails count too ([multi-profile.md](multi-profile.md#history-scoping)). `send` stops after three authentication failures in a row.

**Reading replies.** IMAP connections give up after 30 seconds to connect and 60 seconds per command, and one inbox scan after 5 minutes, so a hung server cannot stall `monitor`, `auto` or the web UI. Replies from a sender no receiving server vouched for are stored for review but do not change a request's status ([broker-replies.md](broker-replies.md)).

**Automation.** `delistd schedule install` has your OS run Delistd every `schedule.interval_hours` hours (6 by default): send to brokers that are due (each re-sent after its wait: 31 days without a reply, 180 once it confirmed or holds no data, within the daily cap) and check the inbox. `delistd schedule status` shows the last run and `delistd schedule remove` undoes it. Settings → Automation in the web UI does the same, including a "run while this app is open" option for systems without launchd or systemd; `delistd auto` loops in the foreground.

**No credentials at all.** Choose "Skip — I'll send the emails myself" in the wizard (or `options.send_mode: manual`). Delistd then never sends anything: the Brokers page offers each ready-to-send email with an "Open in mail app" button and a **Mark sent** button; on the CLI, `delistd draft <broker-id>` prints one email, `delistd draft -o ./out` writes one `.eml` per broker, and `delistd send --manual` walks the list. `delistd mark-sent <broker-id>` records one so `pipeline` and `export` still account for it.

## A copy of each email

Some providers do not put emails that Delistd sends over SMTP in the Sent folder. If yours does not and you want a record in your mailbox, turn on "Send me a copy of each email" in Settings, or run `delistd config set options.bcc_self true`. Each email then also goes to your own sending address. The broker does not see the copy. If your mail server refuses it, the request still goes out and Delistd logs a warning.

The copies arrive in your inbox and stay there: Delistd does not move them or read them as replies. To keep them apart, add a filter at your provider for mail **from** your own address, and move it to a folder of its own. Providers that already keep sent mail, such as Gmail, may show the copy and the sent email as one.

Providers can count each copy towards their sending limit, so the daily limit is halved while this is on. When you turn it off, the full limit applies at once and copies already sent are not counted: wait 24 hours before a large send, or you may pass your provider's cap.
