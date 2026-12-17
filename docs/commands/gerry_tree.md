## gerry tree

Manage git worktrees for Gerrit changes

### Synopsis

Setup and cleanup git worktrees for reviewing Gerrit changes in isolation.

### Options

```
  -h, --help   help for tree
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
* [gerry tree cleanup](gerry_tree_cleanup.md)	 - Remove worktrees
* [gerry tree rebase](gerry_tree_rebase.md)	 - Rebase current worktree
* [gerry tree setup](gerry_tree_setup.md)	 - Create a worktree for a Gerrit change or new work

