## gerry watch

Wait until a change is verified, merged, submittable, or changes at all

### Synopsis

Poll a change until a condition holds, printing a line each time its state
changes. Exits 0 when the condition is met, 7 if the change is abandoned (or
merged while waiting for something else), and 9 after --max-wait.

  verified     a Verified vote (any value) on the current patch set
  merged       the change is merged
  submittable  Gerrit says it can be submitted
  change       anything about it changes (new patch set, vote, message)

```
gerry watch <change> [flags]
```

### Examples

```
  gerry watch 12345 --until verified && gerry failures 12345
  gerry watch 12345 --until merged --interval 2m --max-wait 2h
```

### Options

```
  -h, --help                help for watch
      --interval duration   time between checks (default 30s)
      --max-wait duration   give up after this long (0 waits forever) (default 1h0m0s)
      --until string        condition: verified, merged, submittable, change (default "verified")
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

