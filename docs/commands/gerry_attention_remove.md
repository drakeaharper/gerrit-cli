## gerry attention remove

Remove people from the attention set

```
gerry attention remove <change> <account>... [flags]
```

### Examples

```
  gerry attention remove 12345 self --reason "Reviewed"
```

### Options

```
  -h, --help            help for remove
      --reason string   reason shown in the change's history (default "Updated with gerry")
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

* [gerry attention](gerry_attention.md)	 - Show or change who a change is waiting on

