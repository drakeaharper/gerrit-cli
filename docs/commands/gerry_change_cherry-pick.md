## gerry change cherry-pick

Cherry-pick a patch set onto another branch, on the server

### Synopsis

Create a new change on another branch from a patch set, without a local
checkout. For a local cherry-pick use 'gerry cherry'.

```
gerry change cherry-pick <change> <branch> [flags]
```

### Examples

```
  gerry change cherry-pick 12345 release-1.2
  gerry change cherry-pick 12345 release-1.2 -m "Backport widget fix" --allow-conflicts
```

### Options

```
      --allow-conflicts   create the change even with conflicts
  -h, --help              help for cherry-pick
  -m, --message string    commit message for the new change
  -p, --patchset string   patch set number, or current (default "current")
      --topic string      topic for the new change
```

### Options inherited from parent commands

```
      --config string      config file (default $GERRY_CONFIG or ~/.gerry/config.json)
      --dry-run            print write requests to stderr instead of sending them
      --json               print machine-readable JSON
      --no-color           disable colored output (also NO_COLOR)
      --no-input           never prompt; fail when a value is missing
      --timeout duration   timeout for each Gerrit request (default 1m0s)
  -v, --verbose            log requests and debug details to stderr
```

### SEE ALSO

* [gerry change](gerry_change.md)	 - Less common change operations: create, move, delete, inspect

