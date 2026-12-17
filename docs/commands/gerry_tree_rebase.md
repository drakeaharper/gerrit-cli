## gerry tree rebase

Rebase current worktree

### Synopsis

Rebase the current worktree onto the specified branch or main branch.
If no branch is specified, rebases onto the main branch.
Must be run from within a worktree.

```
gerry tree rebase [branch] [flags]
```

### Options

```
  -h, --help          help for rebase
  -i, --interactive   Run interactive rebase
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

