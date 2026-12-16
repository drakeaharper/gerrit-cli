## gerry endpoints

List every Gerrit REST endpoint gerry can call

### Synopsis

List the endpoint registry: one row per endpoint in the Gerrit REST API
documentation. Use the ID with 'gerry call'. Flags in the last column:
admin (needs a global capability), perm (needs owner or ref permission),
3.7+ (not in Gerrit 3.6), dep (deprecated upstream), secret (response is
redacted unless --show-secret).

Examples:
  gerry endpoints
  gerry endpoints attention
  gerry endpoints --group branch --json

```
gerry endpoints [filter] [flags]
```

### Options

```
      --group string   only this group, such as change, revision, project
  -h, --help           help for endpoints
      --reads          only read endpoints
      --writes         only endpoints that change data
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

