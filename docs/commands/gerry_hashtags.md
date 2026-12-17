## gerry hashtags

Show, add or remove a change's hashtags

```
gerry hashtags <change> [flags]
```

### Examples

```
  gerry hashtags 12345
  gerry hashtags 12345 --add needs-qa --remove draft
```

### Options

```
      --add strings      hashtags to add (comma-separated or repeated)
  -h, --help             help for hashtags
      --remove strings   hashtags to remove (comma-separated or repeated)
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

