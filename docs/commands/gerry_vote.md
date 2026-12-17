## gerry vote

Vote on review labels for a change

### Synopsis

Post label votes (Code-Review, QA-Review, Product-Review, Lint-Review, Verified)
on a Gerrit change. Use shortcut flags for common labels or -l NAME=VALUE for any label.

With only -m and no label flags, posts a message-only change comment (no vote).

Examples:
  gerry vote 12345 --cr +2
  gerry vote 12345 --cr +1 --qa +1 -m "LGTM"
  gerry vote 12345 --pr +1 --verified +1
  gerry vote 12345 -l Code-Review=+2 -l QA-Review=+1
  gerry vote 12345 -m "responded to feedback"   # message only, no vote

```
gerry vote <change-id> [flags]
```

### Options

```
      --cr int              Code-Review vote (-2..+2)
  -h, --help                help for vote
  -l, --label stringArray   Arbitrary label vote NAME=VALUE (repeatable)
      --lint int            Lint-Review vote
  -m, --message string      Optional message to attach
      --pr int              Product-Review vote
      --qa int              QA-Review vote
      --verified int        Verified vote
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

