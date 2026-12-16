## gerry drafts add

Save a draft comment without publishing it

```
gerry drafts add <change> [flags]
```

### Examples

```
  gerry drafts add 12345 -f src/app.ts -l 10 -m "Is this needed?"
  gerry drafts add 12345 -f src/app.ts -m "File-level note" --resolved
```

### Options

```
  -f, --file string       file path the draft is on
  -h, --help              help for add
  -l, --line int          line number (omit for a file-level draft)
  -m, --message string    draft text
  -p, --patchset string   patch set number, or current (default "current")
      --reply-to string   comment ID this draft replies to
      --resolved          mark the thread resolved when published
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

