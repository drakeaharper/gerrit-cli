## gerry team

Show changes where you are a reviewer or CC'd

### Synopsis

Show changes where you are either a reviewer or CC'd on.

```
gerry team [flags]
```

### Options

```
      --all-verified    Include changes with all verified states (default: only Verified+1)
      --detailed        Show detailed information
  -f, --filter string   Additional Gerrit query filter (e.g., 'ownerin:learning-experience' or '-owner:user@example.com')
  -h, --help            help for team
  -n, --limit int       Maximum number of changes to show (default 25)
      --status string   Filter by status (open, merged, abandoned) (default "open")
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

