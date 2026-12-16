## gerry change create

Create an empty change on a branch

```
gerry change create [flags]
```

### Examples

```
  gerry change create --project demo/app --branch main --subject "Spike: try widgets"
  gerry change create --project demo/app --branch main --subject "Follow-up" --base-change 12345 --wip
```

### Options

```
      --base-change string   base the new change on this change
      --branch string        target branch
  -h, --help                 help for create
      --project string       project to create the change in
      --subject string       commit subject
      --topic string         topic
      --wip                  create as work in progress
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

* [gerry change](gerry_change.md)	 - Less common change operations: create, move, delete, inspect

