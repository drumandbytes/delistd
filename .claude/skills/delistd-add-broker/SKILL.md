---
name: delistd-add-broker
description: Add a data broker to Delistd's list or correct its contact details, with the right canonical form, country scope and guide-page handling. Use when the user wants a broker added, its email or opt-out URL fixed, or a form-only entry created.
---

# Add or fix a broker

Source of truth: `docs/dev-recipes.md` ("Add or fix a broker"), `docs/architecture.md` (Broker), `docs/auditing.md`.

Safety rules (always):
- Never send a test email to the broker or submit its form. Verify by reading its public pages.
- Never push, open or merge a PR, or trigger CI unless the user asks in that message.
- Commits are Conventional Commits with a scope (`fix(brokers):`, `chore(brokers):`). No `Co-Authored-By` or attribution trailer.

Steps:
1. Check it isn't there: `grep -n -i '<name>' data/brokers.yaml`, `go run ./cmd/delistd brokers list --search <name>`. If it exists, edit it instead.
2. Gather and verify (read the broker's privacy page or a registry entry): name, website, privacy email, opt-out URL, region (`us`, `eu`, `global`), category. If you cannot confirm a working channel, stop and ask.
3. Write the entry (or `go run ./cmd/delistd brokers add`):
   - email route: `email: <address>`; form-only: `email: ""` and `opt_out_url`;
   - `countries: [XX]` only if the broker's own page or reply says it holds one country's data; note the source;
   - `notes: '<what was checked> (YYYY-MM-DD): <source URL>'`.
4. Canonical form and checks:
   ```bash
   go test ./internal/broker -run TestEmbeddedListsCanonical -update
   go run ./cmd/delistd validate-brokers
   go test ./internal/broker
   go test ./cmd/delistd -run 'TestRunGuidesData|TestGuidesResearchedFields|TestGuidesLetterScope'
   grep -c '^    - id:' data/brokers.yaml
   ```
4b. A broker of category `ai-provider` is mailed only when the user turns on `options.ai_providers` (or names the category or its id); the gate is `Config.DefaultGate` in `internal/config/locallaw.go`. A broker marked `b2b: true` (holds people only in their work role, checked in its privacy notice) is gated the same way by `options.b2b`. Never add a category that bypasses it.
5. Guide page: curated categories (`people-search`, `background-check`, `financial-b2b`, `requires-id`, `device-id-only`, `ai-provider`) get `/brokers/<id>/` automatically. When removing or renaming such an entry add `/brokers/<old-id>/ /brokers/<new-id>/ 301` to `site/layouts/index.redirects`.
6. Show `git diff`. Stop and ask before committing. Commit when told: `chore(brokers): add <id>`.
