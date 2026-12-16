## gerry rebase

Rebase a change onto a new base

### Synopsis

Rebase a Gerrit change using the server-side rebase API.

By default, rebases the change onto the target branch's HEAD.
Use --base to specify a different base commit or change.

Examples:
  gerry rebase 12345
  gerry rebase 12345 --base main
  gerry rebase 12345 --base abc123def
  gerry rebase 12345 --base 67890~2
  gerry rebase 12345 --allow-conflicts

```
gerry rebase <change-id> [flags]
```

### Options

```
      --allow-conflicts   Allow rebasing with conflicts (creates conflict markers)
  -b, --base string       Base to rebase onto (commit SHA, branch, or change~patchset)
  -h, --help              help for rebase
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

