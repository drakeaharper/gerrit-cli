## gerry tag create

Create a tag

```
gerry tag create <project> <name> [flags]
```

### Examples

```
  gerry tag create demo/app release-1 --revision main
  gerry tag create demo/app v1.0 --revision main -m "First release"
```

### Options

```
  -h, --help              help for create
  -m, --message string    annotation message (makes an annotated tag)
      --revision string   commit or ref to start from (default the project's HEAD)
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

* [gerry tag](gerry_tag.md)	 - List, show, create and delete tags

