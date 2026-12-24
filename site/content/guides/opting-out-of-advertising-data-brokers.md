---
title: "Opting out of advertising data brokers"
description: "The long tail of adtech and data-append brokers that buy and sell your device IDs and contact details, and why one well-written email covers most of them."
---

Most of the companies in the [broker directory](/brokers/) aren't people-search
sites; they're **advertising and data-append brokers**: they buy, enrich and
resell marketing profiles (interests, purchase intent, approximate location,
household attributes) to advertisers and other data companies.

They rarely have a slick "remove me" page. But the same laws apply, and the same
email works for almost all of them.

## The approach

Send each one a GDPR erasure request (EU/EEA) or a CCPA deletion request
(California). Delistd does this in bulk: that's the point of `delistd send`, or
you can send them by hand with `delistd draft` / `delistd send --manual`.

For a broker where Delistd has no working email on file, check the company's
website for a privacy or "your privacy choices" page; adtech firms in scope for
US state laws increasingly have one.

## What to expect

- Many won't reply at all, but are still required to act.
- Some will say they "don't recognise" you because they key off cookies or
  device IDs, not your name. If you don't carry their tracking identifiers
  (e.g. you block third-party cookies), there may genuinely be nothing linked to
  your name, but the request still forces them to check.
- A few will ask you to use a specific form. Follow it.

## Device and advertising IDs {#device-ids}

Some advertising companies know your phone, TV or browser mainly by an ID number. They do not say they store your name or email address, so Delistd does not email them. You have to act from the device itself, in this order.

1. To have data erased, first open the company's link below on the device or browser concerned. Its form reads the ID there, or asks you to type in your advertising ID.
2. Then stop further tracking. iPhone: Settings → Privacy & Security → Tracking, turn off "Allow Apps to Request to Track". Android: Settings → Privacy → Ads, delete the advertising ID.
3. On a smart TV, turn off ad personalisation and viewing data. In a browser, block third-party cookies and clear the existing ones.

If you delete the ID or cookies first, a company may no longer be able to find the old data. Some companies offer only an opt-out, not erasure.

### Companies

{{< device-id-vendors >}}
