## gerry blame

Show which commits last touched each line range of a file

```
gerry blame <change> <file> [flags]
```

### Examples

```
  gerry blame 12345 src/app.ts
  gerry blame 12345 src/app.ts --base   # blame the file before the change
```

### Options

```
      --base              blame the file as it was before the change
  -h, --help              help for blame
  -p, --patchset string   patch set number, or current (default "current")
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

