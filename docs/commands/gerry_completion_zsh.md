## gerry completion zsh

Generate the autocompletion script for zsh

### Synopsis

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(gerry completion zsh)

To load completions for every new session, execute once:

#### Linux:

	gerry completion zsh > "${fpath[1]}/_gerry"

#### macOS:

	gerry completion zsh > $(brew --prefix)/share/zsh/site-functions/_gerry

You will need to start a new shell for this setup to take effect.


```
gerry completion zsh [flags]
```

### Options

```
  -h, --help              help for zsh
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

