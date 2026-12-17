## gerry comments reply

Reply to an inline comment thread

### Synopsis

Reply to an existing inline comment thread on a change.

Examples:
  gerry comments reply 12345 -t 1 -m "Thanks, fixed"
  gerry comments reply 12345   # interactive picker

```
gerry comments reply <change-id> [flags]
```

### Options

```
  -h, --help             help for reply
  -m, --message string   Reply message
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

