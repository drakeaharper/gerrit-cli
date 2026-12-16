## gerry saved

Name Gerrit queries you run often

### Synopsis

Saved searches live in the config file under saved_searches. Run one
with 'gerry search --saved NAME', adding more terms after it if needed.

```
gerry saved [flags]
```

### Examples

```
  gerry saved add mine-ui "owner:self status:open project:demo/app"
  gerry search --saved mine-ui is:wip
  gerry saved
  gerry saved rm mine-ui
```

### Options

```
  -h, --help   help for saved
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
* [gerry saved add](gerry_saved_add.md)	 - Save a query under a name (replaces one with the same name)
* [gerry saved rm](gerry_saved_rm.md)	 - Forget a saved query

