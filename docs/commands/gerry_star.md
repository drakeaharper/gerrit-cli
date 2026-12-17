## gerry star

Star a change, or unstar it with --off

### Synopsis

Starred changes show up in 'gerry search is:starred'.

```
gerry star <change> [flags]
```

### Examples

```
  gerry star 12345
  gerry star 12345 --off
```

### Options

```
  -h, --help   help for star
      --off    remove the star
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

