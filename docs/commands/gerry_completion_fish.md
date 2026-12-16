## gerry completion fish

Generate the autocompletion script for fish

### Synopsis

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	gerry completion fish | source

To load completions for every new session, execute once:

	gerry completion fish > ~/.config/fish/completions/gerry.fish

You will need to start a new shell for this setup to take effect.


```
gerry completion fish [flags]
```

### Options

```
  -h, --help              help for fish
      --no-descriptions   disable completion descriptions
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

* [gerry completion](gerry_completion.md)	 - Generate the autocompletion script for the specified shell

