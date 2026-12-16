## gerry attention add

Add people to the attention set

```
gerry attention add <change> <account>... [flags]
```

### Examples

```
  gerry attention add 12345 alice bob --reason "Ready for another look"
```

### Options

```
  -h, --help            help for add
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

