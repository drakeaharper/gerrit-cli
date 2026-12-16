## gerry cat

Print a file as it is in a patch set

```
gerry cat <change> <file> [flags]
```

### Examples

```
  gerry cat 12345 src/app.ts
  gerry cat 12345 src/app.ts -p 2
  gerry cat 12345 src/app.ts --parent 1   # the file before the change
```

### Options

```
  -h, --help              help for cat
      --parent int        print the file from this parent of the commit instead (1 for the first)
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

