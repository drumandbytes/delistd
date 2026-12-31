# Assurance case

Why Delistd's security requirements are met. [security.md](security.md) says what the checks are; this page says what is being protected, from whom, and why the design holds. File and package names are given so each claim can be checked.

## What Delistd must guarantee

1. **Privacy.** The user's personal data goes only to their own mail provider and to the brokers they chose to write to. The project receives nothing: no account, sync or telemetry.
2. **Mail credentials.** The user's mail passwords are never stored or logged in plain text.
3. **Integrity of what gets sent.** An attacker who controls a broker reply, a web page or the downloaded broker list cannot make Delistd send the user's data to an address of the attacker's choosing, or mark a request as done when it was not.
4. **Local only.** The web interface and the agent server are reachable only by the person using the machine.
5. **Trustworthy releases.** A user can check that a download was built from this repository.

Delistd does not defend against an attacker who already runs code as the user: that attacker can read the config and run Delistd anyway. A passphrase (`delistd passphrase set`) raises the bar for the stored mail passwords, but it is not a boundary against the logged-in user.

## Assets

| Asset | Where it lives |
|---|---|
| Mail passwords and OAuth tokens | `config.yaml`, encrypted (`internal/config/secret.go`), mode 0600 in a 0700 directory |
| Name, address and other details sent to brokers | `config.yaml`; copies in outgoing mail in the user's mailbox |
| History of requests, replies and the account checklist | `history.db`, per profile |
| The broker list (where the data is sent) | `data/brokers.yaml`, embedded, and an optional downloaded signed release |

## Trust boundaries

| Boundary | Untrusted side | Trusted side |
|---|---|---|
| Inbound mail | Broker replies and bounces; the `From` header is forgeable | The reply classifier and the history store (`internal/inbox`, `internal/bounces`) |
| Links in replies and broker pages | The page and every redirect | `confirm` and `fill` (`internal/inbox/urls.go`, `internal/browser`) |
| The downloaded broker list | The release on GitHub, in transit and on disk | The signature check (`internal/dataset`) and the broker store (`internal/broker`) |
| The browser to the local web server | Any web page open on the same machine | `internal/web` (host check, `Sec-Fetch-Site`, body cap, security headers) |
| An AI agent to the MCP server | The agent and anything it read | `internal/mcpserver` (batch approval gate) |
| The release download | The network and the mirror | The release workflow's signed provenance attestation |

## Threats and the controls against them

| Threat | Control | Evidence |
|---|---|---|
| A forged reply says "no data held" so the user stops chasing a broker | A success-looking reply from a sender nobody vouched for is held for review with its confidence capped; it counts only with a DMARC or DKIM pass (from an `Authentication-Results` header trusted only when its authserv-id matches the inbox host) or when it quotes a `Message-ID` Delistd sent | `internal/inbox/verify.go`; tests in `internal/inbox` |
| A forged bounce dead-lists a working broker address | A bounce counts only with a DMARC or DKIM pass or a quoted `Message-ID`; everything else is reported as unverified and not cleared | `internal/bounces` |
| A link in a reply leads to a phishing or internal page | `confirm` opens only `https` links on the sending broker's own domain, follows at most 10 redirects, checks every hop and refuses private and localhost addresses | `internal/inbox/urls.go` |
| A poisoned broker list redirects mail to an attacker | `delistd update` installs only a release signed with a key that is not on GitHub; the list is validated and size-capped before it replaces anything, and an update that changes more than 20% of addresses or adds more than 20% new brokers is refused without `--force`; an old download cannot override a newer embedded list | `internal/dataset`, `internal/broker/update.go`, `validate.go` and their tests |
| An old or withheld list release keeps users on bad addresses | A release older than the last one seen is refused, and one older than the app is ignored. Withholding is not detected: users keep their last list | `internal/dataset/store.go`; `TestCheckAndSave`, `TestReleaseOlderThanTheBuild` |
| The list signing key is stolen | The backup key revokes it and outranks it, whatever date the thief used; an update prints the addresses that changed. Users who updated in between are exposed until they update again | `internal/dataset/release.go`; [data-releases.md](data-releases.md) |
| Header injection through a recipient or subject | Addresses are validated and an address or subject containing CR or LF is rejected before the message is built | `internal/broker/validate.go`, `internal/email`; CRLF tests |
| A web page tries to drive the local UI (CSRF, DNS rebinding) | The `Host` header must be loopback or listed; state-changing requests are checked with `Sec-Fetch-Site` (`http.CrossOriginProtection`); the UI binds to 127.0.0.1 by default | `internal/web/hosts.go`, `routes.go`, `middleware.go` |
| A poisoned broker list points the "still listed?" link at an attacker's page | A `search_url` must be https, use only known placeholders and sit on the broker's own website domain; the loader drops an invalid one. Delistd never fetches it | `internal/broker/search.go`, `validate.go` |
| An open redirect in the UI | Every redirect target goes through `localPath()`, which accepts only a local absolute path | `internal/web/lang.go`; edge cases in tests |
| Script or markup injection in the UI | Server-rendered templates with auto-escaping; the few HTML helpers escape every argument; a strict Content-Security-Policy, `X-Frame-Options: DENY` and `nosniff`; no inline styles or scripts | `internal/web/middleware.go`, `icons.go`; CSP tests |
| Stolen config file read on another machine | Mail passwords are AES-256-GCM encrypted under a key derived from the machine ID and user; an optional passphrase adds a second gate | `internal/config/secret.go` |
| A tampered download | Archives, Windows binaries and `checksums.txt` carry a signed build provenance attestation; builds are reproducible (verified by building the same commit twice from different paths and comparing hashes) | `release.yml`, `.goreleaser.yaml` |
| An AI agent sends mail the user never approved | Agent batches start only after the user approves a stored preview, once and for 15 minutes, bound to the preview's contents; browser actions are limited to the broker's own hosts | `internal/mcpserver`; see [mcp.md](mcp.md) for what the gate does not stop |

