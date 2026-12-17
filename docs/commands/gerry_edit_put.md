## gerry edit put

Replace or add a file in the pending edit

### Synopsis

Reads the new content from --from, or from stdin when --from is not given.

```
gerry edit put <change> <file> [flags]
```

### Examples

```
  gerry edit put 12345 src/app.ts --from ./app.ts
  printf 'v2\n' | gerry edit put 12345 VERSION
```

### Options

```
      --from string   local file to upload (default stdin)
  -h, --help          help for put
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

