## gerry update

Update gerry from its source checkout

### Synopsis

Pull the gerry source checkout you are in, rebuild it, and install the new
binary where gerry is installed now.

It refuses to run outside a gerry checkout, to pull over uncommitted
changes, and to replace a file at the install path that is not gerry.
--dry-run shows what it would do.

```
gerry update [flags]
```

### Examples

```
  cd ~/code/gerrit-cli && gerry update
  gerry update --skip-pull --dry-run
```

### Options

```
  -h, --help        help for update
      --skip-pull   rebuild the checkout as it is, without git pull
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

