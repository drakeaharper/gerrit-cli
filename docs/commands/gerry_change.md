## gerry change

Less common change operations: create, move, delete, inspect

### Examples

```
  gerry change create --project demo/app --branch main --subject "Spike"
  gerry change move 12345 release-1.2
  gerry change included-in 12345
  gerry change mergeable 12345 --json
```

### Options

```
  -h, --help   help for change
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
* [gerry change actions](gerry_change_actions.md)	 - List what you can do to a patch set (submit, rebase, ...)
* [gerry change check](gerry_change_check.md)	 - Run Gerrit's consistency check on a change
* [gerry change cherry-pick](gerry_change_cherry-pick.md)	 - Cherry-pick a patch set onto another branch, on the server
* [gerry change commit](gerry_change_commit.md)	 - Show a patch set's commit: parents, author, message
* [gerry change create](gerry_change_create.md)	 - Create an empty change on a branch
* [gerry change delete](gerry_change_delete.md)	 - Delete a change for good (new or abandoned changes only)
* [gerry change description](gerry_change_description.md)	 - Show or set a patch set's description
* [gerry change included-in](gerry_change_included-in.md)	 - List the branches and tags a merged change is in
* [gerry change mergeable](gerry_change_mergeable.md)	 - Check whether a patch set merges cleanly
* [gerry change message](gerry_change_message.md)	 - Replace the commit message (creates a new patch set)
* [gerry change move](gerry_change_move.md)	 - Move a change to another branch
* [gerry change private](gerry_change_private.md)	 - Mark a change private, or public again with --off
* [gerry change pure-revert](gerry_change_pure-revert.md)	 - Check whether a change is a pure revert of its target
* [gerry change submitted-together](gerry_change_submitted-together.md)	 - List the changes that would be submitted with this one

