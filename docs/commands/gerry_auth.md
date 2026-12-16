## gerry auth

Show, store, or move the Gerrit HTTP credential

### Synopsis

gerry looks for the HTTP password or token in this order:
  1. GERRIT_HTTP_PASSWORD or GERRIT_TOKEN
  2. http_password in the config file (plaintext, kept for old configs)
  3. macOS keychain, service "gerry", account "<user>@<host>"
  4. ~/.netrc (or $NETRC), "machine <host> login <user> password ..."
No command prints the secret itself.

### Options

```
  -h, --help   help for auth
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
* [gerry auth login](gerry_auth_login.md)	 - Store a new HTTP credential
* [gerry auth logout](gerry_auth_logout.md)	 - Remove the stored credential from the keychain and config file
* [gerry auth migrate](gerry_auth_migrate.md)	 - Move a plaintext config-file password into the keychain or ~/.netrc
* [gerry auth status](gerry_auth_status.md)	 - Show which source supplies the credential

