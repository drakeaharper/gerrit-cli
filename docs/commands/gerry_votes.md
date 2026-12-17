## gerry votes

Show every vote on a change, or delete one

```
gerry votes <change> [flags]
```

### Examples

```
  gerry votes 12345
  gerry votes delete 12345 Code-Review
  gerry votes delete 12345 Verified --account ci-bot
```

### Options

```
  -h, --help   help for votes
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
* [gerry votes delete](gerry_votes_delete.md)	 - Delete a vote (your own by default)

