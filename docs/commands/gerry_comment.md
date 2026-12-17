## gerry comment

Post a change-level comment (no vote)

### Synopsis

Post a plain, change-level (non-inline) comment on a change without
casting any label vote. Useful for responding to review feedback when the
inline thread is on a line a later patch set removed.

For inline comments and thread replies, see 'gerry comments'.

Examples:
  gerry comment 12345 -m "here is why the line was removed"

```
gerry comment <change-id> [flags]
```

### Options

```
  -h, --help             help for comment
  -m, --message string   Comment message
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

