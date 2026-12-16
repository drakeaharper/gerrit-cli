## gerry tree setup

Create a worktree for a Gerrit change or new work

### Synopsis

Create a git worktree for a specific Gerrit change or for new work.
This allows you to review changes or work on new features in isolation
without affecting your main working directory.

Use --name to create a worktree for new work without a change-id.
Otherwise, provide a change-id to fetch and review an existing change.

```
gerry tree setup [change-id] [patchset] [flags]
```

### Options

```
  -h, --help          help for setup
  -n, --name string   Custom name for worktree (for new work without change-id)
  -p, --path string   Base path for worktrees (default: ../worktrees)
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

