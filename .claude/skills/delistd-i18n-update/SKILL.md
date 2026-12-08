---
name: delistd-i18n-update
description: Update Delistd's web UI translations after changing user-facing text, or add a language. Use after editing templates under internal/web/templates, changing JS strings, or when TestCatalogsComplete or the page snapshot test fails.
---

# Update the UI translations

Source of truth: `docs/dev-recipes.md` ("Add or change web UI text, or a language"), `docs/architecture.md` (Web UI languages). English is the source; catalogs are AI drafts without native review.

Safety rules (always):
- Never send email, submit forms, or run `send`, `auto`, `fill`, `confirm` or `delistd mcp approve`. Run the UI only on demo data (`scripts/a11y/seed`) if you run it at all.
- Never push, open or merge a PR, or trigger CI unless the user asks in that message.
- Commits are Conventional Commits with a scope (`feat(web):`, `fix(i18n):`). No `Co-Authored-By` or attribution trailer.
- Don't edit the catalogs by hand-rewriting existing translations; add only the missing keys.

Steps:
1. Confirm the English text change is whole sentences in the template (no sentence assembled from fragments in Go or JS). JS text goes in `<template id="js-strings">` with `{}` placeholders.
2. Regenerate the key list:
   ```bash
   go test ./internal/web -run TestUpdateI18nKeys -update-i18n-keys
   git diff --stat internal/i18n/catalogs/keys.json
   ```
3. See what's missing: `go test ./internal/i18n -run TestCatalogsComplete` (lists `lang: missing "key"`).
4. Add each new key to every catalog `internal/i18n/catalogs/<lang>.json` (34 languages besides English). Keep `{}` placeholders and markup identical to the key; keep the JSON key order and formatting of the file. Machine drafts are fine; say so in the report.
5. Verify:
   ```bash
   go test ./internal/i18n
   go test ./internal/web -run 'TestKeysCoverTemplateText|TestStylesheetClasses|TestTemplateUtility'
   go test ./internal/web -run TestPagesMatchSnapshot
   ```
   If the snapshot differs only by the change you meant, `go test ./internal/web -run TestPagesMatchSnapshot -update-snapshots`, then re-run without the flag.
6. New visible page or big layout change: `scripts/a11y/run.sh` (needs Go, Hugo, Node, Chrome) and add the page to its URL list.
7. Site or docs text that exists in translations (`site/content/*.<lang>.md`, `site/i18n/`, `docs/i18n/<lang>/`): update them too or tell the user they lag.
8. Show `git diff --stat`. Stop and ask before committing; commit only when told.
