## gerry comments add

Add a new inline comment on a file

### Synopsis

Add a new inline comment on a specific file and line of a change.

Use --batch to post many comments in a single REST call. The batch file is a
JSON array of objects with fields: file, line, message, unresolved (optional,
defaults to true). Pass "-" to read from stdin.

Examples:
  gerry comments add 12345 -f main.go -l 42 -m "Consider renaming this"
  gerry comments add 12345 --batch comments.json
  cat comments.json | gerry comments add 12345 --batch -
  gerry comments add 12345   # interactive prompts

Batch JSON shape:
  [
    {"file": "main.go", "line": 10, "message": "rename"},
    {"file": "main.go", "line": 42, "message": "nit", "unresolved": false},
    {"file": "util.go", "line": 7,  "message": "dead code"}
  ]

```
gerry comments add <change-id> [flags]
```

### Options

```
      --batch string     Path to JSON file with multiple comments, or "-" for stdin
  -f, --file string      File path to comment on
  -h, --help             help for add
  -l, --line int         Line number to comment on
  -m, --message string   Comment message
      --unresolved       Mark new comment thread as unresolved (default true)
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

* [gerry comments](gerry_comments.md)	 - View and manage comments on a change

