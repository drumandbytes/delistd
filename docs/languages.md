# Languages

Delistd has four separate kinds of text, and each has its own language rules. All translations were drafted by AI without review by native speakers; wording is not covered by [stability.md](stability.md).

## The web UI

35 languages: English plus 34 others. English is the source text.

| | |
|---|---|
| Western and Northern Europe | Dansk (`da`), Deutsch (`de`), Español (`es`), Français (`fr`), Íslenska (`is`), Italiano (`it`), Nederlands (`nl`), Norsk (`no`), Português (`pt`), Suomi (`fi`), Svenska (`sv`) |
| Central and Eastern Europe | Български (`bg`), Čeština (`cs`), Eesti (`et`), Ελληνικά (`el`), Hrvatski (`hr`), Latviešu (`lv`), Lietuvių (`lt`), Magyar (`hu`), Polski (`pl`), Română (`ro`), Русский (`ru`), Slovenčina (`sk`), Slovenščina (`sl`) |
| Elsewhere | العربية (`ar`), Bahasa Indonesia (`id`), Bahasa Melayu (`ms`), 日本語 (`ja`), 한국어 (`ko`), Español (Latinoamérica) (`es-419`), Português (Brasil) (`pt-br`), Türkçe (`tr`), Tiếng Việt (`vi`), 中文 (`zh`) |

The language is the footer picker's choice (saved in a cookie), else the browser's `Accept-Language`, else English. Country names and dates follow the language. A string missing from a catalog shows in English. Error messages sent as plain text and messages shown by scripts stay English. How the translation works is in [architecture.md](architecture.md#web-ui-languages).

The command line is English only.

## Removal letters

The `gdpr` template, and its `gdpr-followup` letter for a broker that never replied (`options.followup`), exist in English and 23 translations: Czech, Danish, German, Spanish, Estonian, Finnish, French, Italian, Dutch, Norwegian, Polish, Portuguese, Slovak, Swedish, Bulgarian, Greek, Croatian, Hungarian, Lithuanian, Latvian, Romanian, Slovenian and Icelandic. A broker entry with a `language:` code (for example `language: de` on a German credit bureau) gets the matching translation; every other broker gets English. Each translation keeps the same fields as the English letter and says that a reply in that language or English is fine. The language that was sent is stored with the request, so `export` and the reconstruction on the Brokers page show the right letter. The letter that declines to send an ID document (`gdpr-idrefusal`) has the same 23 translations. The `ukgdpr-followup`, `ukgdpr-idrefusal` and `privacyau-followup` letters are English only and `kvkk-followup` is Turkish only; none has translations.

The `ccpa`, `cpa`, `generic` and `ai-provider` letters (the last goes to AI companies, for every profile and language), custom templates and the website's guide pages are English only. `ukgdpr` (UK GDPR) is English only. The other local-law letters are written in the language of their country: `lgpd` in Brazilian Portuguese, `lfpdppp` and `lpdp` in Spanish, `popia`, `pdpasg`, `pdpohk` and `privacyau` in English, `appi` in Japanese, `pipa` in Korean, `kvkk` in Turkish, `fz152` in Russian, `pipl` in Simplified Chinese, `pdpatw` in Traditional Chinese, `pdpams` in Malay, `uupdp` in Indonesian, `pdplvn` in Vietnamese and `pdplsa`, `pdplae` and `pdpleg` in Arabic (none reviewed by a native speaker or a local lawyer). See [templates.md](templates.md).

## Complaint letters

`delistd complaint` (History, Complaint letters in the web UI) writes the Article 77 complaint in the language of the authority it goes to. There are 24 languages: English, Bulgarian, Croatian, Czech, Danish, Dutch, Estonian, Finnish, French, German, Greek, Hungarian, Icelandic, Italian, Latvian, Lithuanian, Norwegian, Polish, Portuguese, Romanian, Slovak, Slovenian, Spanish and Swedish. Belgium and Switzerland fall back to English because they are multilingual. `--lang xx` picks a language, `--lang en` forces English. A profile in Brazil, Mexico, Argentina, South Africa, Japan, South Korea, Turkey, Russia, mainland China, Malaysia, Vietnam, Saudi Arabia, the United Arab Emirates, Egypt or Australia has a separate complaint letter, chosen by the template the request used. Authorities may not accept every language: check the authority's site and send the English version if in doubt.

## The website and docs

delistd.dev is built in 35 languages. Translated pages carry the home page, the FAQ, the guides and the getting-started guide. Five docs have translations under `docs/i18n/<lang>/`: getting-started, commands, multi-profile, broker-replies and stability. English is the source: when the English text changes, the translated pages lag until someone updates them.

## Adding or fixing a language

- UI: add `internal/i18n/catalogs/<lang>.json` and an entry in `Names`; `TestCatalogsComplete` lists missing keys.
- Letter: write `gdpr.<lang>.tmpl` with the same field blocks as English, add its subject to `subjects` in `internal/template/template.go`, and tag brokers with `language: <lang>`.
- Complaint: add `complaint.<lang>.tmpl` and map the authority's country code to it in `internal/complaint/complaint.go`.
