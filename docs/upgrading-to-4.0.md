# Upgrading to 4.0

4.0 removes the things [stability.md](stability.md) listed as going away. The latest 3.x prints a note for each one that applies to your setup, so the easiest path is: upgrade to the latest 3.x, run any command that sends or reads mail (or open the web UI), act on the notes, then upgrade to 4.0. If you see no notes, there is nothing to do.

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
