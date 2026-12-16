## gerry attention

Show or change who a change is waiting on

### Synopsis

With only a change, lists its attention set: the people Gerrit thinks
need to act next.

```
gerry attention <change> [flags]
```

### Examples

```
  gerry attention 12345
  gerry attention add 12345 alice --reason "Please take a look"
  gerry attention remove 12345 self
```

### Options

```
  -h, --help   help for attention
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
* [gerry attention add](gerry_attention_add.md)	 - Add people to the attention set
* [gerry attention remove](gerry_attention_remove.md)	 - Remove people from the attention set

