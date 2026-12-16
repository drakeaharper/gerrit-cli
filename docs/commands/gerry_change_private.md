## gerry change private

Mark a change private, or public again with --off

```
gerry change private <change> [flags]
```

### Examples

```
  gerry change private 12345
  gerry change private 12345 --off
```

### Options

```
  -h, --help   help for private
      --off    make the change public again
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

* [gerry change](gerry_change.md)	 - Less common change operations: create, move, delete, inspect

