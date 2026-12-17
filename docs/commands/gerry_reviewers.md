## gerry reviewers

List reviewers and CCs, or suggest new ones

### Synopsis

With only a change, lists its reviewers with their current votes. Use
'gerry share' and 'gerry unshare' to add or remove them.

```
gerry reviewers <change> [flags]
```

### Examples

```
  gerry reviewers 12345
  gerry reviewers suggest 12345 ali
```

### Options

```
  -h, --help   help for reviewers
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
* [gerry reviewers suggest](gerry_reviewers_suggest.md)	 - Suggest people or groups to review a change

