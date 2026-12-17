## gerry branch create

Create a branch

```
gerry branch create <project> <name> [flags]
```

### Examples

```
  gerry branch create demo/app release-1 --revision main
```

### Options

```
  -h, --help              help for create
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

* [gerry branch](gerry_branch.md)	 - List, show, create and delete branches

