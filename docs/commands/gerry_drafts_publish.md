## gerry drafts publish

Publish every draft on the change, on all patch sets

```
gerry drafts publish <change> [flags]
```

### Examples

```
  gerry drafts publish 12345
  gerry drafts publish 12345 -m "Second pass done"
```

### Options

```
  -h, --help             help for publish
  -m, --message string   change-level message to post with the drafts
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

