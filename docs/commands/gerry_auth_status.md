## gerry auth status

Show which source supplies the credential

### Synopsis

Show the server, user, and where the credential comes from. With --check,
also call Gerrit to confirm it works.

Examples:
  gerry auth status
  gerry auth status --check --json

```
gerry auth status [flags]
```

### Options

```
      --check   call Gerrit to confirm the credential works
  -h, --help    help for status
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

* [gerry auth](gerry_auth.md)	 - Show, store, or move the Gerrit HTTP credential

