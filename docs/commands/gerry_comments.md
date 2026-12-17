## gerry comments

View and manage comments on a change

### Synopsis

View, reply to, add, resolve, or unresolve comments on a change.

Subcommands:
  reply      Reply to an inline comment thread
  add        Add a new inline comment on a file
  resolve    Mark a comment thread as resolved
  unresolve  Mark a comment thread as unresolved
  mine       Crawl every comment you left across many changes

When called without a subcommand, displays comments on the change.

```
gerry comments <change-id> [flags]
```

### Options

```
      --all    Show all comments (default: unresolved only)
  -h, --help   help for comments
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
* [gerry comments add](gerry_comments_add.md)	 - Add a new inline comment on a file
* [gerry comments mine](gerry_comments_mine.md)	 - Crawl every comment you left across many changes
* [gerry comments reply](gerry_comments_reply.md)	 - Reply to an inline comment thread
* [gerry comments resolve](gerry_comments_resolve.md)	 - Mark a comment thread as resolved
* [gerry comments unresolve](gerry_comments_unresolve.md)	 - Mark a comment thread as unresolved

