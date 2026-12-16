## gerry edit cat

Print a file as it is in the pending edit

```
gerry edit cat <change> <file> [flags]
```

### Options

```
  -h, --help   help for cat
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

