---
name: gerry
description: Review and manage Gerrit changes with the gerry CLI or its MCP tools. Use when the user mentions a Gerrit change number, a review queue, CI failures on a change, comment threads, votes, or any Gerrit REST call.
---

# gerry

gerry is a Gerrit CLI. Every read takes `--json`, every write takes
`--dry-run`, and exit codes say what went wrong. The MCP server
(`gerry mcp`) exposes the same commands as tools; prefer the tools
when they are connected, and the CLI otherwise.

## Before acting

- Run `gerry auth status --check --json` if a call fails with exit 3 or 4.
- Add `--json` to reads and parse the result. Field names are listed in
  the repo's `docs/json.md`; `details`, `diff`, `files` and similar print
  Gerrit's own JSON, documented by Gerrit.
- Add `--no-input` so nothing waits on a prompt.
- Preview any write with `--dry-run` first when the user has not asked
  for that exact write. The request goes to stderr; nothing is sent.

## Reading a change

| Need | Command |
|---|---|
| What needs my review | `gerry list --reviewer --json`, `gerry team --json` |
| Search | `gerry search "<gerrit query>" --json -n 50` |
| Labels, requirements, commit | `gerry details <change> --json` |
| Files and diff | `gerry files <change> --json`, `gerry diff <change> [file...] -U 5` |
| One file | `gerry cat <change> <file>` |
| Open threads | `gerry comments <change> --json` (`--all` for resolved too) |
| History and bots | `gerry messages <change> --no-auto` |
| CI failures | `gerry failures <change> --json` |
| Stack | `gerry related <change>` |
| Mergeable, actions | `gerry change mergeable <change>`, `gerry change actions <change>` |

## Writing

| Need | Command |
|---|---|
| Message only | `gerry comment <change> -m "..."` |
| Vote | `gerry vote <change> -l Code-Review=+1 -m "..."` |
| Full review with inline comments | `gerry review <change> --input review.json` (a ReviewInput object; `-` reads stdin) |
| Reply or resolve | `gerry comments reply <change> -t <index> -m "..."`, `gerry comments resolve <change> -t <index>` |
| Reviewers, attention | `gerry share <change> -r <user> --cc <group>`, `gerry attention add <change> <user>` |
| Drafts | `gerry drafts <change>`, `gerry drafts add ...`, `gerry drafts publish <change>` |

Thread indexes come from `gerry comments --json` (`index`). They count
every thread, resolved or not, so an index means the same thread in
every view.

Replies work on threads whose file left the latest patch set: gerry
tries the current patch set, then the newest one that still has the
file, then a draft on the thread's own patch set. When it reports that
none worked, post a change-level message instead.

## Anything else

`gerry endpoints <filter>` lists all 335 REST endpoints with IDs.
`gerry call <id> key=value ...` calls one (path and query parameters
both work), and `gerry api <METHOD> <path>` sends anything, including
plugin endpoints.

## Ask the user first

Get explicit approval before `submit`, `abandon`, `change delete`,
`branch delete`, `tag delete`, a Code-Review+2 or -2, or any write to a
change the user does not own. Show the `--dry-run` output when asking.

## Exit codes

0 ok, 2 bad arguments, 3 config or missing credential, 4 auth (401),
5 forbidden, 6 not found, 7 conflict (409/412), 8 bad request,
9 network or server error, 1 anything else. With `--json`, errors are a
JSON object on stderr that includes Gerrit's own message.
