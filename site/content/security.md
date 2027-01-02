---
title: "Security and privacy model"
description: "What Delistd stores, what leaves your computer, how mail passwords are protected, and the checks it applies to broker replies, links and list updates."
---

Delistd runs on your own computer. This page says what it keeps, what it sends and how it treats input it cannot trust. The checks described are in the code.

## What leaves your computer

- The removal emails go from your mail account to the brokers. Delistd reads replies with a login to your own mailbox. If you turn on copies (off by default), each email also goes to your own address.
- Opt-out forms and confirmation links open on the broker's own website.
- GitHub receives a request for the public broker list when you ask for an update. None of your details are sent. If you turn on the notice about new lists (off by default), Delistd also asks once a day. An AI assistant connected to Delistd can also ask.
- Outlook.com accounts sign in with Microsoft directly.
- Nothing goes to the Delistd project. There is no account, sync or telemetry.

## What is stored

Your profile, settings and history are files under `~/.delistd`. The config file is readable only by you. Mail passwords are encrypted with a key tied to your machine and user, so a copied file does not work elsewhere. You can add a passphrase, after which the passwords cannot be decrypted without it; there is no recovery if you forget it. Your marks on the account deletion checklist are kept in the history database and never in the config file.

## The web interface

It listens on localhost only and has no login. It rejects requests for other host names and requests started by other websites. If you run it in a container, publish the port to `127.0.0.1` only.

## Replies are untrusted

- A reply that reads as "done" or "we hold no data on you" is trusted to change a request's status only when the receiving mail server vouched for the sender (a passing DMARC or DKIM result) or the reply quotes the message you sent. Otherwise it is kept for you to read and flagged for review.
- A bounce notice with no such proof is never used to remove a broker's address automatically.
- With several profiles on one mailbox, a reply is filed under the profile whose message it quotes.
- Confirmation links are opened only if they use `https`, point at the sending broker's own domain and stay there through every redirect. Forms are filled only on the broker's own `https` pages.

## The broker list

Updates are signed. Delistd refuses lists that are not signed with its key, and this check cannot be turned off. The list decides where your data is mailed. An update is validated before it replaces anything, and Delistd refuses an update in which more than 20% of the existing brokers changed their email address, opt-out link or website (or were added or removed) unless you pass `--force`. After you upgrade Delistd, the list built into the new version wins over an older download until you update again.

## Sending limits

The daily limit (450 by default) is counted for the whole mailbox: profiles that send from the same account share it, and so do account deletion emails. Delistd stops after three authentication failures in a row.

Full detail is in the [security documentation](https://github.com/drumandbytes/delistd/blob/main/docs/security.md). To report a problem, open a [GitHub issue](https://github.com/drumandbytes/delistd/issues) or write to {{< param supportEmail >}}.

## Reporting a vulnerability

Don't open a public issue for a security vulnerability. Use [private vulnerability reporting](https://github.com/drumandbytes/delistd/security/advisories/new) on GitHub, or email contact@drumandbytes.com. You get an acknowledgement within 5 working days and an initial assessment within 10. Fixes are credited in the release notes. The full policy is in the [Drumandbytes security policy](https://github.com/drumandbytes/.github/blob/main/SECURITY.md). Never include a password or token.
