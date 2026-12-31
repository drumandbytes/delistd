# Stability and versioning

Delistd follows [semantic versioning](https://semver.org/). A change that could break a working setup needs a new major version; new features come in minor versions, and fixes and broker-list updates in patch versions.

This page defines what counts as "a working setup".

## Stable: won't break within a major version

- **`config.yaml`**: every key in the schema in [configuration.md](configuration.md#every-key) and [commands.md](commands.md#configuration), including `social.*`, `inbox.account_replies` and `options.no_local_law`. A config that works on 3.0 keeps loading and behaving the same on every 3.x. New keys are optional and default to the old behaviour; `inbox.auth_server_id` is one such additive key. Older formats still load and are rewritten in the current shape on the next save:
  - 1.x formats are migrated on first load (the original is kept as `config.yaml.1x.bak`): the pre-0.11 top-level `profile:` block becomes `profiles: [{id: default}]`, and a free-text `country` becomes an ISO code
  - `email.provider` is no longer read; it drops out on the next save
  - `smtp.use_tls` can be set explicitly
  - `options.english_copy` (optional list, additive): absent or empty keeps the old, local-text-only letters
  - removed keys such as `pipeline.auto_confirm` are ignored
- **CLI commands and flags** shown by `delistd --help` and `delistd <command> --help`:
  - Names, arguments and meaning stay the same.
  - Exit codes: 0 means success and non-zero means failure. Two flags use them deliberately: `delistd update --check` exits 1 when an update is available, and `audit-brokers --fail-on-dead` exits non-zero when a broker is dead. `fill` and `confirm` exit non-zero when every item in a run failed, and `delistd update` exits non-zero when it refuses a list in which more than 20% of the entries changed their email, `opt_out_url`, website domains or id (`--force` applies it).
  - A flag that's retired keeps working, with a deprecation warning, until the next major version. (`monitor --once` was retired in 1.x and removed in 2.0; `auto --once` is a different, current flag.)
- **`history.db`**: upgrades migrate automatically on first run with no manual step. Columns are only added; `broker_responses.reviewed`, `broker_responses.unverified` and `removal_requests.minimal` (0 for rows from before it existed) are such additions. Downgrading to an older version after an upgrade isn't supported.
- **`brokers.yaml` format** (`id`, `name`, `email`, `website`, `opt_out_url`, `region`, `category`, `notes`, and the optional `countries`, `language` and `search_url`): `delistd update` on any 3.x release fetches the current list from `main`, so the format may only gain optional fields. An `id` matches `[A-Za-z0-9][A-Za-z0-9._-]*` (the shipped ones are lowercase); the draft and screenshot file name for an id with capitals is the lower-cased id plus a short hash. Your own `options.broker_file` lists stay valid.
- **`delistd export --format json`** field names: fields may be added, never renamed or removed. Tools that process the evidence report can rely on them. 1.3 added `pipeline_set_by` and the `no_data_held` response and pipeline value; each request carries `minimal` (whether the letter was sent with `minimal_details`; false for older rows); consumers should ignore values they don't know.

## Not covered: may change in any release

- The web UI: its pages, routes, HTMX endpoints and layout. It's a local interface, not an API.
- Human-readable CLI output: tables, emoji and wording. Use `export --format json` for anything machine-read.
- The wording of the removal-request and complaint letters and their translations, and the web UI's translated text. It's improved as broker replies teach us what works.
- `delistd mcp` (the MCP server, its tool names and arguments, and its `approve`/`pending` subcommands). It is experimental and outside the stability contract until it is promoted here.
- The contents of the broker lists, of `data/social.yaml` (the account deletion checklist), of `data/authorities.yaml` and of the mail-provider presets in setup. Presets only prefill fields, so a changed preset never alters a saved config.
- Hidden commands, such as `guides`, the project website's page generator.
- Go packages under `internal/`. Delistd is a program, not a library.

## Going away in Delistd 4.0

These still work in 3.x. Delistd prints a note about each one, and only when it applies to your setup (the Settings page shows the first and third too). A setup that is already current sees nothing.

- **`global` next to other regions** in `options.regions` or `--region`, such as `[eu, global]`. Today `global` makes the list match every broker. In 4.0 it stops doing that, so `[eu, global]` behaves like `[eu]`. `[global]` alone selects only the global brokers. Remove `global` if you meant only EU; global brokers are already included for any region set, and an empty list still means everyone.
- **1.x config files and the old Eraser name.** 4.0 stops converting a 1.x `config.yaml` (any 3.x load already does it and keeps `config.yaml.1x.bak`), stops reading a mail password sealed under the old `eraser/config-secret/v1` key, and stops detecting an OS schedule installed under the Eraser name. A 3.x load re-saves such a password under the current key on its own; if it can't (read-only or passphrase-protected config), re-enter the password in Settings or with `delistd init`. Replace an old schedule with `delistd schedule install`.
- **The `~/.eraser` data directory.** 4.0 only looks in `~/.delistd`. If the note says your data is in `~/.eraser`, run `mv ~/.eraser ~/.delistd`.
- **The old command names.** `update-brokers` → `update`, `list-brokers` → `brokers list`, `add-broker` → `brokers add`, `mark-bounced` → `bounces mark`, `cleanup-bounces` → `bounces clear`, `status` → `pipeline` / `pipeline requests`. The old names do the same thing until 4.0 removes them; change them in your scripts. `audit-brokers` and `validate-brokers` are not going away: they are only left out of `--help`.

## The Eraser → Delistd rename

The project was renamed from Eraser to Delistd in 2.3. Every old name kept working through 2.x. 3.0 removed the `eraser` command, the `ERASER_*` environment variables and the `ghcr.io/drumandbytes/eraser` image tag; [upgrading-to-3.0.md](upgrading-to-3.0.md) lists what to change. Two redirects remain: `eraser.drumandbytes.dev` to `delistd.dev` (path preserved) and the `eraser` Homebrew cask, which the tap renames to `delistd`.

The old Go module path `github.com/drumandbytes/eraser/cmd/eraser@latest` never worked for 2.x (Go ignores v2+ tags without a `/v2` module suffix) and under the old path it quietly installed v1.8.0. Use `@main`, Homebrew, Docker or a release download. There is no redirect for Go module paths.

What changed names and how existing setups carry over is in [upgrading-to-3.0.md](upgrading-to-3.0.md#renamed-data-and-schedule-names).
