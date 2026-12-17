## gerry search

Search changes with a raw Gerrit query

### Synopsis

Search changes using a raw Gerrit search query.

The query is passed through to Gerrit unchanged, so any Gerrit search
operator is supported.

Examples:
  gerry search "owner:pat@example.com status:open i18next migrate label:Verified+1"
  gerry search "project:demo/app status:merged"
  gerry search 'message:"fix flaky" status:open'
  gerry search --saved mine-ui is:wip

```
gerry search QUERY [flags]
```

### Options

```
      --detailed       Show detailed information
  -h, --help           help for search
  -n, --limit int      Maximum number of changes to show (default 25)
      --saved string   run a saved search (see 'gerry saved'), adding any other terms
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

