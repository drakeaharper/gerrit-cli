## gerry update

Update gerry to the latest version

### Synopsis

Update gerry to the latest version by pulling from git and rebuilding.
This command must be run from within the gerry source directory.

```
gerry update [flags]
```

### Options

```
  -h, --help        help for update
      --skip-pull   Skip git pull and just rebuild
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

