## gerry change move

Move a change to another branch

```
gerry change move <change> <branch> [flags]
```

### Examples

```
  gerry change move 12345 release-1.2 -m "Belongs on the release branch"
```

### Options

```
  -h, --help             help for move
  -m, --message string   message to add to the change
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

