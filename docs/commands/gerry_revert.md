## gerry revert

Create a change that reverts a merged change

```
gerry revert <change> [flags]
```

### Examples

```
  gerry revert 12345
  gerry revert 12345 -m "Revert: breaks login" --topic hotfix
```

### Options

```
  -h, --help             help for revert
  -m, --message string   commit message for the revert
      --topic string     topic for the revert change
      --wip              create the revert as work in progress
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

