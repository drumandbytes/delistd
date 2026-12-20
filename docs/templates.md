# Templates and authorities

## Request templates

`options.template` picks the letter every request uses. A request records the template it was sent with, so the evidence report cites the right law and deadline later.

| Template | Law it cites | Response deadline used by `export` |
|---|---|---|
| `gdpr` (default) | GDPR Article 17, right to erasure | one calendar month (Article 12(3)) |
| `ukgdpr` | UK GDPR Article 17 with Articles 12(3) and 12A and the Data Protection Act 2018 (English) | one month from the Article 12A relevant time, extendable by two |
| `ccpa` | California Consumer Privacy Act, Civil Code § 1798.105 | 45 days |
| `cpa` | Colorado Privacy Act, C.R.S. § 6-1-1306(1)(d), with the Colorado Attorney General's rules (4 CCR 904-3) | 45 days, extendable once by 45 |
| `generic` | GDPR, CCPA/CPRA, VCDPA and CPA together; works anywhere | 30 days requested |
| `lgpd` | Brazil, LGPD art. 18 (Brazilian Portuguese) | 30 days requested |
| `lfpdppp` | Mexico, LFPDPPP ARCO rights (Spanish) | 30 days requested |
| `lpdp` | Argentina, Ley 25.326 art. 16 (Spanish) | 30 days requested |
| `popia` | South Africa, POPIA sections 11 and 24 (English) | 30 days requested |
| `appi` | Japan, APPI arts. 35 and 36 (Japanese) | no statutory period; 30 days requested |
| `pipa` | South Korea, PIPA arts. 35 to 37 (Korean) | 10 days under the Enforcement Decree; 30 days requested |
| `kvkk` | Turkey, KVKK arts. 7, 11 and 13 (Turkish) | 30 days (art. 13(2)) |
| `fz152` | Russia, 152-FZ arts. 14 and 21 (Russian) | 3 to 30 days by case (art. 21) |
| `pipl` | mainland China, PIPL arts. 44, 47 and 50 (Simplified Chinese) | no statutory period; 30 days requested |
| `pdpatw` | Taiwan, PDPA arts. 11 and 13 (Traditional Chinese) | 30 days (art. 13(2)), extendable by 30 |
| `pdpams` | Malaysia, PDPA 2010 s. 38 withdrawal of consent, controller must cease processing (Malay); the Act has no erasure right | no statutory period; 30 days requested |
| `uupdp` | Indonesia, UU PDP arts. 8, 43 and 44 (Indonesian) | no statutory period; 30 days requested |
| `pdplvn` | Vietnam, Law 91/2025/QH15 arts. 4 and 14 (Vietnamese) | Decree 356/2025 art. 5(4): reply in 2 working days, act in 20 days, 30 days if processors or third parties must also erase; reaches foreign controllers only for Vietnamese citizens holding an ID certificate |
| `pdplae` | UAE, Federal Decree-Law 45/2021 arts. 15 and 19 (Arabic) | no statutory period; 30 days requested |
| `pdpohk` | Hong Kong, PDPO (Cap. 486) s. 35G direct-marketing opt-out, s. 35L stop providing data to others for direct marketing, s. 26 and DPP 2(2) erasure of data no longer required, plus a data access request (ss. 18-19) (English); the Ordinance has no general right to erasure | 40 days for the access request (s. 19(1)); none for ss. 35G and 35L |
| `pdpasg` | Singapore, PDPA 2012 s. 16 withdrawal of consent, organisation must cease collecting, using and disclosing, plus s. 25 retention (English); the Act has no erasure right | no statutory period; 30 days requested |
| `pdpleg` | Egypt, Law 151/2020 arts. 2(2)-(3) and 32 (Arabic) | 6 working days (art. 32) |
| `pdplsa` | Saudi Arabia, PDPL arts. 4, 5 and 18 with Implementing Regulations arts. 3 and 8 (Arabic) | 30 days, extendable by 30 (Regulations art. 3) |
| `custom` | whatever you write in `options.custom_template` | 30 days requested |

The deadline runs from the first send after the broker's last substantive reply. An automatic resend after the wait repeats the request and does not restart it. If a reply is followed by a later forced resend, that resend starts its own clock and the broker is not flagged past its deadline until that passes. One month clamps to the end of a shorter month. A localized letter is reconstructed in the report with its send date.

