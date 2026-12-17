## gerry completion bash

Generate the autocompletion script for bash

### Synopsis

Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(gerry completion bash)

To load completions for every new session, execute once:

#### Linux:

	gerry completion bash > /etc/bash_completion.d/gerry

#### macOS:

	gerry completion bash > $(brew --prefix)/etc/bash_completion.d/gerry

You will need to start a new shell for this setup to take effect.


```
gerry completion bash
```

### Options

```
  -h, --help              help for bash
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

