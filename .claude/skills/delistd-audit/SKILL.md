---
name: delistd-audit
description: Re-run Delistd's liveness, dead-code and security sweep and grow the broker lists from registries. Use when the user asks for an audit, a dead-address check, a govulncheck/staticcheck run, or to add brokers from a state registry or the IAB vendor list.
---

# Audit and grow the lists

Source of truth: `docs/auditing.md`. Read it first.

Safety rules (always):
- Never send email or submit forms. `audit-brokers` makes DNS and HTTP requests to broker sites only; it does not email anyone. Don't run `send`, `auto`, `fill`, `confirm` or `delistd mcp approve`.
- Never push, open or merge a PR, or trigger CI (including the Actions "Run workflow" button) unless the user asks in that message.
- Commits are Conventional Commits with a scope (`fix(audit):`, `chore(brokers):`). No `Co-Authored-By` or attribution trailer.

Steps:
1. Code sweep:
   ```bash
   go build ./... && go vet ./... && go test -race ./...
   go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest run --max-issues-per-linter=0 --max-same-issues=0 ./...
   go run honnef.co/go/tools/cmd/staticcheck@latest ./...
   go run golang.org/x/tools/cmd/deadcode@latest ./...
   go run golang.org/x/vuln/cmd/govulncheck@latest ./...
   ```
   Before deleting what `deadcode` flags, grep the `.html` templates for `{{[^}]*Symbol[^}]*}}` and check the git history.
2. Liveness on a working copy, not the user's data: `go run ./cmd/delistd audit-brokers --brokers data/brokers.yaml --fix`. `--fix` only blanks dead email domains and appends a dated note. Investigate `website-dead` and `unknown` entries by hand; never auto-edit them. Remove entries with no working channel left only after listing them for the user.
3. Growing: the user supplies a registry CSV (browser download; scripted downloads time out). Then
   ```bash
   go run ./scripts/import-registries -csv <file> -name-col "<col>" -url-col "<col>" -email-col "<col>"
   ```
   Review `candidates.yaml` and `review.md` (gitignored). For each keep: fetch the website and opt-out URL, compare the email domain with the website, one entry per mailbox, set `category`, add a dated `notes:` with the source. Single-country bureaus get `countries: [XX]` only where a source says so. For `data/brokers-verified.yaml` keep only entries you can stand behind.
4. Validate and canonicalise:
   ```bash
   go test ./internal/broker -run TestEmbeddedListsCanonical -update
   go run ./cmd/delistd validate-brokers candidates.yaml   # before merging a batch
   go run ./cmd/delistd validate-brokers
   go test ./internal/broker ./internal/social
   grep -c '^    - id:' data/brokers.yaml
   ```
5. If the count crossed 1,300, or the exact figures on the compare pages moved, list every place the claim lives (`docs/auditing.md`) and ask before editing translated pages.
6. Report findings ranked, with commands and what changed. Show `git diff` and stop; commit only when told.
