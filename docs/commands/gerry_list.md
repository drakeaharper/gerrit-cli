## gerry list

List changes

### Synopsis

List your open changes or changes that need your review.

```
gerry list [flags]
```

### Options

```
      --detailed        Show detailed information
  -h, --help            help for list
  -n, --limit int       Maximum number of changes to show (default 25)
      --reviewer        Show changes that need your review
      --status string   Filter by status (open, merged, abandoned) (default "open")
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

