# Data releases

For the maintainer: how the broker list, the account checklist and the authorities reach users between app releases.

Users get them with `delistd update`. It installs only a release signed with a key built into the app, because the list decides where people's personal data is mailed. The signing key is on the maintainer's computer and never on GitHub, so someone who takes over the GitHub account, the repository or a workflow still cannot publish a list the app accepts.

> The two keys do not exist yet. Until they are in `internal/dataset/keys.go`, `delistd update` refuses every release. 4.0 must not ship before that, and `TestReleaseKeys` fails the release PR until both are there ([First-time setup](#first-time-setup)).

## Publish a release

In a delistd checkout:

```bash
data-release sign
```

It does this:

1. Fetches `origin/main` and reads the four files in `data/` from that commit, so uncommitted local edits are never released.
2. Runs the checks the app runs, and stops if a list is broken.
3. Downloads the last release through `gh`, verifies it, and prints what changed. Every address and link that changed or is new is shown in full. Letters that only look Latin show as `\u....`. Other fields are listed by name.
4. Asks `Sign and publish this? [y/N]`.
5. Gets the key from KeePassXC (Touch ID), signs, checks the result the way the app will, and publishes a GitHub release in `drumandbytes/delistd-data`.

Read the addresses in step 3. That review is what stops a bad change that was merged into `main`. For each one ask whether the domain belongs to that company, and whether you remember merging it.

`--out <folder>` signs without publishing. Users keep their last list for as long as nothing new is published, so there is no deadline.

Every Monday the `Data release reminder` workflow opens or updates one issue while `main` has list changes that are not released, and closes it once they are. It holds no key and publishes nothing. `data-release pending` prints the same list.

## First-time setup

1. Install the signing tool from your normal checkout, at a merged commit you have reviewed:

   ```bash
   go install ./scripts/data-release
   ```

   Run this installed copy, never `go run ./scripts/data-release`. Code that runs next to the key can take it, and a fresh pull contains whatever is on GitHub. Before you reinstall, read the diff of `scripts/data-release`, `internal/dataset`, `internal/broker`, `internal/social`, `internal/dpa` and `go.mod` since the version you have (`go version -m "$(which data-release)"` prints its commit).

2. Make the active key. The private key goes to the clipboard, the public one to the screen:

   ```bash
   data-release keygen | pbcopy
   ```

   Save it in KeePassXC as the password of an entry called `DELISTD_DATA_KEY` in the group `env/delistd-data`, with the URL `https://delistd-data.kp-env.invalid` (`kp-env` finds entries by it). Then empty the clipboard (`pbcopy </dev/null`), and if you use a clipboard manager, delete the key from there. The public key is not secret.

3. Make the backup key with the same command. Save it in Apple Passwords, and not in KeePassXC: losing or leaking one store must not take both keys.

4. Put both public keys in `releaseKeys` in `internal/dataset/keys.go`, the active one first. The order matters: a later key can revoke an earlier one, never the other way round.

5. Create the repository `drumandbytes/delistd-data` (it is in `dnb-tf`) and turn on immutable releases in its settings, under General, Releases. It is separate so that its "latest" release is never an app release. While it is private, signing and publishing work, but `delistd update` finds nothing: make it public before 4.0 is released.

6. Reinstall the tool, check both keys, then publish the first release. For the backup key, copy it from Apple Passwords first:

   ```bash
   data-release check-key
   ```

   ```bash
   data-release check-key --key-cmd pbpaste
   ```

## If something goes wrong

**The active key is lost.** Sign with the backup: copy it, then run `data-release sign --key-cmd pbpaste`. Make a new key and ship it in the next app release.

**The active key may be stolen.** Publish at once with the backup key and revoke the active one:

```bash
data-release sign --key-cmd pbpaste --revoke <active key id>
```

This works even if the thief dated a release ahead (the app accepts at most 48 hours). Apps learn of the revocation when their user next runs an update. Then ship an app release with the active key replaced.

**The backup key may be stolen.** It outranks the active key, so a data release cannot fix this. Ship an app release without it.

**Both keys are lost.** Users keep the lists they have. Ship an app release with new keys.

## Format

A release has two files:

- `manifest.json`: a JSON envelope with the manifest as base64 bytes and its Ed25519 signatures. The signature covers `delistd-data-v1\n` followed by those bytes. The manifest has the format version (`schema`), the date, the source commit, the SHA-256 of the lists and any revoked key ids.
- `bundle.json.gz`: the four YAML files from `data/`, as one JSON object.

The app refuses a release that is older than the last one it saw, dated more than 48 hours ahead, not matching its hash, or over the size limits. It ignores one issued before the commit the app was built from, because the built-in lists are newer. `--force` skips only the check for more than 20% changed entries.

Within `schema` 1 the YAML may gain optional fields. An older app refuses a list with a value it doesn't know, such as a new region or checklist category, so adding one needs a new `schema`.

The app keeps one file, `~/.delistd/data-release.json`, and verifies it each time it loads it. After an app upgrade the lists built into the new version are used until the user installs a release newer than the app.

The lists are still edited in `data/` in the delistd repository and built into every app release, so a new install works without a download. `delistd-data` holds only the signed releases. `data/brokers.yaml` on `main` stays where it is: Delistd up to 3.x downloads that file directly, unsigned.
