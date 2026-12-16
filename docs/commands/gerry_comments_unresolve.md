## gerry comments unresolve

Mark a comment thread as unresolved

### Synopsis

Mark a resolved comment thread as unresolved.

Examples:
  gerry comments unresolve 12345 -t 1
  gerry comments unresolve 12345   # interactive picker

```
gerry comments unresolve <change-id> [flags]
```

### Options

```
  -h, --help             help for unresolve
  -m, --message string   Optional message
  -t, --thread int       Thread index (from gerry comments output)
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

* [gerry comments](gerry_comments.md)	 - View and manage comments on a change

