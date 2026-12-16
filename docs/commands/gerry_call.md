## gerry call

Call a documented Gerrit endpoint by registry ID

### Synopsis

Call any endpoint from the registry (see 'gerry endpoints') by ID. Path
parameters are given as name=value and escaped for you, so project names and
file paths with slashes work. revision-id defaults to "current", and on read
endpoints account-id defaults to "self".

Examples:
  gerry call change.get-topic change-id=12345
  gerry call revision.list-files change-id=12345
  gerry call branch.list project-name=demo/app -q n=10
  gerry call revision.get-content change-id=12345 file-id=src/main.go --decode
  gerry call change.set-topic change-id=12345 --body '{"topic":"widgets"}' --dry-run

```
gerry call <endpoint-id> [param=value ...] [flags]
```

### Options

```
      --body string         JSON body: inline JSON, a file path, or - for stdin
      --decode              base64-decode the response (file content endpoints)
  -h, --help                help for call
  -q, --query stringArray   query parameter key=value (repeatable)
      --raw                 print the response body exactly as received
      --raw-body string     send a file (or - for stdin) as the body, unmodified
      --show-secret         print secrets that would otherwise be redacted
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

