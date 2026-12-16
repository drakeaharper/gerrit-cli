## gerry branch list

List branches

```
gerry branch list <project> [flags]
```

### Examples

```
  gerry branch list demo/app -m release
```

### Options

```
  -h, --help           help for list
  -n, --limit int      most results to return
  -m, --match string   only names containing this text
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

* [gerry branch](gerry_branch.md)	 - List, show, create and delete branches

