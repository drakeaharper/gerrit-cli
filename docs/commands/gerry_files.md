## gerry files

List the files a patch set changes

```
gerry files <change> [flags]
```

### Examples

```
  gerry files 12345
  gerry files 12345 -p 2 --base 1
  gerry files 12345 --json | jq -r 'keys[]'
```

### Options

```
      --base string       compare against this patch set instead of the parent
  -h, --help              help for files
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

