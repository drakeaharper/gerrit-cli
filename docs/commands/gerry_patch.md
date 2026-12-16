## gerry patch

Print a patch set as a git-format patch

```
gerry patch <change> [flags]
```

### Examples

```
  gerry patch 12345 > change.patch
  gerry patch 12345 | git apply
```

### Options

```
  -h, --help              help for patch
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

