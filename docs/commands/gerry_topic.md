## gerry topic

Show, set or clear a change's topic

```
gerry topic <change> [topic] [flags]
```

### Examples

```
  gerry topic 12345
  gerry topic 12345 widgets
  gerry topic 12345 --clear
```

### Options

```
      --clear   remove the topic
  -h, --help    help for topic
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

