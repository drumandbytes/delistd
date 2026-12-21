# How Delistd differs from paid removal services

Services such as Incogni, DeleteMe, Optery and Privacy Bee send opt-out requests for you and hold your identity details to do it. Delistd sends the same kind of requests (GDPR Article 17, CCPA/CPRA) from your own mailbox, and your profile, the brokers you contacted and every reply stay in a local database.

What you give up in exchange: Delistd does not scan the web for where your data appears, has no human team, and leaves confirmation links and ID checks to you (they show up as tasks).

Prices, coverage numbers and refund terms change, so they live on the website with sources and a checked date, not here:

- [Comparison hub](https://delistd.dev/compare/): one table covering ten services.
- [Open-source tools](https://delistd.dev/compare/#open-source-tools): a second table covering f*ck data brokers and OpenOptOut, read from each project's own README, licence and package files. Re-read them and update the date in the text when you change it.
- Per-service pages at `https://delistd.dev/compare/<service>/` (incogni, deleteme, optery, privacy-bee, onerep, aura, cloaked, kanary, easyoptouts, privacyduck).

The pages are in `site/content/compare/`. Take vendor facts from the vendor's own pages, say what each count measures, and set `last_checked` in the front matter when you re-read them. If you spot an error, [open an issue](https://github.com/drumandbytes/delistd/issues).
