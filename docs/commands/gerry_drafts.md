## gerry drafts

List, add, edit, delete and publish your draft comments

### Synopsis

With only a change, lists your unpublished draft comments on it.
Drafts are visible only to you until you publish them.

```
gerry drafts <change> [flags]
```

### Examples

```
  gerry drafts 12345
  gerry drafts add 12345 -f src/app.ts -l 10 -m "Is this needed?"
  gerry drafts edit 12345 <draft-id> -m "Reworded"
  gerry drafts delete 12345 --all
  gerry drafts publish 12345 -m "Second pass done"
```

### Options

```
  -h, --help   help for drafts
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
* [gerry drafts add](gerry_drafts_add.md)	 - Save a draft comment without publishing it
* [gerry drafts delete](gerry_drafts_delete.md)	 - Delete drafts
* [gerry drafts edit](gerry_drafts_edit.md)	 - Change a draft's message
* [gerry drafts publish](gerry_drafts_publish.md)	 - Publish every draft on the change, on all patch sets

