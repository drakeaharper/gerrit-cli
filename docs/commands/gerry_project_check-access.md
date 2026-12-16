## gerry project check-access

Check whether an account can use a ref or permission

```
gerry project check-access <project> [flags]
```

### Examples

```
  gerry project check-access demo/app --account alex --ref refs/heads/main --permission push
```

### Options

```
      --account string      account to check (default "self")
  -h, --help                help for check-access
      --permission string   permission to check, such as push or submit
      --ref string          ref to check, such as refs/heads/main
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

