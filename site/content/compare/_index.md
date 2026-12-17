---
title: "Delistd vs paid data removal services compared"
wide: true
last_checked: 2026-12-03
description: "Delistd compared with Incogni, DeleteMe, Optery, Privacy Bee and six more: price, who sends the requests, where your details are held, what each count means."
faq:
  - q: "Is there a free alternative to Incogni or DeleteMe?"
    a: "Delistd is free and open source (MIT). It sends GDPR and CCPA removal requests to the brokers in its list from your own email account, so no third party holds your details. You do the setup and handle replies that need action, and it does not scan the web for where your data appears."
  - q: "Are the broker counts of these services comparable?"
    a: "No. Each service counts something different: sites it covers, people-search sites only, sites it can search for, or brokers in a list. The comparison table below says what each figure counts, and none of them are the same measure as Delistd's list of 1,346 brokers."
  - q: "Do I need to give Incogni, DeleteMe, Optery or Privacy Bee my personal details?"
    a: "Yes. To find and remove your records, each service collects identifiers such as your name, address and date of birth, and acts for you through an authorization you sign or accept. Delistd keeps your profile on your own machine instead."
---

*Written by the maker of Delistd. Vendor facts were read from each vendor's own pricing, terms and privacy pages on 3 December 2026 (links on each page). Prices and features change, so confirm them before you buy. If something here is wrong, [open an issue](https://github.com/drumandbytes/delistd/issues) and it will be fixed.*

[Incogni](/compare/incogni/), [DeleteMe](/compare/deleteme/), [Optery](/compare/optery/) and [Privacy Bee](/compare/privacy-bee/) are services that remove your data for you. [OneRep](/compare/onerep/), [Kanary](/compare/kanary/), [EasyOptOuts](/compare/easyoptouts/) and [PrivacyDuck](/compare/privacyduck/) do the same, and [Aura](/compare/aura/) and [Cloaked](/compare/cloaked/) include removal in a wider security bundle. Delistd is a tool you run yourself that sends the same kind of requests from your own mailbox. They suit different people: the services sell you time, Delistd keeps your details with you.

## At a glance

Prices are the entry price shown on each vendor's own page on 3 December 2026, in the currency and billing period named. Open a service for the full plans and sources.

| Service | Entry price | Who sends the requests | What its coverage number counts | Where your details are held | Refund |
|---|---|---|---|---|---|
| [Incogni](/compare/incogni/) | €71.88/year, annual billing (euro view) | Incogni, on your behalf | 420+ "data broker sites" | Incogni Inc. (US); EU representative in Amsterdam | 30 days |
| [DeleteMe](/compare/deleteme/) | $129/year, one person (US) | DeleteMe, with a named expert | 969 sites on its list, including some consumer sites | Abine, Inc. | Full before first report, then prorated |
| [Optery](/compare/optery/) | Free tier; paid from $3.99/month | Optery; a human agent on Extended and up | 375+, 550+ or 620+ sites by tier (fewer without "Expanded Reach") | Optery, Inc.; hosted in the US | 30 days |
| [Privacy Bee](/compare/privacy-bee/) | About $8/month, billed annually | Privacy Bee; analysts on Pro and Signature | 577 people-search sites, or 1,386 brokers plus a "185,188 sites supported" figure | Privacy Bee; processed in the US | 30 days on Essentials and Pro |
| [OneRep](/compare/onerep/) | $8.33/month shown | OneRep; a dedicated expert on Pro | 318 public sites; 877 brokers on Pro | Not read | 30 days; 5-day trial |
| [Aura](/compare/aura/) | $12/month, billed annually (security bundle) | Aura | 525+ brokers, as one feature of the bundle | Not read | 60 days on annual plans; 14-day trial |
| [Cloaked](/compare/cloaked/) | $9.99/month, billed $119.99 a year (privacy bundle) | Not stated on the pricing page | 1000+ "data removal sites" | Not read | Cancel anytime; no refund shown |
| [Kanary](/compare/kanary/) | $250/year per account | Kanary, as managed removals | A site list; no count read | Not read | Not shown |
| [EasyOptOuts](/compare/easyoptouts/) | $19.99/year | EasyOptOuts, fully automated | 200+ brokers and people-search sites | Not read | 150 days |
| [PrivacyDuck](/compare/privacyduck/) | $299/year per household | PrivacyDuck staff ("real people") | 400+ brokers and people-search sites | Not read | Not shown |
| **Delistd** | Free, MIT licence | You, from your own email account | 1,346 brokers in a public list; 1,069 have an email address it sends to | On your machine only | Not applicable |

Counts are vendor claims and are not the same measure. Delistd's 1,346 is a list you can read; the 1,069 with an email address are the ones it sends to automatically, 228 more have an opt-out form you complete yourself, and 49 have neither.

## What a paid service gives you

- Your time back. You sign up, they send the requests, chase replies and handle the verification steps.
- Scans. Several of them look for your records first and report what they found. Delistd does not.
- Human help. Custom removals and a support team are part of the higher tiers.

## What it costs you

- Your details live with the service. To find and remove your records it collects your name, address, date of birth and similar identifiers, and you authorize it to act for you. You can read its privacy policy but not inspect how the data is stored or who can access it.
- A subscription. Removals continue only while you keep paying, and each service renews automatically unless you cancel.

## What Delistd gives you

- Custody. Your profile, the brokers you contacted and every reply stay in a local database. There is no account, no server of ours in the path and no telemetry (see the [privacy page](/privacy/)).
- Requests from your own address, worded for where you live: GDPR Article 17 for the EU, UK and EEA, CCPA/CPRA for California.
- Evidence. `delistd export` produces a report of what was sent and when, which you can attach to a complaint to your [data protection authority](/authorities/).
- A list you can read and add to, and no cost.

## What Delistd asks of you

- Setup and follow-up. You create a sending mail account (an app password) and handle the "needs action" items: confirmation links, ID checks and replies that ask a question.
- No scanning. It sends requests to the brokers in its list. It does not search the web for where your data appears and cannot verify that a broker deleted it, only record the reply.
- No guarantee. Brokers decide how they respond. Delistd re-sends after a month without an answer, or six months after a confirmation, because brokers re-list people. Help is community-based on GitHub, with [paid setup](/support/) if you want a person.
- Its own list. 1,346 brokers is large, but it is not the same list as any service above.

## Which should you choose?

- **A paid service** if you want it handled for you, you would rather not manage replies, or you want scans and a support team.
- **Delistd** if you would rather keep your details on your own machine, you can do a small amount of setup, or you are in the EU/EEA and want requests under your own name with an evidence trail.
- **Both.** Nothing stops you running Delistd for brokers a service does not cover.

[Get started](https://github.com/drumandbytes/delistd#quick-start) or browse the [broker directory](/brokers/).
