## gerry edit message

Change the commit message in the pending edit

```
gerry edit message <change> [flags]
```

### Options

```
  -h, --help             help for message
  -m, --message string   the full new commit message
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

* [gerry edit](gerry_edit.md)	 - Change files on a change from the server, without a local checkout

