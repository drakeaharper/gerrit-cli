## gerry comments mine

Crawl every comment you left across many changes

### Synopsis

Collect the comments one person left across every change matching a query.

Gerrit has no "all comments by user" endpoint, so this walks the search API for
matching changes and pulls each change's comments, keeping only the ones by the
target author. Comments are grouped into their reply threads, so a reply from
the change owner is available as context with --thread.

By default it collects your own comments on every change you have commented on.
Narrow it with --owner, --project, --since, or --query.

Examples:
  # Everything you have ever said, newest change first
  gerry comments mine

  # Your review comments on one author's changes, as JSON for further analysis
  gerry comments mine --owner ashafovaloff@instructure.com --format json -o review-log.json

  # Include the replies you got, so each thread reads as a conversation
  gerry comments mine --owner ashafovaloff@instructure.com --thread

  # Only what is still unresolved, this quarter, in one repo
  gerry comments mine --unresolved --since 2026-04-01 --project canvas-lms

  # Someone else's review comments, as a markdown digest
  gerry comments mine --author ashafovaloff@instructure.com --format markdown

```
gerry comments mine [flags]
```

### Options

```
      --author string     Whose comments to collect (email, username, or 'self') (default "self")
      --concurrency int   Number of changes to fetch in parallel (default 8)
  -f, --format string     Output format: text, json, markdown (default "text")
  -h, --help              help for mine
  -n, --limit int         Maximum changes to crawl (0 = all matching)
      --no-messages       Skip change-level messages (inline comments only)
  -o, --output string     Write output to a file instead of stdout
      --owner string      Only changes owned by this account (email, username, or 'self')
      --page-size int     Changes per search API page (default 100)
      --project string    Only changes in this project
  -q, --query string      Extra raw Gerrit query terms to AND in
      --raw-messages      Keep Gerrit's auto-generated change messages ("Patch Set 1: (5 comments)")
      --since string      Only changes updated on or after this date (YYYY-MM-DD)
      --status string     Only changes with this status (open, merged, abandoned)
      --thread            Include other people's comments in each matched thread
      --unresolved        Only threads that are still unresolved
      --until string      Only changes updated before this date (YYYY-MM-DD)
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

* [gerry comments](gerry_comments.md)	 - View and manage comments on a change

