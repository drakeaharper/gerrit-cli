## gerry auth login

Store a new HTTP credential

### Synopsis

Prompt for (or read from stdin) an HTTP password or token, check it against
Gerrit, and store it in the keychain, ~/.netrc, or the config file.

Examples:
  gerry auth login
  pbpaste | gerry auth login --password-stdin --store netrc

```
gerry auth login [flags]
```

### Options

```
  -h, --help             help for login
      --password-stdin   read the credential from stdin
      --store string     keychain, netrc, or file (default keychain on macOS, else netrc)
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

* [gerry auth](gerry_auth.md)	 - Show, store, or move the Gerrit HTTP credential

