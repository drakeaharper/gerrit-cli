## gerry drafts delete

Delete drafts

```
gerry drafts delete <change> [draft-id...] [flags]
```

### Examples

```
  gerry drafts delete 12345 <draft-id>
  gerry drafts delete 12345 --all
```

### Options

```
      --all    delete every draft you have on the change
  -h, --help   help for delete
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

* [gerry drafts](gerry_drafts.md)	 - List, add, edit, delete and publish your draft comments

