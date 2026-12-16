## gerry api

Send any REST request to Gerrit (raw escape hatch)

### Synopsis

Send a request to any Gerrit REST path with gerry's credentials, retries,
dry-run and XSSI handling. The path is relative to the authenticated /a/ root;
a leading /a/ is accepted and dropped. Query strings may be part of the path or
passed with -q. JSON responses are printed indented; others are printed as-is.

Examples:
  gerry api GET /config/server/version
  gerry api GET '/changes/?q=status:open+owner:self&n=5'
  gerry api GET /changes/12345/comments -q enable-context=true
  gerry api POST /changes/12345/revisions/current/review --body '{"message":"LGTM"}' --dry-run
  gerry api PUT /changes/12345/edit/src%2Fmain.go --raw-body main.go
  gerry api GET /Documentation/ -q q=rebase --anonymous

```
gerry api <METHOD> <path> [flags]
```

### Options

```
      --anonymous           send without credentials and without the /a/ prefix
      --body string         JSON body: inline JSON, a file path, or - for stdin
      --decode              base64-decode the response (file content endpoints)
  -h, --help                help for api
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

