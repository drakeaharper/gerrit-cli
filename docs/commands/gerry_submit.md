## gerry submit

Submit (merge) a change

### Synopsis

Submit a change. Gerrit refuses unless every submit requirement is met;
'gerry details <change>' shows which are not.

```
gerry submit <change> [flags]
```

### Examples

```
  gerry submit 12345
  gerry submit 12345 --dry-run
```

### Options

```
  -h, --help            help for submit
      --notify string   who to email: NONE, OWNER, OWNER_REVIEWERS or ALL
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

