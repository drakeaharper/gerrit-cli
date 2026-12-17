## gerry tree cleanup

Remove worktrees

### Synopsis

Remove git worktrees. If no argument is provided, lists all worktrees.
If a change-id is provided, removes the worktree for that change.
If a custom name is provided, removes the worktree with that name.
If a path is provided, removes the worktree at that path.

```
gerry tree cleanup [change-id|name|path] [flags]
```

### Options

```
  -f, --force   Force cleanup even if worktree has uncommitted changes
  -h, --help    help for cleanup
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

* [gerry tree](gerry_tree.md)	 - Manage git worktrees for Gerrit changes

