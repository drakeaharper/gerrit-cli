## gerry account query

Search accounts

```
gerry account query <query> [flags]
```

### Examples

```
  gerry account query "name:alex" -n 5
```

### Options

```
  -h, --help        help for query
  -n, --limit int   most results to return (default 25)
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

* [gerry account](gerry_account.md)	 - Read accounts: yours by default

