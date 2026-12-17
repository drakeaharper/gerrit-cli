## gerry project cat

Print a file from a commit in a project

```
gerry project cat <project> <commit-or-branch> <file> [flags]
```

### Examples

```
  gerry project cat demo/app main README.md
```

### Options

```
  -h, --help   help for cat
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

* [gerry project](gerry_project.md)	 - Read projects: list, config, access, labels, files