The `cpa` letter asks for deletion, an opt-out of targeted advertising, sale and profiling, a suppression record that holds only the minimum identifiers, and deletion by your processors. It asks the broker to authenticate the request with identifiers it already holds, and, if it declines in whole or part, to state the legal basis, the categories of data not deleted and how to appeal. It is not legal advice.

**Local-law letters.** With `template: gdpr` (the default), a profile whose country is the United Kingdom, Brazil, Mexico, Argentina, South Africa, Japan, South Korea, Turkey, Russia, mainland China, Taiwan, Hong Kong, Malaysia, Indonesia, Vietnam, Saudi Arabia, the United Arab Emirates, Egypt or Singapore sends its own law's letter instead. Set `no_local_law: true` (Settings, "Use my country's own law letter") to keep the GDPR letter. An explicit `ccpa`, `cpa`, `generic`, `custom` or local-law name is never replaced. Every local-law letter except the UK one asks for deletion "to the extent the law applies". None has been reviewed by a local lawyer. The UK letter is the full Article 17 request under UK GDPR.

**California DROP.** California residents should use the state's Delete Request and Opt-out Platform (DROP, [privacy.ca.gov/drop](https://privacy.ca.gov/drop/)) first. It is run by the California Privacy Protection Agency, it is free, and one request reaches the registered data brokers (over 600). Registered brokers have processed requests since 1 August 2026, must process a deletion request within 45 days and check DROP at least every 45 days. A request that cannot be verified is handled as an opt-out. You sign up with the California Identity Gateway on the agency's site. Delistd never submits to DROP or sends it anything. Delistd covers what DROP does not reach: brokers that are not registered, other states, and companies that are not brokers. First-party data and public records stay out of DROP's scope too.

**Minimal details.** `options.minimal_details: true` (Settings, "Send only the details needed to find my records") blanks every profile field except name, email and country before any letter is rendered, so the templates need no change; the optional lines drop out and the existing "If you need anything more to verify my identity or find my records, reply" line stays. It applies to every letter including `custom`, but not to the generated guide pages. The default sends everything you filled in.

**English copy.** A letter written in another language (the `gdpr` and `gdpr-followup` translations chosen by a broker's `language:`, and the complaint letter in the authority's language) can carry the English version of the same letter after the local text, so a recipient who prefers English, or a translation that is not perfect, is covered. It is added by the renderer, not by the `.tmpl` files: the local text, then a line of dashes with "English version", then the English letter rendered from the same data (so `minimal_details` applies to both halves); the subject is `<local subject> / <English subject>`. `options.english_copy` lists the kinds: `removal`, `followup` and `complaint`. It is off by default: with the key absent or empty, letters are exactly as before. Settings has one checkbox per kind.

Never copied: English letters, `ccpa`, `cpa`, `generic`, `custom`, `ukgdpr` and the four local-law letters (`lgpd`, `lfpdppp`, `lpdp`, `popia`, which have no English counterpart) are never copied, and neither are the generated guide pages. History records the template as before (`gdpr.de`); the English half is only in the text. Evidence reports rebuild a sent letter with the current setting.

