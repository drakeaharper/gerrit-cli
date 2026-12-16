## gerry share

Add reviewers or CCs to a change

### Synopsis

Add reviewers or CCs to a Gerrit change.

Examples:
  gerry share 12345 -r john.doe
  gerry share 12345 --cc learning-experience
  gerry share 12345 -r alice -r bob --cc my-team

```
gerry share <change-id> [flags]
```

### Options

```
      --cc stringArray         Add CC (can be user or group, repeatable)
  -h, --help                   help for share
  -r, --reviewer stringArray   Add reviewer (can be user or group, repeatable)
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

