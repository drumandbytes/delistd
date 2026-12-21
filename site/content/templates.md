---
title: "Request letters and authorities"
description: "The removal letters Delistd sends (GDPR, CCPA, Colorado Privacy Act, generic and twenty local-law letters), the deadline each one cites, and the 61 authorities you can complain to."
---
Delistd sends one of these letters from your own mailbox. The `gdpr` letter is the default. A request remembers the letter it was sent with, so the evidence report later cites the right law and deadline.

| Letter | Law | Deadline used in the evidence report |
|---|---|---|
| GDPR | GDPR Article 17, right to erasure | one month |
| CCPA | California Civil Code § 1798.105 | 45 days |
| CPA | Colorado Privacy Act, C.R.S. § 6-1-1306(1)(d) and the Attorney General's rules | 45 days, extendable once by 45 |
| Generic | GDPR, CCPA/CPRA, VCDPA and CPA together; works anywhere | 30 days requested |
| UK GDPR | UK GDPR Article 17, Articles 12(3) and 12A, Data Protection Act 2018 | one month from the relevant time, extendable by two |
| LGPD | Brazil, art. 18 | 30 days requested |
| LFPDPPP | Mexico, ARCO rights | 30 days requested |
| LPDP | Argentina, Ley 25.326 | 30 days requested |
| POPIA | South Africa, sections 11 and 24 | 30 days requested |
| APPI | Japan, arts. 35 and 36 | 30 days requested |
| PIPA | South Korea, arts. 35 to 37 | 10 days under the Enforcement Decree |
| KVKK | Turkey, arts. 7, 11 and 13 | 30 days |
| 152-FZ | Russia, arts. 14 and 21 | 3 to 30 days by case |
| PIPL | mainland China, arts. 44, 47 and 50 | 30 days requested |
| PDPA | Taiwan, arts. 11 and 13 | 30 days, extendable by 30 |
| PDPA 2010 | Malaysia, s. 38 withdrawal of consent (the Act has no erasure right) | 30 days requested |
| PDPL (UAE) | United Arab Emirates, Decree-Law 45/2021 arts. 15 and 19 | 30 days requested |
| Law 151/2020 | Egypt, arts. 2 and 32 | 6 working days |
| PDPA 2012 | Singapore, s. 16 withdrawal of consent (the Act has no erasure right) | 30 days requested |
| PDPO | Hong Kong, ss. 35G, 35L, 26 and 18 (direct-marketing opt-out and data access request; the Ordinance has no erasure right) | 40 days for the access request |
| Privacy Act 1988 | Australia, APPs 6, 7, 11 and 12 (direct-marketing opt-out, source, access, and destruction of data no longer needed; the Act has no general erasure right) | 30 days requested |
| UU PDP | Indonesia, arts. 8, 43 and 44 | 30 days requested |
| PDP Law | Vietnam, arts. 4 and 14 | 2 working days to reply, 20 days to act, 30 with third parties (Decree 356/2025). The Law reaches foreign controllers only for Vietnamese citizens with an ID certificate |
| PDPL | Saudi Arabia, arts. 4, 5 and 18, Regulations arts. 3 and 8 | 30 days, extendable by 30 |
| Custom | text you write yourself | 30 days requested |

The deadline runs from the first send after a broker's last substantive reply. Automatic resends repeat the request and do not restart it, and neither does a follow-up letter, and a month that runs past the end of a shorter month stops at its last day.

With the `followup` option on (off by default), a GDPR, UK GDPR or Turkish KVKK request that got no reply at all is followed up once after the deadline with a short letter that names the original request, asks for an answer within 14 days and reserves the right to complain, instead of repeating the request. A Turkish (KVKK) profile gets the Turkish follow-up, which asks for an answer within 7 days instead of 14, because the KVKK complaint window closes at day 60. An Australian request is followed up after 30 days with a formal complaint to the company, which the regulator (OAIC) generally requires first; it asks for an answer within 30 days. The GDPR follow-up exists in the same 24 languages as the GDPR letter.

EU and EEA residents use the GDPR letter. A profile in the United Kingdom, Brazil, Mexico, Argentina, South Africa, Japan, South Korea, Turkey, Russia, mainland China, Taiwan, Hong Kong, Australia, Malaysia, Indonesia, Vietnam, Saudi Arabia, the United Arab Emirates, Egypt or Singapore sends its own country's letter automatically, unless you choose to keep the GDPR one. The Colorado letter is picked in Settings. None of the letters has been reviewed by a local lawyer, and none is legal advice.

## Authorities

If a broker misses the deadline or refuses without a valid reason, you can complain to the regulator. Delistd's list has 61 authorities: 30 EU/EEA supervisory authorities, the UK Information Commission (ICO), the US federal FTC, California, Colorado, the other US states, Canada, and 25 more from Switzerland to Thailand. `delistd export` names the one for your country and `delistd complaint` drafts the letter. See the [authorities page](/authorities/), [when a broker ignores you](/guides/when-a-broker-ignores-you/) and the [templates documentation](https://github.com/drumandbytes/delistd/blob/main/docs/templates.md).
