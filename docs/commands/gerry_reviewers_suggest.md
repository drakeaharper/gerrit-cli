## gerry reviewers suggest

Suggest people or groups to review a change

```
gerry reviewers suggest <change> [query] [flags]
```

### Examples

```
  gerry reviewers suggest 12345 ali -n 5
```

### Options

```
      --cc          suggest CCs instead of reviewers
  -h, --help        help for suggest
  -n, --limit int   most suggestions to show (default 10)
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

* [gerry reviewers](gerry_reviewers.md)	 - List reviewers and CCs, or suggest new ones

