## gerry diff

Show a patch set's diff

### Synopsis

Show a patch set's diff as unified text. With no files, shows every file
the patch set changes. --base compares against an earlier patch set.

```
gerry diff <change> [file...] [flags]
```

### Examples

```
  gerry diff 12345
  gerry diff 12345 src/app.ts -U 10
  gerry diff 12345 -p 3 --base 2
  gerry diff 12345 src/app.ts --json
```

### Options

```
      --base string       compare against this patch set instead of the parent
  -U, --context int       lines of context around each change (default 3)
  -h, --help              help for diff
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