## Secure design principles

| Principle | How it applies |
|---|---|
| Least privilege | The mailbox login for replies is read-only (IMAP); the release job has only the permissions it needs; the container runs distroless as non-root. |
| Fail-safe defaults | The UI binds to loopback; unverified replies change nothing; a failed write of a send record blocks a second send; `delistd update` refuses unsigned releases, and large changes by default. |
| Economy of mechanism | No server, no account system and no database server: a single binary and local files. |
| Complete mediation | Host and `Sec-Fetch-Site` checks run on every request; every redirect target passes `localPath()`; every link is checked at every hop. |
| Open design | Open source, with the model documented here and in [security.md](security.md). |
| Separation of privilege | Agent actions need an explicit human approval; the passphrase is separate from the machine-bound key. |
| Least common mechanism | Profiles are scoped in the history store; account-checklist marks never go in the config because they reveal where the user has accounts. |
| Psychological acceptability | Dry-run and draft modes, a preview before any send, and warnings rather than silent corrections. |

## Common weaknesses and how they are countered

| Weakness | Countered by |
|---|---|
| Injection (CWE-74, 93, 79) | Validated addresses and a CRLF check on headers; auto-escaping templates; the SQL layer uses parameters and fixed identifiers (`internal/history`) |
| Insecure transport (CWE-319) | TLS from the start on 465 and 993; STARTTLS required on any other port; TLS 1.2 minimum; certificate verification skipped only for loopback hosts such as a local mail bridge |
| Weak or hard-coded credentials (CWE-798, 327) | No default credentials; only standard-library crypto (AES-256-GCM, HKDF-SHA256, PBKDF2 with 600,000 rounds); `crypto/rand` for salts, nonces and tokens |
| Path and file handling (CWE-22, 732) | Config and backups are written 0600 in a 0700 directory and loosened permissions are corrected on load; the CLI deliberately opens only files the user names |
| SSRF and open redirect (CWE-918, 601) | Private and localhost addresses refused for every fetched link; `localPath()` for redirects |
| Remote browser control from another page (CWE-352) | `/handoff` needs a header another site can't send without a CORS preflight, and reaches only the pages listed as waiting; the list is keyed by validated target ids |
| Dependency vulnerabilities (CWE-1395) | Dependabot with auto-merge, and `govulncheck` on every PR and weekly |
| Leaked secrets (CWE-540) | `gitleaks` history scan, GitHub secret scanning and push protection |
| Memory safety | Go; no cgo (`CGO_ENABLED=0`) |

## Verification

Every pull request runs `go vet`, `go test -race` on Linux, macOS and Windows, `golangci-lint` with gosec, CodeQL (Go, JavaScript and Actions), `govulncheck` and a coverage gate. The security-relevant checks above each have tests; the test names are in the evidence column of the code and its `_test.go` files.

## Security review

Reviewed on 2026-12-12 by the maintainer, against the requirements and trust boundaries on this page, with gosec, CodeQL, `govulncheck`, `gitleaks` over the full history, and the race detector as support. Findings:

- One real defect fixed: the broker-list backup (`.bak`) was written world-readable (0644) and is now 0600.
- One bug fixed: the mail-app link in the UI left every `@` after the first percent-encoded (cosmetic, no security impact).
- Eighteen CodeQL alerts triaged: one fixed, seventeen dismissed with a written reason (localhost-only plain HTTP, cookies that carry no secret, redirects that go through `localPath()`).
- No open findings from any tool at the time of the review.

This was a review by the project's own maintainer, not an independent audit.
