## gerry edit

Change files on a change from the server, without a local checkout

### Synopsis

A change edit is a pending patch set you build up on the server: put,
remove, move or restore files and change the commit message, then publish it
as a new patch set or discard it. Only you can see an edit until it is
published.

### Examples

```
  gerry edit put 12345 src/app.ts --from ./app.ts
  echo "fixed" | gerry edit put 12345 NOTES.md
  gerry edit message 12345 -m "Better subject"
  gerry edit show 12345
  gerry edit publish 12345
```

### Options

```
  -h, --help   help for edit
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
* [gerry edit cat](gerry_edit_cat.md)	 - Print a file as it is in the pending edit
* [gerry edit discard](gerry_edit_discard.md)	 - Throw away the pending edit
* [gerry edit message](gerry_edit_message.md)	 - Change the commit message in the pending edit
* [gerry edit mv](gerry_edit_mv.md)	 - Rename a file in the pending edit
* [gerry edit publish](gerry_edit_publish.md)	 - Publish the pending edit as a new patch set
* [gerry edit put](gerry_edit_put.md)	 - Replace or add a file in the pending edit
* [gerry edit rebase](gerry_edit_rebase.md)	 - Rebase the pending edit onto the latest patch set
* [gerry edit restore](gerry_edit_restore.md)	 - Undo the edit's changes to a file
* [gerry edit rm](gerry_edit_rm.md)	 - Delete a file in the pending edit
* [gerry edit show](gerry_edit_show.md)	 - Show the pending edit and the files it changes

