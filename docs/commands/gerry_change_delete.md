## gerry change delete

Delete a change for good (new or abandoned changes only)

### Synopsis

Delete a change for good. Gerrit allows this only for changes that are
new or abandoned, and only for their owner or an admin. Unlike abandon, it
cannot be undone. Without a terminal, --yes is required.

```
gerry change delete <change> [flags]
```

### Examples

```
  gerry change delete 12345 --yes
```

### Options

```
  -h, --help   help for delete
  -y, --yes    do not ask for confirmation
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

