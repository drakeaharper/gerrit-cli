## gerry init

Initialize gerry configuration

### Synopsis

Set up the Gerrit connection. Run it with no flags for prompts, or pass
every value as flags to run it without a terminal.

The HTTP credential (password or token from Gerrit Settings > HTTP Credentials)
is stored where --store says: keychain (macOS default), netrc, or file
(plaintext in the config file, the old behavior).

Examples:
  gerry init
  gerry init --server gerrit.example.com --user pat --store keychain
  echo "$TOKEN" | gerry init --url https://review.example.org --user pat --password-stdin --store netrc

```
gerry init [flags]
```

### Options

```
  -f, --force            overwrite an existing configuration
  -h, --help             help for init
      --http-port int    HTTP(S) port when not 443
      --password-stdin   read the credential from stdin
      --project string   default project
      --server string    Gerrit hostname
      --store string     where to keep the credential: keychain, netrc, or file
      --url string       full Gerrit base URL, for servers on a path or odd port
      --user string      Gerrit username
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

