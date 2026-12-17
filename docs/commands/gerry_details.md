## gerry details

Show change details

### Synopsis

Show a change: status, labels and votes, reviewers, and the commit message.

With --json, prints Gerrit's ChangeInfo with detailed labels and accounts, the
current revision and commit, submit requirements, and (with --files) the file
list of the current revision.

Examples:
  gerry show 12345
  gerry details 12345 --files
  gerry show 12345 --json | jq '.labels["Code-Review"].all'

```
gerry details <change-id> [flags]
```

### Options

```
      --files   Show list of changed files
  -h, --help    help for details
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

