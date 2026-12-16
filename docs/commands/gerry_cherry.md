## gerry cherry

Cherry-pick a change

### Synopsis

Fetch and cherry-pick a change. If patchset is not specified, uses the current patch set.

```
gerry cherry <change-id> [patchset] [flags]
```

### Options

```
  -h, --help        help for cherry
  -n, --no-commit   Don't commit the cherry-pick
      --no-verify   Skip git hooks during cherry-pick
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

* [gerry](gerry.md)	 - Gerrit Code Review from the terminal

