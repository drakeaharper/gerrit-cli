## gerry mcp

Run an MCP server on stdio so AI agents can use Gerrit

### Synopsis

Run a Model Context Protocol server over stdin and stdout. Each tool runs
the matching gerry command, with the same config, credentials and errors.

Tools are read-only unless --allow-writes is set. Even then, every write tool
takes dry_run, and nothing is ever submitted, abandoned or deleted: those stay
with a person at the terminal.

Register it with Claude Code:
  claude mcp add gerry -- gerry mcp
  claude mcp add gerry-rw -- gerry mcp --allow-writes

```
gerry mcp [flags]
```

### Options

```
      --allow-writes   offer tools that post reviews, replies and reviewers
  -h, --help           help for mcp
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

