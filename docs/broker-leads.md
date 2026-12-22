# Broker leads

Companies another open-source opt-out list had that `data/brokers.yaml` lacked on 2026-12-21, and what happened to each. Matching was by domain and name, so treat a row as a lead, not a fact. Add an entry only after the steps in [auditing.md](auditing.md#growing-the-broker-list-from-state-registries); delete a row once it is added or ruled out.

**Done on 2026-12-21:** 69 entries added (1,385 to 1,454). Each address was read on the company's own site (the exact page is in the entry's `notes:`). A country scope was kept only where the company's own privacy pages cite that country's law. Sale or rental of personal data was checked by keyword on the cited evidence pages, not read in full. California was checked against the live registry CSV with `scripts/import-registries`: no gaps.

## Left out until one more fact is found

- **No country statement on its own pages (scope unknown, so adding it unscoped would mail every profile):** Justdial (India), List SA (South Africa), Person Lookup (Australia), iD4me (Australia/NZ), Dateas (Argentina/Paraguay). Address and form are confirmed for each; find a page that names the market, then add with `countries:`.
- **No evidence it holds personal profiles:** B2BHint (company data lookup; contact hello@b2bhint.com).
- **Address not on its own pages:** Aimon is confirmed (dpo@aimon.it, privacy PDF) and added. Checked 2026-12-22: Clever Big Data (dpo@ on its privacy policy) and Kerko (info@ on its privacy policy) added. Still open: Leadit Online Nordic (its policy names no address or form) and Local Crime News (site unreachable headless, in the browser pane and with the US VPN on (connection closed; the domain no longer resolves from the shell)).

## Could not be read from here

CourtRec, PropertyRec, PropertyRecord, PublicRecords.info and PublicRecords.us were behind a CloudFront country block; read from a US connection on 2026-12-21 and added as form-only entries (the only mailbox on their pages is for disability access). Drunk Drivers (form only) and Beacon Territory (privacy@ plus form) were read after the Cloudflare check was passed in a browser and added. Riesgo Online (info@riesgoonline.com, Argentine Law 25.326) was read in a real Chrome and added. A third-party guide is not a source.

## Oregon and Texas registry rows not added

Registry registration proves broker status, so only the channel is missing. Added: Bright Policy, Atmospherik, Always On Data, Deimos Signals, ZEIL (and Accès Crédit from the Quebec register). Checked 2026-12-21 and left out: Windfall and Yobi (already listed), Wealthfeed (already listed), Vistaview (its only privacy address is in SMS help text; a real-estate app), Worldwide Information (support@ only), PeekYou (its opt-out page now shows a lawsuit domain notice, not a form), Venpath, Institute for Police Conduct and RMT Labs (site did not load), Trelize, Validinfo and Infocrédit (no address or form on the pages read). Checked 2026-12-22: Evolve Commercial Development Group added as REQeV (support@reqev.com); Disco Technology and WINR Data were already handled; Vanguard AI added as ElectHQ (legal@vanguardai.net; its site loaded in the browser pane, not headless) and Blue Data (only an aol.com mailbox for rights requests, unsubscribe@ is for email only) left out. Postalytics is not a broker. Their registry address is not published on the company's own pages, or is a personal mailbox. Venpath, PeekYou and Windfall publish an opt-out form: find its exact URL and add it as a form-only entry.

## Not added on purpose

Phone carriers (13: an opt-out of data sharing, not erasure), about 129 account platforms (belong in `data/social.yaml`), 16 China/Hong Kong/Taiwan services (outside the current focus), JJGarrett Holdings (its policy says it does not sell), and Disco and WINR (cookie sharing only).

## Other sources checked (2026-12-21)

- **Liveness audit** (`delistd audit-brokers`, whole list, no `--fix`): 1,185 alive, 0 dead mail domains, 24 unreachable websites, 245 inconclusive. None of the 69 entries added that day was flagged. The 24 unreachable sites are older entries, still to be reviewed.
- **Vermont registry:** no bulk download. The registry search sits at `bizfilings.vermont.gov/databrokersearch/Search` behind a CAPTCHA, and the old Secretary of State page 404s. A downloadable spreadsheet becomes mandatory in 2027; check again then.
- **Quebec register of personal information agents** (PDF from cai.gouv.qc.ca, 131 email addresses): almost all debt collectors and private investigators, with no consumer-profile brokers. Not added. If you want the credit-information agents (for example Accès Crédit, Validinfo, Infocrédit), add them with `countries: [CA]` and cite the register.
- **IAB TCF vendor list** (479 vendors, 394 not matched): the large names are already listed. Missing: Adobe Advertising Cloud, Amazon Ads, Quantcast, The Trade Desk and Yahoo (EMEA and International). All are cookie-based ad-tech with no privacy email, so each needs its own DSR portal URL as a form-only entry. Swept 2026-12-22: 388 candidates crawled, 135 added as email entries (privacy, DPO or GDPR address on the vendor's own policy page, domain has mail servers). Added 26 ad-sales houses and ad-tech software on a second pass; 54 vendors whose own policy cites a single national authority or law and whose entity is domestic are scoped to that country (DE, IT, FR, NL, PL, CZ, ES, SE, CH, GB), the rest stay global. Left out: first-party consumer brands (retailers, games, apps), and vendors with no address on the policy page; those need a DSR portal URL each.

## Dead-site review (2026-12-21)

Of the 24 entries whose website the audit could not reach: 14 were removed (no email, no opt-out URL, dead domain, and earlier bounce or "no longer operational" notes, per the rule in [auditing.md](auditing.md)); 4 had only a stale host name and were fixed (Arrakis moved to arrakis.security, Bliss Point Media to tinuiti.com, Collateral Analytics and Salutary Data lost their `www.`). The other six were then checked against the current California registry and their own domains: KBM Group and All Global Resources were removed (no longer registered, site dead, address rejected or cleared, no form); ACE Agents and Tandem Marketing got the live domain of their email address as website (Tandem's dead form URL cleared); Minerva BI got `minerva.io` (its form still works, email is not processed); Specialists Marketing Services is unchanged (still registered, replied it no longer holds the data).
