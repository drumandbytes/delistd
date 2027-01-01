# Broker leads

Companies another open-source opt-out list had that `data/brokers.yaml` lacked on 2026-12-21, and what happened to each. Matching was by domain and name, so treat a row as a lead, not a fact. Add an entry only after the steps in [auditing.md](auditing.md#growing-the-broker-list-from-state-registries); delete a row once it is added or ruled out.

**Done on 2026-12-21:** 69 entries added (1,385 to 1,454). Each address was read on the company's own site (the exact page is in the entry's `notes:`). A country scope was kept only where the company's own privacy pages cite that country's law. Sale or rental of personal data was checked by keyword on the cited evidence pages, not read in full. California was checked against the live registry CSV with `scripts/import-registries`: no gaps.

## Left out until one more fact is found

- **No country statement on its own pages (scope unknown, so adding it unscoped would mail every profile):** Justdial (India), List SA (South Africa), Person Lookup (Australia), iD4me (Australia/NZ), Dateas (Argentina/Paraguay). Address and form are confirmed for each; find a page that names the market, then add with `countries:`.
- **No evidence it holds personal profiles:** B2BHint (company data lookup; contact hello@b2bhint.com).
- **Address not on its own pages:** Added: Aimon (dpo@aimon.it, privacy PDF), Clever Big Data (dpo@ on its privacy policy), Kerko (info@ on its privacy policy). Still open: Leadit Online Nordic (its policy names no address or form) and Local Crime News (unreachable headless, in the browser pane and over the US VPN; the domain no longer resolves).

## Could not be read from here

CourtRec, PropertyRec, PropertyRecord, PublicRecords.info and PublicRecords.us were behind a CloudFront country block; read from a US connection on 2026-12-21 and added as form-only entries (the only mailbox on their pages is for disability access). Drunk Drivers (form only) and Beacon Territory (privacy@ plus form) were read after the Cloudflare check was passed in a browser and added. Riesgo Online (info@riesgoonline.com, Argentine Law 25.326) was read in a real Chrome and added. A third-party guide is not a source.

## Oregon and Texas registry rows not added

Registry registration proves broker status, so only the channel is missing.

- **Added:** Bright Policy, Atmospherik, Always On Data, Deimos Signals, ZEIL, Evolve Commercial Development Group (as REQeV, support@reqev.com), Vanguard AI (as ElectHQ, legal@vanguardai.net), and Accès Crédit from the Quebec register.
- **Already listed:** Windfall, Yobi, Wealthfeed, Disco Technology, WINR Data.
- **Left out:** Vistaview (only privacy address is in SMS help text; a real-estate app), Worldwide Information (support@ only), PeekYou (its opt-out page now shows a lawsuit domain notice, not a form), Trelize, Validinfo and Infocrédit (no address or form on the pages read), Blue Data (only an aol.com mailbox for rights requests; unsubscribe@ is for email only), Postalytics (not a broker).
- **Still open:** Venpath, Institute for Police Conduct and RMT Labs (site did not load; worth trying in a browser). Venpath publishes an opt-out form: find its exact URL and add it as a form-only entry.

## Not added on purpose

Phone carriers (13: an opt-out of data sharing, not erasure), about 129 account platforms (belong in `data/social.yaml`), 16 China/Hong Kong/Taiwan services (outside the current focus), JJGarrett Holdings (its policy says it does not sell), Disco and WINR (cookie sharing only), and Happydemics (ad-effectiveness surveys; added 2026-12-22 and removed 2026-12-28 after its data protection officer wrote that it is not a data broker, and its policy names contact details only for website visitors and leads).

## Second look at the other opt-out list (2027-01-01)

Compared again with the same open-source list, by domain and name. Not checked yet, so these are leads, not facts:

