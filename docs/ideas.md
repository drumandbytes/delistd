# Ideas and parked work

Things worth building that nobody has started. Nothing here is a promise; [roadmap](../site/content/roadmap.md) is the public list. Each entry says why, a rough size and what to check first. Move an entry into code (and delete it here) when it ships. Source: a read-through of another open-source opt-out tool on 2026-12-21, repeated on 2027-01-01; the ideas are re-derived, none of its code or text is reused.

## 1. `checkform`: read a broker form before you open it

Fetch an opt-out form without cookies or personal data and list the fields the page marks required (name, phone, photo ID, an email confirmation step). It never fills in or submits anything. Today `fill` is the only form tool, so you learn a form wants an ID after you've started.

- Same fetch rules as `internal/browser/domain.go` (allowlist, public addresses only, no redirects off the broker's domain).
- Handle the common builders first (OneTrust, Google Forms, plain HTML); say "could not identify a form" rather than guess. Say plainly that JavaScript or later steps may ask for more.
- If the form needs an ID, point at the existing `requires-id` category and the written-request route.
- Size: medium. Approved in principle, not started.

## 2. Answer the broker's reply, with a refusal ladder

Delistd classifies replies (`rejected`, `form_required`, "wants ID", "wants details") but writes nothing back, except `adidreply` for ad-ID requests. The follow-up letter (`options.followup`) is for silence only.

Proposal: one drafted answer per reply type (declines to send ID, declines extra details, asks for a written route when a form demands ID), then, on a second refusal, one final notice with a short deadline, then the existing `complaint`.

- Reuse the `adidreply` pattern: recipient guard (the broker's listed address or its own domain, never no-reply or free mail), claim-before-send row, one send per request and reply type.
- Draft only; never auto-send ([AGENTS.md](../AGENTS.md) safety rules).
- The legal deadline is one month (GDPR Art. 12(3)); a shorter final-notice date is a courtesy and the letter must say so.
- Cost is mostly translation: roughly three new letters in every language the follow-up exists in, plus golden-test updates.
- A broken form or an expired verification link is the same ladder entered from the form side; fold it in rather than building separate commands.

## 3. Per-broker reply addresses (plus-addressing)

Use `you+<broker-id>@provider` as the reply address so a broker that leaks or resells your address is identifiable.

- Works on Gmail, Outlook and Fastmail; Yahoo does not support it; iCloud unchecked.
- The broker looks you up by the address it holds, so the letter must still list the real address(es); the alias can only be the reply address. Some forms reject `+`.
- Needs a profile setting, one template field, and matching inbound mail by its `To` address. A few days of work.
- Alias services (SimpleLogin and similar) need an API key, a paid plan to send, and reverse-alias handling. Not worth it for now.
- Related: issue #489 (`bcc_self` follow-ups).

## 4. Public provenance table, and the 4.0 data package

Export one row per broker: name, id, method, markets, registry or evidence URL, date checked. `brokers.yaml` already carries `sources:` and `researched:`, so this is a generated view (useful for the "1,400+" claim and for reviewers).

Splitting the data into its own package, updated separately from the tool, is a 4.0 change: `brokers.yaml` is a stable surface ([stability.md](stability.md)).

## 5. One-click sign-in in an App Store app

- **Microsoft:** no blocker. The existing publisher-verified registration ([oauth-app.md](oauth-app.md)) works in a sandboxed app; the sign-in step needs a network entitlement or a redirect setting.
- **Google:** the device-code flow Delistd uses for Microsoft does not allow Gmail scopes (only sign-in, Drive and YouTube), so it would use the desktop loopback flow with PKCE. IMAP/SMTP needs `https://mail.google.com/`, a restricted scope; `gmail.send` alone is sensitive, not restricted, but cannot read replies.
- Restricted scopes need Google's verification. Google's developer page ties the annual third-party security assessment to apps that access data "from or through a third-party server", which suggests a local-only app is outside it; the help-center page says every restricted-scope app needs it. The two disagree and neither states a cost, so ask Google in writing before committing.
- Until then Gmail works with an app password ([email-providers.md](email-providers.md)). Yahoo and iCloud: probably no open OAuth for mail; unchecked.

## 6. Data leads

Brokers other lists have and `brokers.yaml` does not: [broker-leads.md](broker-leads.md). Registry coverage is already close to complete (California checked against the live registry on 2026-12-21: no gaps; Oregon and Texas rows remain unchecked).

## 7. Match every address at a domain only you use

Some people give each company its own address at their own domain. Listing them all is impractical, so the letter could also ask for records under any address ending in that domain.

- One optional profile setting, one sentence in every letter and language. Refuse shared mail domains (gmail.com and the like), and warn that anyone else with an address there would be covered too.
- It tells every broker the domain. Many can only search exact addresses, so the known ones must still be listed.
- Size: small in code; the cost is the sentence in every letter.

## 8. What to do about leftover search results

After a people-search page is gone, search engines can keep showing the old snippet. A short guide, linked from a confirmed removal, could say how to ask Google and Bing to refresh it.

- Check each engine's current form first. Docs and site text only, in every language.

## Not doing

Star-request copy and upsell text in the README; a multi-backend mail layer beyond what exists (Outlook OAuth, app passwords); a second MCP server (`delistd mcp` covers it).
