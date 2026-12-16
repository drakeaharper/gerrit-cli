## gerry analyze

Analyze merged changes across repositories

### Synopsis

Analyze merged changes across all repositories or a specific repository within a date range.
This command fetches all merged changes and generates statistics about contributions,
repositories, and timelines. Supports pagination for large result sets.

Examples:
  # Analyze all repositories for the current year
  gerry analyze --start-date 2025-01-01 --end-date 2025-12-31

  # Analyze a specific repository
  gerry analyze --repo canvas-lms --start-date 2025-01-01

  # Save output to a file
  gerry analyze --start-date 2025-01-01 --output analysis.md

  # Get JSON output
  gerry analyze --start-date 2025-01-01 --format json --output changes.json

  # Analyze last 30 days in a specific repo
  gerry analyze --repo canvas-lms --start-date 2025-11-10 --end-date 2025-12-10


```
gerry analyze [flags]
```

### Options

```
  -e, --end-date string     End date (YYYY-MM-DD) (default "2026-12-16")
  -f, --format string       Output format: markdown, json, csv (default "markdown")
  -h, --help                help for analyze
      --max-changes int     Maximum total changes to fetch (safety limit) (default 10000)
  -o, --output string       Output file (default: stdout)
      --page-size int       Number of results per page (default 500)
  -r, --repo string         Filter by specific repository (project)
  -s, --start-date string   Start date (YYYY-MM-DD) (default "2026-01-01")
      --timeout int         Request timeout in seconds (default: 300) (default 300)
```

### Options inherited from parent commands

```
      --config string   config file (default $GERRY_CONFIG or ~/.gerry/config.json)
      --dry-run         print write requests to stderr instead of sending them
      --json            print machine-readable JSON
      --no-color        disable colored output (also NO_COLOR)
      --no-input        never prompt; fail when a value is missing
  -v, --verbose         log requests and debug details to stderr
```

### SEE ALSO

* [gerry](gerry.md)	 - Gerrit Code Review from the terminal

