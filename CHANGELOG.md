# Changelog

## Unreleased (overhaul)

Work in progress on the `gerry-overhaul` branch. See
[docs/overhaul-plan.md](docs/overhaul-plan.md) and
[docs/overhaul-progress.md](docs/overhaul-progress.md).

### Added

- One REST client for every command: timeouts, retries with
  backoff for GET and HEAD, Retry-After, XSSI stripping, and
  errors that carry Gerrit's message.
- `gerry api <METHOD> <path>` for any REST call, `gerry call
  <endpoint-id>` for any of the 335 documented endpoints, and
  `gerry endpoints` to browse them.
- `gerry auth status|login|migrate|logout`. Credentials can come
  from `GERRIT_HTTP_PASSWORD`/`GERRIT_TOKEN`, the config file, the
  macOS keychain, or `~/.netrc`.
- Global `--json`, `--dry-run`, `--no-input`, `--timeout`,
  `--no-color`, `--config`. JSON field names are listed in
  [docs/json.md](docs/json.md).
- `init` takes every value as a flag and reads the secret from
  stdin, so it runs without a terminal.
- `show` as an alias of `details`.
- Review commands: `files`, `diff` (unified, with `-U` and
  `--base`), `cat`, `patch`, `related`, `messages`, `drafts`
  (`add`, `edit`, `delete`, `publish`), `attention` (`add`,
  `remove`), `reviewers` (`suggest`), `votes` (`delete`),
  `review` (flags or a ReviewInput file), `submit`, `abandon`,
  `restore`, `revert`, `wip`, `ready`, `topic`, `hashtags`.
- `edit` (`show`, `cat`, `put`, `rm`, `mv`, `restore`,
  `message`, `publish`, `rebase`, `discard`) to change files on
  the server without a checkout.
- `change` (`create`, `move`, `delete`, `private`, `message`,
  `description`, `included-in`, `submitted-together`,
  `mergeable`, `actions`, `check`, `commit`, `pure-revert`,
  `cherry-pick`), plus `blame` and `star`.
- `project`, `branch`, `tag`, `account`, `group`, `server`,
  `plugin` and `docs` read commands; `branch`/`tag` `create` and
  `delete`. `project commit` and `project cat` take a branch name
  as well as a SHA.
- `gerry mcp`: an MCP server on stdio with 12 read tools, and
  `post_review`, `reply_to_thread` and `add_reviewers` behind
  `--allow-writes`. Write endpoints through `call_endpoint` are
  refused unless writes are allowed.
- A Claude Code plugin (`.claude-plugin/`) with a `gerry` skill
  and the MCP server.
- `saved` (`add`, `rm`) and `search --saved NAME` for named queries.
- `watch <change> --until verified|merged|submittable|change`.
- `update` checks that it runs in a gerry checkout with no
  uncommitted changes, refuses to replace a file that is not gerry,
  installs by rename instead of overwriting, and supports
  `--dry-run`.
- `call` accepts an endpoint's query parameters as `key=value`
  arguments, not only with `-q`.
- Config from env alone: `GERRIT_URL` (or `GERRIT_SERVER`) plus
  `GERRIT_USER`. `GERRY_CONFIG` picks another config file.

### Fixed

- `comments reply` and `comments resolve` on a thread whose file
  is no longer in the current patch set. gerry now tries the
  newest patch set that still has the file, then a published
  draft on the thread's own patch set, then explains how to post
  a message instead.
- Logs go to stderr, so stdout stays parseable.
- An env password is never written back to the config file.
- `fetch`, `cherry` and `tree` fetch from the change's own project
  and build the ref from its number, so they work for changes in
  other projects, changes named by Change-Id, and changes below 10.
- Thread indexes now mean the same thread everywhere. Before,
  `comments --all` numbered all threads while `reply` and
  `resolve` numbered only the ones they could act on, so `-t`
  could pick a different thread than the one shown.
- `api --decode` asks Gerrit for base64, so file content and
  patches decode instead of failing.

### Changed (deliberate breaks)

- **SSH fallbacks removed.** Reads and writes that used to fall
  back to `ssh gerrit query` or `ssh gerrit review` now use REST
  only. `fetch`, `cherry-pick` and `tree` still run git over SSH.
- **`init` no longer tests the SSH connection.** It checks the
  HTTP credential with `GET /accounts/self`.
- **Exit codes are specific** instead of always 1. See the table
  in [docs/json.md](docs/json.md). Scripts that only test for
  non-zero keep working.
- **Error text changed.** Messages now include the HTTP status,
  method, path and Gerrit's own text.
- **Thread numbers can change.** `gerry comments` now numbers
  threads over all of them, resolved included, so an open thread
  may show as `[2]` where it used to be `[1]`.
- `update` pulls with `--ff-only` and stops on a dirty checkout.
- Queries are passed to Gerrit as typed. Callers that escaped
  queries themselves no longer need to.
