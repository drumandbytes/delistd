---
title: "Roadmap"
description: "What Delistd is working on next, what it is considering, and what has shipped. Themes without dates."
---

This is a list of intentions with no dates, and none of it is a promise. It covers what the project means to do, and not to do, over roughly the next year. What has already shipped is in the [changelog](/changelog/). Ideas and votes are welcome in [Discussions](https://github.com/drumandbytes/delistd/discussions).

## Next: version 4.0

A major release, because both items below become part of the [stability contract](https://github.com/drumandbytes/delistd/blob/main/docs/stability.md).

**Broker list as a data release.** Today the list is a YAML file fetched from the main branch. The plan:

- The broker list, the account deletion checklist and the list of data protection authorities are published as dated, versioned, signed releases. YAML stays the source that contributors edit; CI compiles it into a compact bundle.
- Updating becomes “pull the new release”, with a note of what changed, and it no longer needs a new app version.
- An optional notice that a new list is out. It is off by default and asks once. Turning it on means the app fetches one small file at most once a day, and the [privacy page](/privacy/) will say so. Without it, nothing is contacted unless you press the update button.

**MCP server out of experimental.** `delistd mcp` becomes stable once it is locked by a test and has held through a release: a surface test and a schema-portability test pin its tool names, arguments and schemas, and a CI job checks it with a second client. Until then it stays outside the contract.

## Not planned

- **A hosted version.** There is no account, sync or telemetry, and the project never receives your data. A service that held your details would break that, so Delistd stays something you run yourself.
- **Anything that phones home.** The only optional outbound check on the roadmap is the broker-list notice above, and it is off by default.

## Considering

- **A design system.** A documented set of components and tokens, a style guide page that shows each one in every state, and an accessibility check in CI. The interface already has the pieces; this would write them down and keep them consistent.
- **Interface preferences.** More choices about how the interface looks and behaves. Which ones is open; tell us in Discussions.
- **Mac App Store, iPhone and iPad.** Exploring. A sandboxed Mac app around the web interface may restrict browser automation and scheduled runs. iPhone and iPad are harder: iOS does not let an app run in the background the way Delistd watches your inbox, so it would be a different app, not a port. This is research for now. Signed and notarized downloads outside the Store come first; the Store itself stays research.

## Recently shipped

- Letters for the UK and Hong Kong, so each of the 19 countries with a local data-protection law gets a letter for its own law (3.7).
- A follow-up letter when a broker has not replied by the deadline, including a Turkish KVKK version, and an option to send only your name, email and country.
- Replies from another domain, or from a subdomain of a broker's own, are matched to the right request. Replies that match nothing are listed, so you can file one under a broker by hand, in the app and through MCP.
- More UK brokers, three more authorities (Indonesia, Taiwan, Hong Kong), and complaint warnings, such as the Turkish and Japanese filing rules, in your own language.
- A layout check in CI that loads the site and the app in all 35 languages and fails on clipped or overflowing text.
- Replies that ask for a mobile advertising ID are flagged, and you can answer without sending it to anyone else (3.5).
- The account deletion checklist, with a link to each service's own deletion page.
- An [interactive demo](/try/) with fictional data, in 35 languages.
