## gerry project list

List projects you can see

```
gerry project list [flags]
```

### Examples

```
  gerry project list -p demo/ -n 20
```

### Options

```
  -h, --help            help for list
  -n, --limit int       most results to return
  -m, --match string    only names containing this text
  -p, --prefix string   only projects starting with this
      --type string     CODE, PERMISSIONS or ALL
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

* [gerry project](gerry_project.md)	 - Read projects: list, config, access, labels, files

