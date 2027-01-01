---
title: "Delistd vs paid and open-source removal tools"
wide: true
last_checked: 2026-12-03
oss_checked: 2026-12-21
description: "Delistd compared with Incogni, DeleteMe, Optery and other paid services, plus open-source tools: price, who sends requests, where your details are held."
faq:
  - q: "Is there a free alternative to Incogni or DeleteMe?"
    a: "Delistd is free and open source (MIT). It sends GDPR and CCPA removal requests to the brokers in its list from your own email account, so no third party holds your details. You do the setup and handle replies that need action, and it does not scan the web for where your data appears."
  - q: "Are the broker counts of these services comparable?"
    a: "No. Each service counts something different: sites it covers, people-search sites only, sites it can search for, or brokers in a list. The comparison table below says what each figure counts, and none of them are the same measure as Delistd's list of 1,642 brokers."
  - q: "Do I need to give Incogni, DeleteMe, Optery or Privacy Bee my personal details?"
    a: "Yes. To find and remove your records, each service collects identifiers such as your name, address and date of birth, and acts for you through an authorization you sign or accept. Delistd keeps your profile on your own machine instead."
  - q: "Are there other open-source tools for removing your data from brokers?"
    a: "Yes. f*ck data brokers is a Python tool that sends requests from your own mailbox, and OpenOptOut is a self-hosted web platform that submits opt-out forms itself and scans for your listings. They make different trade-offs from Delistd; the open-source table below sets out the differences."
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
| **Delistd** | Free, MIT licence | You, from your own email account | 1,642 brokers in a public list; it emails over 750 of them with the whole list selected | On your machine only | Not applicable |

Counts are vendor claims and are not the same measure. Delistd's 1,642 is a list you can read, and 1,088 of those brokers have an email address. How many it emails depends on your country, because brokers that only handle other countries are skipped, and so are companies that hold only work contact details unless you turn them on: 761 to 806 with the whole list selected (1 January 2027). It links over 200 more opt-out forms that you complete yourself.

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

## Open-source alternatives: f*ck data brokers and OpenOptOut compared {#open-source-tools}

Paid services are not the only alternative. These are the other open-source tools in this area, read from each project's own README, licence and package files on 21 December 2026. They differ in how you run them and what they do for you, so none is a drop-in replacement for another. Coverage figures are each project's own and count different things.

| | Delistd | [f*ck data brokers](https://github.com/gary23w/f-ck_data_brokers) | [OpenOptOut](https://github.com/rlnunez/OpenOptOut) |
|---|---|---|---|
| Runs as | One Go binary: command line plus a local web UI | One Python file or `pip` package, with a menu and commands; no dependencies | A self-hosted web app (Docker Compose or native install) with a browser-automation worker |
| Licence | MIT | MIT | AGPL-3.0 |
| Who sends the requests | You, from your own mailbox | You, from your own mailbox, or by pasting into pages it prepares for you | The platform, through form specs and plugins run by a browser worker; email is used to track confirmations |
| Scans for your listings | No | No | Yes ("broker discovery") |
| What its coverage number counts | 1,642 brokers in a public list; it emails over 750 of them with the whole list selected | The README gives "600 and more", "more than 700" and "nearly 900"; its data files also list platforms and apps | 80 built-in broker modules, extendable with plugins |
| Letters and law | GDPR, UK GDPR, CCPA and other templates, in the broker's language where a translation exists | Letters under the law where you live (it lists GDPR, UK GDPR and others) | GDPR, UK GDPR, CCPA, LGPD and PIPEDA letters, in 17 language packs |
| Agent support | A local MCP server | A stdio MCP server | None found |
| Aimed at | One person or household, EU/EEA first | One person, many jurisdictions; its broker list comes from US registries | Families, and institutions such as libraries and schools |
| Paid option from the same author | Optional [paid setup](/support/) | A hosted paid service, "Agent Garrett", is promoted in its README | None found |

Counts are not the same measure. Delistd's 1,642 is a list you can read; f*ck data brokers counts registry entries and platforms; OpenOptOut counts modules that can submit a form.

### Where each open-source tool is stronger

- **OpenOptOut** scans for your listings and submits forms for you, which Delistd does not. It also has multi-user roles and single sign-on for families and organizations. It is heavier to run: a Docker stack or a server install.
- **f*ck data brokers** is the lightest to start: download one Python file and run it. For forms it prepares what to paste and leaves the CAPTCHA and submit to you.
- **Delistd** is the one built around the EU/EEA first, with a web UI in 35 languages, a reply classifier and an evidence export for a complaint to your data protection authority.

None of the three guarantees a broker will comply, and none replaces reading what a broker answers. Facts change quickly in young projects: if something here is out of date, [open an issue](https://github.com/drumandbytes/delistd/issues).

## Which should you choose?

- **A paid service** if you want it handled for you, you would rather not manage replies, or you want scans and a support team.
- **Delistd** if you would rather keep your details on your own machine, you can do a small amount of setup, or you are in the EU/EEA and want requests under your own name with an evidence trail.
- **Both.** Nothing stops you running Delistd for brokers a service does not cover.
- **Another open-source tool** if you want scans and automatic form filling ([OpenOptOut](https://github.com/rlnunez/OpenOptOut)) or a single Python file ([f*ck data brokers](https://github.com/gary23w/f-ck_data_brokers)). See the [open-source table](#open-source-tools).

[Get started](https://github.com/drumandbytes/delistd#quick-start) or browse the [broker directory](/brokers/).
