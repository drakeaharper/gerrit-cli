## gerry fetch

Fetch a change

### Synopsis

Fetch a change and checkout to FETCH_HEAD. If patchset is not specified, fetches the current patch set.

```
gerry fetch <change-id> [patchset] [flags]
```

### Options

```
  -c, --checkout    Checkout to FETCH_HEAD after fetching (default true)
  -h, --help        help for fetch
      --no-verify   Skip git hooks during checkout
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

