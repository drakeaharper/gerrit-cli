## gerry unshare

Remove reviewers or CCs from changes (defaults to you)

### Synopsis

Remove reviewers or CCs from one or more Gerrit changes.

With no --reviewer, removes you. Removing a reviewer also deletes any votes
they cast on the change.

Examples:
  gerry unshare 12345
  gerry unshare 12345 23456 34567
  gerry unshare 12345 -r john.doe -r learning-experience

```
gerry unshare <change-id>... [flags]
```

### Options

```
  -h, --help                   help for unshare
  -r, --reviewer stringArray   Reviewer or CC to remove (repeatable, default: you)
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

