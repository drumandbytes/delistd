---
title: "Questions and answers"
description: "Plain answers about Delistd: what it does, what it needs from you, where your data goes, what to expect from brokers, and what to prepare for a paid setup session."
---

## The basics

### What does Delistd do?

It sends data removal requests to the data brokers in its list, from your own email account, worded for where you live (GDPR Article 17 for the EU, UK and EEA; CCPA for California). It reads the replies, sorts them, and tells you which ones need something from you. It keeps a record of what was sent and when.

### Is it really free?

Yes. The tool, the broker list and the docs are MIT licensed. [Paid setup help](/support/) exists for people who would rather not do it alone, and nothing in the tool is held back for customers.

### Where does my data go?

Your details stay on your computer until you send them to a broker. The requests go from your mail account to the brokers. Nothing goes to the Delistd project: no account, no sync, no telemetry. The [privacy page](/privacy/) has the details.

### Do I need to be technical?

No. The [step-by-step guide](/docs/) is written for people who have never used a command line, and takes about 15 minutes. If you would rather have someone with you, see [paid setup](/support/).

## What it needs

### What do I need?

A computer running macOS, Windows or Linux (it is not a phone app), an email address to send from, and your name and, ideally, your postal address, because brokers match requests to records using them.

### Why an app password and not my normal password?

An app password is a separate, 16-character password your provider makes for one app. It can send and read mail only, and you can delete it at any time. Your real password is never given to Delistd. Gmail, iCloud and Fastmail work this way; Outlook.com, Hotmail and Live use a Microsoft sign-in; Proton Mail needs its Bridge app.

### Should I use my main email address?

You can, but a dedicated address for removal requests keeps replies and any new spam away from your main inbox. We recommend one, and we create it with you in a setup session if you like.

### I don't want to give any tool access to my email.

Then use the "send them yourself" option. Delistd prepares each email and you send it from your own mail app, then mark it as sent. It is slower, which is why many people hand-send a few and let Delistd send the rest.

## What to expect

### Will brokers delete everything?

Not all of them, and nobody can promise they will. Some act quickly, some ask for a form or ID, some never reply. Delistd records what each one answered and re-sends on a schedule, because brokers re-list people. If a broker ignores the deadline, the export report is your evidence for a complaint to your data protection authority. See [when a broker ignores you](/guides/when-a-broker-ignores-you/).

### How long does it take?

Under GDPR a broker must answer within a month, which can be extended in complex cases. California's law allows 45 days. Replies arrive over weeks, so expect to re-send.

### Does Delistd find where my data is?

No. It sends requests to the brokers in its list that match your country and settings. It does not search the web for your details or know which brokers hold them, so many will reply that they hold nothing, and each of them has then seen the details in your letter. Before your first send it shows how many companies that is and lets you narrow it. It cannot verify that a broker really deleted anything, only record what they said.

## The list and the letters

### How many brokers are in the list?

Over 1,300: 1,371 entries at version 3.7. 1,093 have an email address Delistd sends to. 278 have none: 229 of those have an opt-out form you complete yourself, and 49 have no working route today. About 260 entries hold one country's data and are skipped for profiles in other countries. A smaller hand-checked list of 81 brokers is available through `send --list verified`. The [broker directory](/brokers/) shows every one.

### Which letter is sent?

The one for your country: the GDPR letter for the EU, EEA and UK, with your chosen template otherwise. California and Colorado have their own (CCPA and the Colorado Privacy Act), and each of the 19 countries with a local data-protection law, from Brazil, Mexico and Argentina to Japan, Turkey, Saudi Arabia and Singapore, gets a letter for its own law. See [letters and authorities](/templates/).

### Which languages does it support?

The interface comes in 35 languages. GDPR letters go out in the broker's language where a translation exists (24 languages including English), and complaint letters are written in 24. See [languages](/languages/).

### Who do I complain to if a broker ignores me?

Your data protection authority. Delistd lists 61 worldwide, and `delistd export` and `delistd complaint` use the one for your country. See [when a broker ignores you](/guides/when-a-broker-ignores-you/).

### Can I trust a reply that says my data was deleted?

Only as far as the sender can be checked. A reply that claims success or "no data held" is trusted to change your status only if the receiving mail server vouched for the sender or the reply quotes your message. Otherwise Delistd keeps it, flags it for you to read and leaves the status alone. It also cannot confirm that a broker really deleted anything.

### Is there a limit on how many emails it sends?

Yes. 450 per rolling 24 hours by default, counted for the whole mailbox, so two profiles sending from one account share it. Brokers still inside their wait are skipped (31 days if they have not replied, 180 if they confirmed deletion or hold no data), and re-running `delistd send` carries on where it stopped.

### Why did a list update get refused?

A broker list update in which more than 20% of the entries changed their email address, opt-out link or website, or were added or removed, is refused, because the list decides where your personal data is mailed. If you expect it (a large legitimate update counts), run `delistd update-brokers --force`; the web button never forces.

## Accounts you delete yourself

### Does Delistd delete my Facebook, Amazon or Spotify account?

No. Those services don't take removal emails. The [account checklist](/accounts/) has 1,589 services with the page where you delete the account or ask for your data to be erased, by category and country. You open each link yourself.

### Can it email a service for me?

For ten services whose own page says to email a request, yes, but only if you turn it on (Settings, Account Checklist), only for accounts you marked as yours, and only after you read and send the draft. The address is fixed from the checklist, a service gets at most one email per 25 days, and automation never sends them. Replies are matched to the account and shown there.

### What happens to those replies in my inbox?

You choose: file them in the Delistd folder (the default), mark them read, label them in Gmail and leave them in the inbox, or leave them alone.

## Security

### Is the web interface safe to leave running?

It listens on localhost only and has no login, so keep it that way. Mail passwords are encrypted with a key tied to your machine and can be locked behind a passphrase. The [security page](/security/) explains what is stored and what each check does.

## Paid setup sessions

### What do I need ready for a session?

- A computer you can install software on (macOS, Linux or Windows).
- An email account you are happy to dedicate to removal requests, or we create one together.
- Your phone, if your email provider sends a code when you sign in.
- Your name and the postal address you want brokers to use.

You do not need an ID document or any technical knowledge.

### What do you see and keep?

During the session we can see your screen. Nothing is recorded. You type your mailbox password yourself on your own machine, and we never receive it or keep any access afterwards.

### How do I book, pay and change a booking?

You get a quote with the final price, then we agree a slot by email and you pay by card. Slots are offered at least 24 hours ahead. Anything sooner is only by agreement, for an extra €10. You can move a session free of charge with 24 hours' notice. The full wording is in the [terms](/support/terms/).

### Do you offer a hosted version?

No. A hosted copy would mean holding your mailbox credentials and personal details, so it runs on your own machine.

Something missing from this page, or a few words on how Delistd worked for you? Use the [feedback form on GitHub](https://github.com/drumandbytes/delistd/issues/new?template=feedback.yml), or just write to [{{< param supportEmail >}}](mailto:{{< param supportEmail >}}) if you don't use GitHub.
