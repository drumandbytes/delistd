# Upgrading to 4.0

4.0 removes the things [stability.md](stability.md) listed as going away. The latest 3.x prints a note for each one that applies to your setup, so the easiest path is: upgrade to the latest 3.x, run any command that sends or reads mail (or open the web UI), act on the notes, then upgrade to 4.0. If you see no notes, only the next section can matter to you.

## Companies that hold only work contact details

Some companies sell the contact details of people at work: name, job title, work email and phone. The broker list now marks 54 of them `b2b`, such as ZoomInfo, Apollo.io, Cognism and Lusha, and 4.0 does not write to a marked broker unless you ask it to. 3.x ignores the mark and writes to them like any other broker.

To keep writing to them:

```bash
delistd config set options.b2b true
```

Or tick "Include companies that hold work contact details" in Settings. Requests already sent stay in your history, and replies to them are still read.

## A shorter menu

The web UI's menu is now Home, To do, Brokers, Accounts and Settings. Old addresses redirect, so bookmarks keep working.

| 3.x | 4.0 |
|---|---|
| Tasks, Forms, Pipeline's Action Required, Automation approvals | To do |
| Pipeline's Responses | To do → Replies |
| Pipeline's Scan Inbox, Reclassify, Check bounces, Unmatched replies | To do → Inbox tools |
| Pipeline's request list | Brokers → Requests |
| History | Brokers → History |

## A copy of each email

New and off by default: `options.bcc_self` also sends each email to your own address. While it is on, the daily limit is halved. See [email-providers.md](email-providers.md#a-copy-of-each-email).

## `global` in the region list

In 3.x, `global` anywhere in `options.regions` made the list match every broker. In 4.0 it is a region like the others:

| `options.regions` | 3.x reached | 4.0 reaches |
|---|---|---|
| `[eu, global]` | every broker | European and global brokers, the same as `[eu]` |
| `[us, global]` | every broker | US and global brokers, the same as `[us]` |
| `[global]` | every broker | only the global brokers |
| empty | every broker | every broker |

**If your list has `global` in it, 4.0 writes to fewer brokers than before.** To keep reaching every broker, empty the list:

```bash
delistd config set options.regions ""
```

Requests already sent stay in your history. `--region` on the command line does not change: it has always been an exact filter.

## 1.x config files

4.0 does not convert a `config.yaml` written by 1.x. It recognises one by its top-level `profile:` block, stops with a message and leaves the file alone. To convert it, either load it once with any 3.x release (run a command that sends or reads mail, or open the web UI), or edit it yourself:

```yaml
# 1.x
profile:
  first_name: Jane
  last_name: Doe
```

```yaml
# 2.x and later
profiles:
  - id: default
    first_name: Jane
    last_name: Doe
```

Keep `id: default`: your history is stored under it.

A country written as a name (`country: Germany`) still works. Delistd reads it as the ISO code and writes the code the next time it saves the file.

A mail password written into the file in plain text is still encrypted on the next load. The backup it leaves is now called `config.yaml.bak`. An existing `config.yaml.1x.bak` is not used by anything; you can delete it.

## A schedule installed under the Eraser name

Before 2.4 the OS schedule ran the `eraser` command, which has been gone since 3.0. 4.0 no longer looks for such a job, and `delistd schedule install` and `remove` no longer clean it up. If you still have one, remove it by hand and run `delistd schedule install`:

```bash
# macOS
launchctl bootout gui/$(id -u)/com.drumandbytes.eraser.auto
rm ~/Library/LaunchAgents/com.drumandbytes.eraser.auto.plist

# Linux
systemctl --user disable --now eraser-auto.timer
rm ~/.config/systemd/user/eraser-auto.timer ~/.config/systemd/user/eraser-auto.service
```

## The `~/.eraser` directory

4.0 only uses `~/.delistd`. If `~/.eraser` still holds a config or history and `~/.delistd` holds neither, every command stops and says so, because starting empty would forget which brokers you already wrote to. Move the directory:

```bash
mv ~/.eraser ~/.delistd
```

If an empty `~/.delistd` already exists, move the contents into it instead. If you use the OS schedule, run `delistd schedule install` afterwards: the installed job names the old config path. In Docker or Kubernetes, change the mount path of your volume from `/home/nonroot/.eraser` to `/home/nonroot/.delistd`.

## Passwords stored before 2.3

Mail passwords saved under the Eraser name were sealed with a different key. 3.x re-seals them the first time it loads the config, except when the file is read-only or protected by a passphrase. 4.0 cannot open one that was never re-sealed: it warns that it can't decrypt the password. Enter it again in Settings or with `delistd init`.

## Old command names

The names from before 3.9 are gone. Typing one gives an "unknown command" error that suggests the new group. Change them in scripts and cron jobs:

| Removed | Use instead |
|---|---|
| `delistd update-brokers` | `delistd update` |
| `delistd list-brokers` | `delistd brokers list` |
| `delistd add-broker` | `delistd brokers add` |
| `delistd mark-bounced <id>` | `delistd bounces mark <id>` |
| `delistd cleanup-bounces` | `delistd bounces clear` |
| `delistd status` | `delistd pipeline` for the totals, `delistd pipeline requests` for the recent requests |

The flags are the same. `delistd schedule status`, `audit-brokers` and `validate-brokers` are not affected.

## Updating the lists

`delistd update` now fetches a signed release with the broker list, the account checklist and the authorities, and refuses anything that is not signed with a Delistd key. It connects to `github.com` and `release-assets.githubusercontent.com` instead of `raw.githubusercontent.com`; change this if you allow outbound hosts one by one.

`--url` still takes the address of a `brokers.yaml` of your own, which is not signed. A script that passed the old default address should drop `--url`.

## MCP server

`delistd mcp` is no longer experimental. The tools' names, arguments and results are part of the [stability contract](stability.md) from 4.0. Nothing changed in them, so your client setup and approval entries stay as they are.