**Follow-up letters.** With `options.followup: true` (Settings, "Send a follow-up letter when a broker never replies"; off by default), a broker that was sent a `gdpr`, `ukgdpr` or `kvkk` request and has not replied at all gets a short follow-up instead of a repeat of the request, once the statutory deadline has passed (one month, as in the table above). A broker qualifies only when all of these hold: its latest request was sent successfully and is not itself a follow-up, its stage is still "email sent" or "awaiting response", no reply of any kind (even an unclassified one or a bounce) has been stored since, and `now` is past the deadline of that request. The follow-up names the original request by date, says the response period has passed without any reply, asks for an answer and confirmation of erasure within 14 days (or the Article 17(3) exception relied on), asks the broker to treat the email as the request if it never arrived, and reserves the right to complain to the supervisory authority (Article 77; for `ukgdpr`, the Information Commission (ICO), with the Article 12A "relevant time" wording). It carries only name, other names, email, other emails and country, so it needs no `minimal_details` handling and contains none of the phone or date of birth (the Turkish one also prints the postal address when set). The name is the original's with `-followup` added (`gdpr-followup`, `gdpr-followup.de`, `ukgdpr-followup`); it is recorded in history under that name, so `export` cites the original law and deadline and rebuilds the letter with the original's date. A follow-up never restarts the deadline. Only `gdpr` (23 translations), `ukgdpr` and `kvkk` (Turkish: statutory deadline 30 days, asks for an answer within 7 days, reserves the KVKK article 14 complaint, adds the ID number and nationality only when `national_id` and `nationality` are set and the postal address when the profile has one, as the Tebliğ art. 5(2)(c) asks; sent only up to day 53 after the original, because the art. 14 complaint window closes at day 60, and later the plain `kvkk` request goes out again) have one: `ccpa`, `cpa`, `generic`, the other local-law letters and `custom` still repeat the request. Each unanswered request is followed up once. A broker that stays silent after the follow-up waits `options.resend_after_days` (180 days by default) before the next request goes out, not 31, since further silence is a matter for `delistd complaint`. Naming a broker with `--broker`, `--resend` and the manual flows (`draft`, `send --manual`, `mark-sent`, the broker Email page) use the same choice; a reply of any kind, or `options.followup: false`, brings back the plain request.

**Localized GDPR letters.** 23 translations of `gdpr` (and of `gdpr-followup`) are picked by a broker's `language:` field: [languages.md](languages.md#removal-letters).

**Custom templates.** `template: custom` with `custom_template: |` takes a Go text template. An optional first line `Subject: ...` sets the subject. The fields are `FullName`, `FirstName`, `LastName`, `Email`, `Address`, `City`, `State`, `ZipCode`, `Country`, `Phone`, `DateOfBirth`, `OtherNames`, `OtherEmails`, `OtherAddresses`, `OtherPhones`, `BrokerName`, `BrokerEmail`, `BrokerWebsite`, `BrokerOptOut`, `Date`, `Year` and `Month`; wrap optional ones in `{{if}}` as the built-in letters do. Settings has a "Custom template text" box. Preview with `delistd draft <broker-id>`.

Which to pick: EU and EEA residents use `gdpr`, UK residents get `ukgdpr` automatically; California residents `ccpa`; Colorado residents `cpa`; Brazil, Mexico, Argentina, South Africa, Japan, South Korea, Turkey, Russia, mainland China, Taiwan, Hong Kong, Malaysia, Indonesia, Vietnam, Saudi Arabia, the United Arab Emirates, Egypt and Singapore get their own automatically too; everyone else `generic`. [EU-NOTES.md](../EU-NOTES.md) covers the EU side.

## Authorities

`data/authorities.yaml` lists 61 privacy and data-protection authorities: 30 EU/EEA supervisory authorities (from the EDPB members list), the UK Information Commission (ICO), five North America entries (US federal FTC, California CPPA, Colorado Attorney General, other US states, Canada OPC) and 25 more across the rest of the world (Switzerland, Australia, New Zealand, Brazil, Japan, South Korea, Singapore, South Africa, Argentina, India, Israel, Kenya, Nigeria, Thailand, Turkey, Russia, mainland China, Taiwan, Hong Kong, Indonesia, Malaysia, Vietnam, the United Arab Emirates, Saudi Arabia, Egypt). Each entry has the authority's name, acronym, its own website and, outside the EU, the law that applies.

Where it is used:

- `delistd export` names the authority for your profile's `country`. A Colorado profile, or a `cpa` request, names the Colorado Attorney General.
- `delistd complaint` writes an Article 77 letter for GDPR and UK GDPR authorities, in the authority's language ([languages.md](languages.md#complaint-letters)), plus separate letters to ANPD, SABG (Mexico), AAIP, the South African Information Regulator, the Japanese PPC (which takes complaints by telephone only, so that file is notes to read out on the call, not a letter to send), the Korean PIPC, the Turkish KVKK Board, Roskomnadzor and the Chinese CAC, the Malaysian JPDP, the Vietnamese Ministry of Public Security and the UAE Data Office SDAIA and the Egyptian PDPC for requests sent with a local-law letter.
- The website renders the table at [delistd.dev/authorities](https://delistd.dev/authorities/).

Links move; re-check before relying on them. To fix or add an entry, edit `data/authorities.yaml` or open an issue.