- **DACH list sellers and lead generators:** Address-Base, adpublisher, cohaga, Hofstetter Partners Direct, Inside Lead, interfon adress, orthdirekt, REXAGO, TT Online Marketing, vitalox, VSG Direktwerbung.
- **France:** Live Data Solutions, myLIST, Wellpack, and mail-order or press companies that rent out customer files (Damart, France Loisirs, La Vie, Léon Fargues, REDER, Sélection Reader's Digest, Traditions du Périgord, Viniphile).
- **Elsewhere:** SUPEReROI (AdressFakta, SE), North American Direct Marketing, Techsalerator, DataLeadSupply, Datavanta, Latest Mailing Database, Klarsen.
- **Probably `b2b`:** B2B DataMart, FrescoData, India Biz Data, LeadSetu, Pipeline 360, Popl, SS Base, TodosBiz.

## Removed at the company's request

B2B companies that asked to be taken off the list. Don't add them back from a registry, another list or an import.

| Company | Domain | Removed | Why |
|---|---|---|---|
| B2B-Datenbank.de | b2b-datenbank.de | 2026-12-26 | Asked to be removed: it handles only B2B data |

## Other sources checked (2026-12-21)

- **Liveness audit** (`delistd audit-brokers`, whole list, no `--fix`): 1,185 alive, 0 dead mail domains, 24 unreachable websites, 245 inconclusive. None of the 69 entries added that day was flagged. The 24 unreachable sites are older entries, still to be reviewed.
- **Vermont registry:** no bulk download. The registry search sits at `bizfilings.vermont.gov/databrokersearch/Search` behind a CAPTCHA, and the old Secretary of State page 404s. A downloadable spreadsheet becomes mandatory in 2027; check again then.
- **Quebec register of personal information agents** (PDF from cai.gouv.qc.ca, 131 email addresses): almost all debt collectors and private investigators, with no consumer-profile brokers. Not added. If you want the credit-information agents (for example Accès Crédit, Validinfo, Infocrédit), add them with `countries: [CA]` and cite the register.
- **IAB TCF vendor list** (479 vendors, 394 not matched): swept 2026-12-22.
  - **Added as email entries (161):** a privacy, DPO or GDPR address on the vendor's own policy page, and a domain with mail servers. 54 of them are scoped to one country because their own policy cites a single national authority or law and the entity is domestic (DE, IT, FR, NL, PL, CZ, ES, SE, CH, GB); the rest stay global.
  - **Added as form-only entries (7):** request portals linked on their policy pages: Disqus, Crackle, On Device Research, Serafino/Adsurge, smartclip, Verve/PubNative, NC Audience Exchange. Adobe Advertising Cloud, Amazon Ads, Quantcast, The Trade Desk and Yahoo went in earlier (PR 498).
  - **Second pass (11):** crawled the contact, DPO and privacy links on each remaining vendor's own site for an address on its domain; 11 more email entries (AdButler, AudienceProject, Bridgeupp, Clinch Labs, Flashtalking, GameAnalytics, Happydemics, Knorex, Ozone Project, SevenOne Media scoped to DE, BMEG ME). Skipped addresses that were legal@ only or already listed.
  - **DAA participating-companies page (10):** about 95 names were not listed, nearly all first-party brands (pharma, banks, carmakers). Crawled the ~35 ad-tech names; added Cognitiv, DeepIntent, Inuvo, IQM, Moloco, Simpli.fi, Sonobi, MNTN (SteelHouse), Connexity and ViralGains. The NAI member list blocks scripted requests and was not read.
  - **NAI member list (4):** read in a browser (the site blocks scripts). Of about 75 members, all but 12 were already listed. Added Accretive, OptimizeRx, Perform Media and PurpleLab; Phreesia left out (patient check-in software), and Attain, illuma, IntentKey, Microsoft Advertising, MiQ, rtb.com and Yahoo had no address of their own.
  - **Left out:** first-party consumer brands (retailers, games, apps), Inspigroup (policy page only), SheMedia (Virginia residents only), and about 175 vendors with no address or portal on the policy page. Each of those needs a DSR portal URL found by hand.

## Dead-site review (2026-12-21)

Of the 24 entries whose website the audit could not reach:

- **Removed (14):** no email, no opt-out URL, dead domain, and earlier bounce or "no longer operational" notes, per the rule in [auditing.md](auditing.md).
- **Host name fixed (4):** Arrakis moved to arrakis.security, Bliss Point Media to tinuiti.com; Collateral Analytics and Salutary Data lost their `www.`.
- **Checked against the current California registry and their own domains (6):**
  - KBM Group and All Global Resources were removed: no longer registered, site dead, address rejected or cleared, no form.
  - ACE Agents and Tandem Marketing got the live domain of their email address as website (Tandem's dead form URL cleared).
  - Minerva BI got `minerva.io`; its form still works, email is not processed.
  - Specialists Marketing Services is unchanged: still registered, replied it no longer holds the data.
