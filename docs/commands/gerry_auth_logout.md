## gerry auth logout

Remove the stored credential from the keychain and config file

### Synopsis

Remove gerry's keychain item and any plaintext password in the config
file. Entries in ~/.netrc and environment variables are left alone; remove
those by hand.

```
gerry auth logout [flags]
```

### Options

```
  -h, --help   help for logout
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

