## gerry votes delete

Delete a vote (your own by default)

```
gerry votes delete <change> <label> [flags]
```

### Examples

```
  gerry votes delete 12345 Code-Review
  gerry votes delete 12345 Verified --account ci-bot --notify NONE
```

### Options

```
      --account string   whose vote to delete (default "self")
  -h, --help             help for delete
      --notify string    who to email: NONE, OWNER, OWNER_REVIEWERS or ALL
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

* [gerry votes](gerry_votes.md)	 - Show every vote on a change, or delete one

