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
