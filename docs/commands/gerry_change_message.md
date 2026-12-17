## gerry change message

Replace the commit message (creates a new patch set)

### Synopsis

Replace the commit message of the current patch set. Gerrit creates a new
patch set. Keep the Change-Id footer; gerry adds it back if it is missing.

```
gerry change message <change> [flags]
```

### Examples

```
  gerry change message 12345 -m "Better subject

Body text."
  gerry change message 12345 --from msg.txt
```

### Options

```
      --from string      read the message from a file, or - for stdin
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

* [gerry change](gerry_change.md)	 - Less common change operations: create, move, delete, inspect

