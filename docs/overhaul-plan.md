# gerry overhaul plan

Branch: `gerry-overhaul`. Owner: Drake Harper. Status of each phase lives in
[overhaul-progress.md](overhaul-progress.md).

## Goals

1. Reach every Gerrit REST endpoint from gerry, in pure Go.
2. Make every read command scriptable: `--json` with stable field names and
   exit codes that say what went wrong.
3. Keep today's commands and flags working. Deliberate breaks are listed below
   and in `CHANGELOG.md`.
4. Ship agent support: a Claude Code skill, plugin metadata, and a stdio MCP
   server (`gerry mcp`).
5. Stop requiring a plaintext password on disk.

## What exists today (v0.20.0)

- 22 commands built on cobra. They call 12 of the 335 documented endpoints
  (see the matrix). Request building, URL escaping and error handling live in
  each command.
- `internal/gerrit/rest.go` has no context, no retries, no pagination helper,
  and maps 401/403/404 to fixed strings that drop what Gerrit said.
- `list`, `team`, `details`, `comments` and `fetch` fall back to the Gerrit SSH
  API by running `ssh`. `init` tests SSH. Everything that writes already uses
  REST.
- `--config` is parsed but ignored: `config.Load` always reads
  `~/.gerry/config.json`. Viper is loaded only to read the same file.
- Interactive pickers (survey) run even when stdin is not a terminal, which
  hangs agents.
- Test coverage: `internal/cmd` 13.9%, `internal/gerrit` 11.1%,
  `internal/utils` 46.5%, `internal/config` 0%.

Live server (read-only probe with GET): Instructure runs Gerrit **3.6.8**,
attention set enabled, query limit 500, `GET /plugins/` returns 403 for a
normal account. The UI loads the `codemirror-editor` and `delete-project`
plugins. 74 endpoints in the latest docs do not exist on 3.6.8; the matrix
marks them.

## Reference: aaronshaf/ger

ger (MIT) is a Go Gerrit CLI of about 27k lines of code and 27k lines of tests.
What we take from it:

- One API client package with a hardened transport: dial and header timeouts,
  retries with jittered backoff only for idempotent requests, `Retry-After`
  support, redirect guard that drops `Authorization` across hosts, and XSSI
  stripping that also eats the trailing newline.
- Typed error kinds mapped to exit codes, and a rule that only `main` calls
  `os.Exit`.
- A fake Gerrit server package for tests, and a coverage gate in CI.
- Skill layout: `skills/<name>/SKILL.md` plus `reference.md` and
  `examples.md`; `.claude-plugin/plugin.json` that registers the MCP server.
- CI: `go mod tidy -diff`, `go vet`, gofmt check, golangci-lint (errcheck,
  govet, ineffassign, staticcheck, unused, gosec, misspell, unconvert), tests
  with `-race`, cross-compile; release through goreleaser on tag push.

What we do differently:

- ger hand-writes a wrapper per endpoint. gerry uses a single endpoint
  registry (one table row per documented endpoint) plus a generic caller, and
  hand-writes typed wrappers only for the workflows people use every day. That
  keeps full coverage cheap to test (one table-driven test walks every row)
  and cheap to keep current when Gerrit adds endpoints.
- ger's MCP server is 1.6k lines with resources, prompts and events. gerry's
  will expose tools only: a small set of typed review tools plus the generic
  registry caller, read-only unless started with `--allow-writes`.
- No code is copied. If that changes, the commit will say so and keep ger's
  MIT notice.

## Reference: troy-mitchell/gerrit-cli fork

A fork of gerry from an earlier upstream (about 30 commits ahead, last commit
March 2026). It adds:

- `gerry tui`, a bubbletea terminal UI (about 4.8k lines) with a list view,
  change detail, reviewer search, voting, abandon, and a relation chain popup,
  plus vim scripts for viewing diffs and writing comments.
- Client calls for unified diff rendering from `DiffInfo`, base64 decoding of
  file content, related changes, abandon, vote deletion, and account suggest.
- Thread replies through the drafts API: create a draft with `in_reply_to`,
  then publish it with Set Review.

What we take: the diff rendering idea for `gerry diff` (written fresh, with
correct hunk headers), base64 decoding for `gerry cat`, and the draft route as
a last fallback for the deleted-line bug (see phase 3). The "file not found
in revision" check belongs to Set Review's comment input; drafts are created
through a different endpoint, which the fork relies on. That cannot be
confirmed against the live server without a write, so the fallback only runs
after the read-only options fail, and it is listed as a decision for Drake.

What we skip: the TUI. It roughly doubles the dependency list
(charmbracelet, lipgloss, termenv and friends) and is a product of its own.
If Drake wants it, it can come back later on top of the new client.

The fork has no LICENSE file, and neither does upstream gerry (the README
says MIT). See the decisions list in the progress doc.

## Architecture

```
cmd/gerry/main.go          exit code mapping, nothing else
internal/gerrit/
  client.go                transport, auth, retries, XSSI, errors, dry-run
  endpoints.go             Endpoint type, lookup, path expansion
  endpoints_table.go       one row per documented endpoint (335 rows)
  changes.go ...           typed wrappers for daily workflows
  types.go                 Gerrit JSON entities used by typed wrappers
internal/config/
  config.go                file, env, --config, url override
  credentials.go           env, keychain, netrc, file; never logged
internal/output/           JSON and human printers, golden test helpers
internal/cmd/              cobra commands
internal/mcp/              stdio JSON-RPC server
```

### Client

- `Do(ctx, Request) (*Response, error)` where `Request` holds method, path,
  query, JSON or raw body, and headers. Every other call goes through it,
  including the raw escape hatch.
- Base URL from `url` in config or `GERRIT_URL`; otherwise derived from
  `server`/`http_port` the way it is today. Auth by HTTP Basic against `/a/`.
- Timeouts: 10s dial, 30s response headers, overall `--timeout` (default 60s).
- Retries: up to 3 attempts with jittered exponential backoff on network
  errors and 429/502/503/504, honoring `Retry-After`. Only GET and HEAD are
  retried. (Decided during phase 1: a retried PUT or DELETE that reached
  Gerrit before the connection dropped can still surprise a reviewer, and
  writes are rare enough that one try is fine.)
- Errors carry the HTTP status, method, path and Gerrit's response text, for
  example `gerrit: 409 Conflict on POST /changes/123/submit: change is new but
  not mergeable`.
- Pagination: `Pages(ctx, req, pageSize, fn)` advances `S=` until Gerrit stops
  setting `_more_changes` / `_more_accounts` / `_more_groups`, or for list
  endpoints that return maps, until a short page.
- `--dry-run` is enforced in the client: any non-GET request is printed to
  stderr (method, URL, body) and not sent. Every write command gets dry-run
  for free, and so does `gerry api` and `gerry call`.
- Verbose logging prints method, URL and status. It never prints headers.

### Endpoint registry and generic commands

- `gerry endpoints [--group G] [--json]` lists the registry: ID, method, path
  template, documented query params, whether it needs admin or owner rights,
  whether it is missing on Gerrit 3.6, and the doc link.
- `gerry call <id> [name=value ...] [-q key=value] [--body file|-]` fills path
  params (URL-escaped), sends the request, and prints the JSON. `change-id`,
  `revision-id` and `project-name` fall back to sensible defaults where that
  is safe (`revision-id` defaults to `current`).
- `gerry api <METHOD> <path> [-q key=value] [--body file|-] [--raw]` is the
  escape hatch for anything, including plugin endpoints the registry does not
  know.
- Endpoints marked sensitive (generate HTTP password, create token, OAuth
  token) have their response redacted unless `--show-secret` is passed.

### Output and exit codes

- Global `--json` flag. Commands that read data print a documented JSON shape:
  either Gerrit's own entity (for `call`, `api`, `show`), or a gerry view with
  snake_case fields (for `list`, `team`, `comments`) that is listed in
  `docs/json.md`. Field names are a public contract; changes go in the
  changelog.
- Human output stays as it is today. Progress and warnings go to stderr.
- Exit codes:

| Code | Meaning |
|---|---|
| 0 | success |
| 1 | other error |
| 2 | usage or validation error (bad flags, bad change ID) |
| 3 | configuration or credentials missing |
| 4 | authentication failed (401) |
| 5 | permission denied (403) |
| 6 | not found (404) |
| 7 | conflict or precondition failed (409, 412) |
| 8 | Gerrit rejected the input (400, 422) |
| 9 | network error, timeout, or server error (5xx) after retries |

- Prompts only run when stdin and stdout are terminals. Otherwise a command
  that would prompt fails with exit 2 and names the missing flag.

### Config and credentials

Password lookup order (first hit wins), so the current file keeps working:

1. `GERRIT_HTTP_PASSWORD` (existing) or `GERRIT_TOKEN` environment variable.
2. `http_password` in the config file (legacy, still read; `gerry auth status`
   suggests moving it).
3. macOS keychain item, service `gerry`, account `<user>@<server>`.
4. `~/.netrc` (`machine <server> login <user> password ...`).

- `gerry auth status [--json]` reports which source supplied the credential,
  never the value.
- `gerry auth login [--store keychain|netrc|file]` prompts without echo and
  stores the secret. `gerry auth migrate` moves a plaintext file password into
  the keychain and removes it from the file.
- Keychain access runs `/usr/bin/security`. That is the only route on macOS
  without cgo. It is not curl, python or node, and it is skipped on other
  platforms. Reads use `find-generic-password -w`. Storing uses
  `add-generic-password -w <secret>`, which puts the secret in argv for the
  life of that short local process, where `ps` can see it. The docs say so;
  `auth login --store netrc` avoids it. Unit tests use a fake runner, so no
  test touches the real keychain.
- `--config` and `GERRY_CONFIG` are honored. Viper is removed.
- Upstream Gerrit now deprecates HTTP passwords in favor of authentication
  tokens. Tokens use the same Basic auth header, so nothing changes in the
  client; `auth login` accepts either.

### SSH

- REST replaces the SSH fallbacks in `list`, `team`, `details`, `comments` and
  `fetch`. All of those data paths exist in REST, and REST is already required
  for every write.
- `init` stops testing Gerrit SSH; it tests REST only.
- SSH remains in one place: `fetch`, `cherry` and `tree` run `git fetch` over
  the remote URL. That is git transport, not the Gerrit SSH API, and it stays.
- Gerrit SSH is the only route for `stream-events` and a few admin commands
  (`gerrit gc` aside, which REST also has). gerry does not cover those;
  `watch` polls REST instead.

## Command tree

Existing commands keep their names and flags. New commands follow
noun-first grouping, with top-level shortcuts for the daily actions.

```
gerry
  init, auth (status|login|migrate|logout), version, update
  list, team, search [--all] [--saved NAME], saved (add|list|rm)
  details <change> (alias show)
  files, diff, cat, patch, blame, related, messages
  comments (reply|add|resolve|unresolve|mine), comment, drafts (add|edit|delete|publish)
  vote, review, votes (delete), reviewers (suggest), share, unshare
  attention (add|remove)
  submit, abandon, restore, revert, rebase, wip, ready, topic, hashtags
  change (create|move|delete|private|message|description|included-in|
          submitted-together|mergeable|actions|check|commit|cherry-pick|pure-revert)
  edit (show|cat|put|rm|mv|restore|message|publish|rebase|discard)
  fetch, cherry, tree, trees, retrigger, failures, analyze
  watch <change>
  project (list|show|config|access|check-access|children|labels|dashboards|commit|cat)
  branch (list|show|create|delete), tag (list|show|create|delete)
  account (show|query|groups|capabilities|prefs|watched|emails|ssh-keys), star
  group (list|show|members|subgroups)
  server (version|info|capabilities), plugin list, docs search
  endpoints, call, api
  mcp, completion, man
```

## Phased order

Each phase ends with a pushed commit that builds and passes tests.

1. **Client core and escape hatch.** New client, error type with exit codes,
   dry-run, retries, pagination, registry table, `endpoints`, `call`, `api`,
   global `--json`/`--dry-run`/`--timeout`, test harness (httptest fake
   server, golden files). Registry test walks all 335 rows.
2. **Credentials and config.** `url`, `--config`, env/keychain/netrc,
   `auth` commands, viper removal, non-TTY prompt guard.
3. **Daily review workflows.** Port existing commands to the new client with
   `--json`; drop SSH fallbacks; fix the deleted-line reply bug (current
   revision, then the newest patch set whose diff has the file, then a
   draft-and-publish on the thread's patch set when the user has no other
   drafts there, and only then a clear error); add `show`,
   `files`, `diff`, `cat`, `patch`, `related`, `messages`, `drafts`,
   `attention`, `reviewers`, `votes`, `review`, `submit`, `abandon`,
   `restore`, `revert`, `wip`, `ready`, `topic`, `hashtags`.
4. **Change edit and the rest of the change family.** `edit ...`, `change ...`,
   `blame`, `star`.
5. **Projects, accounts, groups, server, plugins.** Read commands plus
   branch/tag create and delete.
6. **Agents.** `gerry mcp`, `skills/gerry/SKILL.md`, `.claude-plugin/`.
7. **Docs and tooling.** `completion`, generated man page and
   `docs/commands/*.md` with a CI check that they match the binary,
   GitHub Actions (build, vet, golangci-lint, tests), goreleaser config and a
   release workflow that runs only on tags (no tag is created).
8. **Extras.** `watch`, saved searches, `update` sanity checks.

## Extras considered

| Idea | Verdict | Why |
|---|---|---|
| `--dry-run` for every write | do | Implemented once in the client; agents can preview any write. |
| Non-TTY prompt guard | do | Prompts hang agents and CI today. |
| Interactive picker | keep where it exists | Thread pickers in `comments reply/resolve` help humans; no new pickers. |
| Saved searches | do | `team -f` filters get retyped daily; a name in config is cheap. |
| `watch <change>` | do | Polls labels, submit requirements and CI messages until a condition (Verified set, merged, timeout). Replaces a hand loop. |
| `update` sanity | do, small | Refuse to run outside a gerry checkout, show the version it would build, never overwrite a binary it did not install. |
| Stream events over SSH | skip | Needs SSH and a long-lived session; polling covers the use. |
| Shell completion of change numbers | skip | Needs a network call per tab press. |

## Deliberate breaks

- SSH data fallbacks are removed. A config without an HTTP credential now
  fails with exit 3 and a pointer to `gerry auth login`, instead of using SSH
  for `list`/`team`/`details`/`comments`.
- `init` no longer tests SSH.
- Error text changes: Gerrit's own message is now part of every error.
- Exit codes are now specific (see the table); before, every failure was 1.

## Risks

- **Write paths cannot be tested live.** All writes are tested against
  httptest only. Shape mismatches with a real 3.6.8 server could slip
  through. Mitigation: fixtures copy the request and response shapes from
  the 3.6 docs, and `--dry-run` lets Drake inspect a request before sending.
- **Registry drift.** The table is bootstrapped from the docs and edited by
  hand. Path typos would only show against a server. Mitigation: the registry
  test checks every path template parses, every param is filled and escaped,
  and IDs are unique; read endpoints get a live GET smoke check against
  Instructure for the ones that need no admin rights.
- **3.6.8 gaps.** Curated commands that use 3.7+ endpoints (for example
  `change message` read) need a fallback or a clear error.
- **Scope.** 335 endpoints with curated human output for each is not worth
  it. Curated commands cover the daily paths (about 120 endpoints); the rest
  is reachable through `call` with JSON output, which is what an agent wants
  anyway.
- **Keychain via `security`.** Behavior differs across macOS versions and the
  item ACL can prompt. Mitigation: keychain is opt-in through `auth login`;
  failures fall through to the next source with a debug log line.
- **Old tests anchored on package-level flag vars.** Commands keep package
  flags (cobra style); the harness resets them between runs.

## Coverage matrix

Columns: registry ID (use with `gerry call`), request, whether Gerrit 3.6.8
has it, what gerry does today, and the planned command (`call` means reachable
through `gerry call` and `gerry api` with JSON output, no curated human view).

Totals: 335 endpoints, 12 used today, 121 planned for curated commands,
62 need an admin capability, 50 need owner or ref permissions, 74 are newer
than 3.6.8, 5 are deprecated upstream.

Admin endpoints are in scope through `call` so admins can use them, but they
get no curated commands because a normal account cannot run them and they
cannot be exercised against the live server.

### Changes (121 endpoints)

| ID | Request | 3.6.8 | gerry today | Planned | Notes |
|---|---|---|---|---|---|
| `change.create` | `POST /changes/` | yes |  | `change create` |  |
| `change.query` | `GET /changes/` | yes | list, team, search, analyze, comments mine | `list, team, search (+ --all paging)` |  |
| `change.get` | `GET /changes/{change-id}` | yes | details, fetch, cherry, comments reply/add | `show / details` |  |
| `change.get-meta-diff` | `GET /changes/{change-id}/meta_diff` | yes |  | `call` |  |
| `change.get-detail` | `GET /changes/{change-id}/detail` | yes |  | `show / details` |  |
| `change.create-merge-patch-set` | `POST /changes/{change-id}/merge` | yes |  | `call` |  |
| `change.get-commit-message` | `GET /changes/{change-id}/message` | no (3.7+) |  | `change message` |  |
| `change.set-commit-message` | `PUT /changes/{change-id}/message` | yes |  | `change message --set` |  |
| `change.get-topic` | `GET /changes/{change-id}/topic` | yes |  | `topic` |  |
| `change.set-topic` | `PUT /changes/{change-id}/topic` | yes |  | `topic <name>` |  |
| `change.delete-topic` | `DELETE /changes/{change-id}/topic` | yes |  | `topic --clear` |  |
| `change.get-pure-revert` | `GET /changes/{change-id}/pure_revert` | yes |  | `change pure-revert` |  |
| `change.abandon` | `POST /changes/{change-id}/abandon` | yes |  | `abandon` |  |
| `change.restore` | `POST /changes/{change-id}/restore` | yes |  | `restore` |  |
| `change.rebase` | `POST /changes/{change-id}/rebase` | yes | rebase | `rebase` |  |
| `change.rebase-chain` | `POST /changes/{change-id}/rebase:chain` | no (3.7+) |  | `rebase --chain` |  |
| `change.move` | `POST /changes/{change-id}/move` | yes |  | `change move` | needs owner/ref permission |
| `change.revert` | `POST /changes/{change-id}/revert` | yes |  | `revert` |  |
| `change.revert-submission` | `POST /changes/{change-id}/revert_submission` | yes |  | `revert --submission` |  |
| `change.submit` | `POST /changes/{change-id}/submit` | yes |  | `submit` | needs owner/ref permission |
| `change.submitted-together` | `GET /changes/{change-id}/submitted_together` | yes |  | `change submitted-together` |  |
| `change.delete` | `DELETE /changes/{change-id}` | yes |  | `change delete` | needs owner/ref permission |
| `change.apply-patch` | `POST /changes/{change-id}/patch:apply` | no (3.7+) |  | `call` |  |
| `change.get-included-in` | `GET /changes/{change-id}/in` | yes |  | `change included-in` |  |
| `change.index` | `POST /changes/{change-id}/index` | yes |  | `call` | admin capability |
| `change.list-comments` | `GET /changes/{change-id}/comments` | yes | comments, comments mine | `comments` |  |
| `change.list-robot-comments` | `GET /changes/{change-id}/robotcomments` | yes |  | `call` | deprecated: robot comments are deprecated; use the Checks API |
| `change.list-drafts` | `GET /changes/{change-id}/drafts` | yes |  | `drafts` |  |
| `change.check` | `GET /changes/{change-id}/check` | yes |  | `change check` |  |
| `change.fix` | `POST /changes/{change-id}/check` | yes |  | `call` | admin capability |
| `change.set-work-in-progress` | `POST /changes/{change-id}/wip` | yes |  | `wip` |  |
| `change.set-ready-for-review` | `POST /changes/{change-id}/ready` | yes |  | `ready` |  |
| `change.mark-private` | `POST /changes/{change-id}/private` | yes |  | `change private` |  |
| `change.unmark-private` | `DELETE /changes/{change-id}/private` | yes |  | `change private --off` |  |
| `change.get-hashtags` | `GET /changes/{change-id}/hashtags` | yes |  | `hashtags` |  |
| `change.set-hashtags` | `POST /changes/{change-id}/hashtags` | yes |  | `hashtags --add/--remove` |  |
| `change.get-custom-keyed-values` | `GET /changes/{change-id}/custom_keyed_values` | no (3.7+) |  | `call` |  |
| `change.set-custom-keyed-values` | `POST /changes/{change-id}/custom_keyed_values` | no (3.7+) |  | `call` |  |
| `change.get-validation-options` | `GET /changes/{change-id}/validation-options` | no (3.7+) |  | `call` |  |
| `change.list-messages` | `GET /changes/{change-id}/messages` | yes | comments, failures, comments mine | `messages` |  |
| `change.get-message` | `GET /changes/{change-id}/messages/{change-message-id}` | yes |  | `messages --id` |  |
| `change.delete-message` | `DELETE /changes/{change-id}/messages/{change-message-id}` | yes |  | `call` | admin capability |
| `change.delete-message-post` | `POST /changes/{change-id}/messages/{change-message-id}/delete` | yes |  | `call` | admin capability |
| `change.check-submit-requirement` | `POST /changes/{change-id}/check.submit_requirement` | yes |  | `call` |  |
| `change.evaluate-query-expression` | `GET /changes/{change-id}/query` | no (3.7+) |  | `call` |  |
| `edit.get` | `GET /changes/{change-id}/edit` | yes |  | `edit show` | non-JSON body |
| `edit.put-file` | `PUT /changes/{change-id}/edit/{file-id}` | yes |  | `edit put` |  |
| `edit.restore-or-rename` | `POST /changes/{change-id}/edit` | yes |  | `edit mv / edit restore` |  |
| `edit.set-message` | `PUT /changes/{change-id}/edit:message` | no (3.7+) |  | `edit message` |  |
| `edit.delete-file` | `DELETE /changes/{change-id}/edit/{file-id}` | yes |  | `edit rm` |  |
| `edit.set-identity` | `PUT /changes/{change-id}/edit:identity` | no (3.7+) |  | `call` |  |
| `edit.get-file` | `GET /changes/{change-id}/edit/{file-id}` | yes |  | `edit cat` | non-JSON body |
| `edit.get-file-meta` | `GET /changes/{change-id}/edit/{file-id}/meta` | no (3.7+) |  | `call` |  |
| `edit.get-message` | `GET /changes/{change-id}/edit:message` | yes |  | `edit message (read)` |  |
| `edit.publish` | `POST /changes/{change-id}/edit:publish` | yes |  | `edit publish` |  |
| `edit.rebase` | `POST /changes/{change-id}/edit:rebase` | no (3.7+) |  | `edit rebase` |  |
| `edit.delete` | `DELETE /changes/{change-id}/edit` | yes |  | `edit discard` |  |
| `flow.is-enabled` | `GET /changes/{change-id}/is-flows-enabled` | no (3.7+) |  | `call` |  |
| `flow.list` | `GET /changes/{change-id}/flows/` | no (3.7+) |  | `call` |  |
| `flow.list-actions` | `GET /changes/{change-id}/flows-actions/` | no (3.7+) |  | `call` |  |
| `flow.create` | `POST /changes/{change-id}/flows/` | no (3.7+) |  | `call` |  |
| `flow.get` | `GET /changes/{change-id}/flows/{flow-id}` | no (3.7+) |  | `call` |  |
| `flow.delete` | `DELETE /changes/{change-id}/flows/{flow-id}` | no (3.7+) |  | `call` |  |
| `reviewer.list` | `GET /changes/{change-id}/reviewers/` | yes |  | `reviewers` |  |
| `reviewer.suggest` | `GET /changes/{change-id}/suggest_reviewers` | yes |  | `reviewers suggest` |  |
| `reviewer.get` | `GET /changes/{change-id}/reviewers/{account-id}` | yes |  | `call` |  |
| `reviewer.add` | `POST /changes/{change-id}/reviewers` | yes | share | `share` |  |
| `reviewer.delete` | `DELETE /changes/{change-id}/reviewers/{account-id}` | yes |  | `call` |  |
| `reviewer.delete-post` | `POST /changes/{change-id}/reviewers/{account-id}/delete` | yes | unshare | `unshare` |  |
| `reviewer.list-votes` | `GET /changes/{change-id}/reviewers/{account-id}/votes/` | yes |  | `votes` |  |
| `reviewer.delete-vote` | `DELETE /changes/{change-id}/reviewers/{account-id}/votes/{label-id}` | yes |  | `call` |  |
| `reviewer.delete-vote-post` | `POST /changes/{change-id}/reviewers/{account-id}/votes/{label-id}/delete` | yes |  | `votes delete` |  |
| `revision.get` | `GET /changes/{change-id}/revisions/{revision-id}` | no (3.7+) |  | `call` |  |
| `revision.get-commit` | `GET /changes/{change-id}/revisions/{revision-id}/commit` | yes |  | `change commit` |  |
| `revision.get-description` | `GET /changes/{change-id}/revisions/{revision-id}/description` | yes |  | `change description` |  |
| `revision.set-description` | `PUT /changes/{change-id}/revisions/{revision-id}/description` | yes |  | `change description --set` |  |
| `revision.get-merge-list` | `GET /changes/{change-id}/revisions/{revision-id}/mergelist` | yes |  | `call` |  |
| `revision.get-actions` | `GET /changes/{change-id}/revisions/{revision-id}/actions` | yes |  | `change actions` |  |
| `revision.get-review` | `GET /changes/{change-id}/revisions/{revision-id}/review` | yes |  | `call` |  |
| `revision.get-related-changes` | `GET /changes/{change-id}/revisions/{revision-id}/related` | yes |  | `related` |  |
| `revision.set-review` | `POST /changes/{change-id}/revisions/{revision-id}/review` | yes | vote, comment, comments add/reply/resolve, retrigger | `vote, comment, comments add/reply/resolve, review` |  |
| `revision.rebase` | `POST /changes/{change-id}/revisions/{revision-id}/rebase` | yes |  | `call` |  |
| `revision.submit` | `POST /changes/{change-id}/revisions/{revision-id}/submit` | yes |  | `call` | needs owner/ref permission |
| `revision.get-patch` | `GET /changes/{change-id}/revisions/{revision-id}/patch` | yes |  | `patch` | non-JSON body |
| `revision.get-mergeable` | `GET /changes/{change-id}/revisions/{revision-id}/mergeable` | yes |  | `change mergeable` |  |
| `revision.get-submit-type` | `GET /changes/{change-id}/revisions/{revision-id}/submit_type` | yes |  | `call` |  |
| `revision.test-submit-type` | `POST /changes/{change-id}/revisions/{revision-id}/test.submit_type` | yes |  | `call` |  |
| `revision.test-submit-rule` | `POST /changes/{change-id}/revisions/{revision-id}/test.submit_rule` | yes |  | `call` |  |
| `revision.list-drafts` | `GET /changes/{change-id}/revisions/{revision-id}/drafts/` | yes |  | `drafts` |  |
| `revision.create-draft` | `PUT /changes/{change-id}/revisions/{revision-id}/drafts` | yes |  | `drafts add` |  |
| `revision.get-draft` | `GET /changes/{change-id}/revisions/{revision-id}/drafts/{draft-id}` | yes |  | `drafts --id` |  |
| `revision.update-draft` | `PUT /changes/{change-id}/revisions/{revision-id}/drafts/{draft-id}` | yes |  | `drafts edit` |  |
| `revision.delete-draft` | `DELETE /changes/{change-id}/revisions/{revision-id}/drafts/{draft-id}` | yes |  | `drafts delete` |  |
| `revision.list-comments` | `GET /changes/{change-id}/revisions/{revision-id}/comments/` | yes |  | `comments --revision` |  |
| `revision.get-comment` | `GET /changes/{change-id}/revisions/{revision-id}/comments/{comment-id}` | yes |  | `call` |  |
| `revision.list-robot-comments` | `GET /changes/{change-id}/revisions/{revision-id}/robotcomments` | yes |  | `call` | deprecated: robot comments are deprecated; use the Checks API |
| `revision.get-robot-comment` | `GET /changes/{change-id}/revisions/{revision-id}/robotcomments/{robot-comment-id}` | yes |  | `call` | deprecated: robot comments are deprecated; use the Checks API |
| `revision.delete-comment` | `DELETE /changes/{change-id}/revisions/{revision-id}/comments/{comment-id}` | yes |  | `call` |  |
| `revision.delete-comment-post` | `POST /changes/{change-id}/revisions/{revision-id}/comments/{comment-id}/delete` | yes |  | `call` |  |
| `revision.list-ported-comments` | `GET /changes/{change-id}/revisions/{revision-id}/ported_comments` | yes |  | `comments --ported` |  |
| `revision.list-ported-drafts` | `GET /changes/{change-id}/revisions/{revision-id}/ported_drafts` | yes |  | `call` |  |
| `revision.apply-stored-fix` | `POST /changes/{change-id}/revisions/{revision-id}/fixes/{fix-id}/apply` | no (3.7+) |  | `call` |  |
| `revision.list-files` | `GET /changes/{change-id}/revisions/{revision-id}/files/` | yes | details --files, comments add | `files` |  |
| `revision.get-archive` | `GET /changes/{change-id}/revisions/{revision-id}/archive` | no (3.7+) |  | `call` | non-JSON body |
| `revision.get-content` | `GET /changes/{change-id}/revisions/{revision-id}/files/{file-id}/content` | yes |  | `cat` | non-JSON body |
| `revision.download-content` | `GET /changes/{change-id}/revisions/{revision-id}/files/{file-id}/download` | yes |  | `call` | non-JSON body |
| `revision.get-diff` | `GET /changes/{change-id}/revisions/{revision-id}/files/{file-id}/diff` | yes |  | `diff` |  |
| `revision.preview-stored-fix` | `GET /changes/{change-id}/revisions/{revision-id}/fixes/{fix-id}/preview` | no (3.7+) |  | `call` |  |
| `revision.preview-provided-fix` | `POST /changes/{change-id}/revisions/{revision-id}/fix:preview` | no (3.7+) |  | `call` |  |
| `revision.get-blame` | `GET /changes/{change-id}/revisions/{revision-id}/files/{file-id}/blame` | yes |  | `blame` |  |
| `revision.set-reviewed` | `PUT /changes/{change-id}/revisions/{revision-id}/files/{file-id}/reviewed` | yes |  | `files --mark-reviewed` |  |
| `revision.delete-reviewed` | `DELETE /changes/{change-id}/revisions/{revision-id}/files/{file-id}/reviewed` | yes |  | `files --unmark-reviewed` |  |
| `revision.cherry-pick` | `POST /changes/{change-id}/revisions/{revision-id}/cherrypick` | yes |  | `change cherry-pick` |  |
| `revision-reviewer.list` | `GET /changes/{change-id}/revisions/{revision-id}/reviewers/` | yes |  | `call` |  |
| `revision-reviewer.list-votes` | `GET /changes/{change-id}/revisions/{revision-id}/reviewers/{account-id}/votes/` | yes |  | `call` |  |
| `revision-reviewer.delete-vote` | `DELETE /changes/{change-id}/revisions/{revision-id}/reviewers/{account-id}/votes/{label-id}` | yes |  | `call` |  |
| `revision-reviewer.delete-vote-post` | `POST /changes/{change-id}/revisions/{revision-id}/reviewers/{account-id}/votes/{label-id}/delete` | yes |  | `call` |  |
| `attention.list` | `GET /changes/{change-id}/attention` | yes |  | `attention` |  |
| `attention.add` | `POST /changes/{change-id}/attention` | yes |  | `attention add` |  |
| `attention.remove` | `DELETE /changes/{change-id}/attention/{account-id}` | yes |  | `call` |  |
| `attention.remove-post` | `POST /changes/{change-id}/attention/{account-id}/delete` | yes |  | `attention remove` |  |

### Accounts (60 endpoints)

| ID | Request | 3.6.8 | gerry today | Planned | Notes |
|---|---|---|---|---|---|
| `account.query` | `GET /accounts/` | yes | comments mine | `account query` |  |
| `account.get` | `GET /accounts/{account-id}` | yes | comments mine, init | `account show` |  |
| `account.create` | `PUT /accounts/{username}` | yes |  | `call` | admin capability |
| `account.delete` | `DELETE /accounts/{account-id}` | no (3.7+) |  | `call` | admin capability |
| `account.get-details` | `GET /accounts/{account-id}/detail` | yes |  | `account show` |  |
| `account.get-name` | `GET /accounts/{account-id}/name` | yes |  | `call` |  |
| `account.set-name` | `PUT /accounts/{account-id}/name` | yes |  | `call` |  |
| `account.delete-name` | `DELETE /accounts/{account-id}/name` | yes |  | `call` |  |
| `account.get-status` | `GET /accounts/{account-id}/status` | yes |  | `call` |  |
| `account.set-status` | `PUT /accounts/{account-id}/status` | yes |  | `call` |  |
| `account.get-username` | `GET /accounts/{account-id}/username` | yes |  | `call` |  |
| `account.set-username` | `PUT /accounts/{account-id}/username` | yes |  | `call` |  |
| `account.set-display-name` | `PUT /accounts/{account-id}/displayname` | yes |  | `call` |  |
| `account.get-active` | `GET /accounts/{account-id}/active` | yes |  | `call` | admin capability |
| `account.set-active` | `PUT /accounts/{account-id}/active` | yes |  | `call` | admin capability |
| `account.delete-active` | `DELETE /accounts/{account-id}/active` | yes |  | `call` | admin capability |
| `account.set-generate-http-password` | `PUT /accounts/{account-id}/password.http` | yes |  | `call` | deprecated: HTTP passwords are deprecated upstream in favor of authentication tokens; returns a secret, redacted |
| `account.delete-http-password` | `DELETE /accounts/{account-id}/password.http` | yes |  | `call` | deprecated: HTTP passwords are deprecated upstream in favor of authentication tokens |
| `account.create-authentication-token` | `PUT /accounts/{account-id}/tokens/{token-id}` | no (3.7+) |  | `call` | returns a secret, redacted |
| `account.list-authentication-tokens` | `GET /accounts/{account-id}/tokens` | no (3.7+) |  | `call` | returns a secret, redacted |
| `account.delete-authentication-token` | `DELETE /accounts/{account-id}/tokens/{token-id}` | no (3.7+) |  | `call` |  |
| `account.get-oauth-access-token` | `GET /accounts/{account-id}/oauthtoken` | yes |  | `call` | admin capability; returns a secret, redacted |
| `account.get-state` | `GET /accounts/{account-id}/state` | no (3.7+) |  | `call` |  |
| `account.list-emails` | `GET /accounts/{account-id}/emails` | yes |  | `account emails` |  |
| `account.get-email` | `GET /accounts/{account-id}/emails/{email-id}` | yes |  | `call` |  |
| `account.create-email` | `PUT /accounts/{account-id}/emails/{email-id}` | yes |  | `call` |  |
| `account.delete-email` | `DELETE /accounts/{account-id}/emails/{email-id}` | yes |  | `call` |  |
| `account.set-preferred-email` | `PUT /accounts/{account-id}/emails/{email-id}/preferred` | yes |  | `call` |  |
| `account.set-avatar-email` | `PUT /accounts/{account-id}/emails/{email-id}/avatar` | no (3.7+) |  | `call` |  |
| `account.list-ssh-keys` | `GET /accounts/{account-id}/sshkeys` | yes |  | `account ssh-keys` |  |
| `account.get-ssh-key` | `GET /accounts/{account-id}/sshkeys/{ssh-key-id}` | yes |  | `call` |  |
| `account.add-ssh-key` | `POST /accounts/{account-id}/sshkeys` | yes |  | `call` |  |
| `account.delete-ssh-key` | `DELETE /accounts/{account-id}/sshkeys/{ssh-key-id}` | yes |  | `call` |  |
| `account.list-gpg-keys` | `GET /accounts/{account-id}/gpgkeys` | yes |  | `call` |  |
| `account.get-gpg-key` | `GET /accounts/{account-id}/gpgkeys/{gpg-key-id}` | yes |  | `call` |  |
| `account.modify-gpg-keys` | `POST /accounts/{account-id}/gpgkeys` | yes |  | `call` |  |
| `account.delete-gpg-key` | `DELETE /accounts/{account-id}/gpgkeys/{gpg-key-id}` | yes |  | `call` |  |
| `account.list-capabilities` | `GET /accounts/{account-id}/capabilities` | yes |  | `account capabilities` |  |
| `account.check-capability` | `GET /accounts/{account-id}/capabilities/{capability-id}` | yes |  | `call` |  |
| `account.list-groups` | `GET /accounts/{account-id}/groups/` | yes |  | `account groups` |  |
| `account.get-avatar` | `GET /accounts/{account-id}/avatar` | yes |  | `call` | non-JSON body |
| `account.get-avatar-change-url` | `GET /accounts/{account-id}/avatar.change.url` | yes |  | `call` |  |
| `account.get-user-preferences` | `GET /accounts/{account-id}/preferences` | yes |  | `account prefs` |  |
| `account.set-user-preferences` | `PUT /accounts/{account-id}/preferences` | yes |  | `call` |  |
| `account.get-diff-preferences` | `GET /accounts/{account-id}/preferences.diff` | yes |  | `call` |  |
| `account.set-diff-preferences` | `PUT /accounts/{account-id}/preferences.diff` | yes |  | `call` |  |
| `account.get-edit-preferences` | `GET /accounts/{account-id}/preferences.edit` | yes |  | `call` |  |
| `account.set-edit-preferences` | `PUT /accounts/{account-id}/preferences.edit` | yes |  | `call` |  |
| `account.get-watched-projects` | `GET /accounts/{account-id}/watched.projects` | yes |  | `account watched` |  |
| `account.set-watched-projects` | `POST /accounts/{account-id}/watched.projects` | yes |  | `call` |  |
| `account.delete-watched-projects` | `POST /accounts/{account-id}/watched.projects:delete` | yes |  | `call` |  |
| `account.get-external-ids` | `GET /accounts/{account-id}/external.ids` | yes |  | `call` | admin capability |
| `account.delete-external-ids` | `POST /accounts/{account-id}/external.ids:delete` | yes |  | `call` | admin capability |
| `account.list-contributor-agreements` | `GET /accounts/{account-id}/agreements` | yes |  | `call` |  |
| `account.delete-draft-comments` | `POST /accounts/{account-id}/drafts:delete` | yes |  | `call` |  |
| `account.sign-contributor-agreement` | `PUT /accounts/{account-id}/agreements` | yes |  | `call` |  |
| `account.index` | `POST /accounts/{account-id}/index` | yes |  | `call` | admin capability |
| `star.list` | `GET /accounts/{account-id}/starred.changes` | yes |  | `star list` |  |
| `star.add` | `PUT /accounts/{account-id}/starred.changes/{change-id}` | yes |  | `star add` |  |
| `star.remove` | `DELETE /accounts/{account-id}/starred.changes/{change-id}` | yes |  | `star remove` |  |

### Groups (30 endpoints)

| ID | Request | 3.6.8 | gerry today | Planned | Notes |
|---|---|---|---|---|---|
| `group.list` | `GET /groups/` | yes |  | `group list` |  |
| `group.query` | `GET /groups/` | yes |  | `group list --query` |  |
| `group.get` | `GET /groups/{group-id}` | yes |  | `group show` |  |
| `group.create` | `PUT /groups/{group-name}` | yes |  | `call` | admin capability |
| `group.delete` | `DELETE /groups/{group-id}` | no (3.7+) |  | `call` | admin capability |
| `group.delete-internal` | `POST /groups/{group-id}.delete` | no (3.7+) |  | `call` | admin capability |
| `group.get-detail` | `GET /groups/{group-id}/detail` | yes |  | `group show` |  |
| `group.get-name` | `GET /groups/{group-id}/name` | yes |  | `call` |  |
| `group.rename` | `PUT /groups/{group-id}/name` | yes |  | `call` | needs owner/ref permission |
| `group.get-description` | `GET /groups/{group-id}/description` | yes |  | `call` |  |
| `group.set-description` | `PUT /groups/{group-id}/description` | yes |  | `call` | needs owner/ref permission |
| `group.delete-description` | `DELETE /groups/{group-id}/description` | yes |  | `call` | needs owner/ref permission |
| `group.get-options` | `GET /groups/{group-id}/options` | yes |  | `call` |  |
| `group.set-options` | `PUT /groups/{group-id}/options` | yes |  | `call` | needs owner/ref permission |
| `group.get-owner` | `GET /groups/{group-id}/owner` | yes |  | `call` |  |
| `group.set-owner` | `PUT /groups/{group-id}/owner` | yes |  | `call` | needs owner/ref permission |
| `group.get-audit-log` | `GET /groups/{group-id}/log.audit` | yes |  | `call` | needs owner/ref permission |
| `group.index` | `POST /groups/{group-id}/index` | yes |  | `call` | admin capability |
| `group-member.list` | `GET /groups/{group-id}/members/` | yes |  | `group members` |  |
| `group-member.get` | `GET /groups/{group-id}/members/{account-id}` | yes |  | `call` |  |
| `group-member.add` | `PUT /groups/{group-id}/members/{account-id}` | yes |  | `call` | needs owner/ref permission |
| `group-member.add-many` | `POST /groups/{group-id}/members` | yes |  | `call` | needs owner/ref permission |
| `group-member.remove` | `DELETE /groups/{group-id}/members/{account-id}` | yes |  | `call` | needs owner/ref permission |
| `group-member.remove-many` | `POST /groups/{group-id}/members.delete` | yes |  | `call` | needs owner/ref permission |
| `subgroup.list` | `GET /groups/{group-id}/groups/` | yes |  | `group subgroups` |  |
| `subgroup.get` | `GET /groups/{group-id}/groups/{subgroup-id}` | yes |  | `call` |  |
| `subgroup.add` | `PUT /groups/{group-id}/groups/{subgroup-id}` | yes |  | `call` | needs owner/ref permission |
| `subgroup.add-many` | `POST /groups/{group-id}/groups` | yes |  | `call` | needs owner/ref permission |
| `subgroup.remove` | `DELETE /groups/{group-id}/groups/{subgroup-id}` | yes |  | `call` | needs owner/ref permission |
| `subgroup.remove-many` | `POST /groups/{group-id}/groups.delete` | yes |  | `call` | needs owner/ref permission |

### Projects (75 endpoints)

| ID | Request | 3.6.8 | gerry today | Planned | Notes |
|---|---|---|---|---|---|
| `project.list` | `GET /projects/` | yes |  | `project list` |  |
| `project.query` | `GET /projects/` | yes |  | `project list --query` |  |
| `project.get` | `GET /projects/{project-name}` | yes |  | `project show` |  |
| `project.create` | `PUT /projects/{project-name}` | yes |  | `call` | admin capability |
| `project.get-description` | `GET /projects/{project-name}/description` | yes |  | `project show` |  |
| `project.set-description` | `PUT /projects/{project-name}/description` | yes |  | `call` | needs owner/ref permission |
| `project.delete-description` | `DELETE /projects/{project-name}/description` | yes |  | `call` | needs owner/ref permission |
| `project.get-parent` | `GET /projects/{project-name}/parent` | yes |  | `project show` |  |
| `project.set-parent` | `PUT /projects/{project-name}/parent` | yes |  | `call` | admin capability |
| `project.get-head` | `GET /projects/{project-name}/HEAD` | yes |  | `project show` |  |
| `project.set-head` | `PUT /projects/{project-name}/HEAD` | yes |  | `call` | needs owner/ref permission |
| `project.get-repository-statistics` | `GET /projects/{project-name}/statistics.git` | yes |  | `call` | needs owner/ref permission |
| `project.get-config` | `GET /projects/{project-name}/config` | yes |  | `project config` |  |
| `project.set-config` | `PUT /projects/{project-name}/config` | yes |  | `call` | needs owner/ref permission |
| `project.set-config-for-review` | `PUT /projects/{project-name}/config:review` | no (3.7+) |  | `call` | needs owner/ref permission |
| `project.convert-ref-storage` | `POST /projects/{project-name}/convert-ref-storage` | no (3.7+) |  | `call` | admin capability |
| `project.run-gc` | `POST /projects/{project-name}/gc` | yes |  | `call` | admin capability |
| `project.ban-commit` | `PUT /projects/{project-name}/ban` | yes |  | `call` | needs owner/ref permission |
| `project.get-access` | `GET /projects/{project-name}/access` | yes |  | `project access` |  |
| `project.set-access` | `POST /projects/{project-name}/access` | yes |  | `call` | needs owner/ref permission |
| `project.create-change-for-review` | `POST /projects/{project-name}/create.change` | no (3.7+) |  | `call` |  |
| `project.set-access-for-review` | `PUT /projects/{project-name}/access:review` | no (3.7+) |  | `call` | needs owner/ref permission |
| `project.check-access` | `GET /projects/{project-name}/check.access` | yes |  | `project check-access` | admin capability |
| `project.index` | `POST /projects/{project-name}/index` | no (3.7+) |  | `call` | admin capability |
| `project.index-changes` | `POST /projects/{project-name}/index.changes` | no (3.7+) |  | `call` | admin capability |
| `project.check-consistency` | `POST /projects/{project-name}/check` | no (3.7+) |  | `call` | admin capability |
| `project.get-commits-included-in-refs` | `GET /projects/{project-name}/commits:in` | yes |  | `call` |  |
| `project.diff-between-commits` | `GET /projects/{project-name}/commits/{commit-id}/diff` | no (3.7+) |  | `call` |  |
| `project.get-diff-for-file` | `GET /projects/{project-name}/commits/{commit-id}/files/{file-id}/diff` | no (3.7+) |  | `call` |  |
| `branch.list` | `GET /projects/{project-name}/branches/` | yes |  | `branch list` |  |
| `branch.get` | `GET /projects/{project-name}/branches/{branch-id}` | yes |  | `branch show` |  |
| `branch.create` | `PUT /projects/{project-name}/branches/{branch-id}` | yes |  | `branch create` | needs owner/ref permission |
| `branch.delete` | `DELETE /projects/{project-name}/branches/{branch-id}` | yes |  | `branch delete` | needs owner/ref permission |
| `branch.delete-many` | `POST /projects/{project-name}/branches:delete` | yes |  | `call` | needs owner/ref permission |
| `project.delete-changes` | `POST /projects/{project-name}/changes:delete` | no (3.7+) |  | `call` | admin capability |
| `branch.get-content` | `GET /projects/{project-name}/branches/{branch-id}/files/{file-id}/content` | yes |  | `project cat` | non-JSON body |
| `branch.create-commit` | `POST /projects/{project-name}/branches/{branch-id}/commit` | no (3.7+) |  | `call` | needs owner/ref permission |
| `branch.get-validation-options` | `GET /projects/{project-name}/branches/{branch-id}/validation-options` | no (3.7+) |  | `call` |  |
| `branch.suggest-reviewers` | `GET /projects/{project-name}/branches/{branch-id}/suggest_reviewers` | no (3.7+) |  | `call` |  |
| `branch.get-mergeable` | `GET /projects/{project-name}/branches/{branch-id}/mergeable` | yes |  | `call` |  |
| `branch.get-reflog` | `GET /projects/{project-name}/branches/{branch-id}/reflog` | yes |  | `call` | needs owner/ref permission |
| `child-project.list` | `GET /projects/{project-name}/children/` | yes |  | `project children` |  |
| `child-project.get` | `GET /projects/{project-name}/children/{child-project-name}` | yes |  | `call` |  |
| `tag.create` | `PUT /projects/{project-name}/tags/{tag-id}` | yes |  | `tag create` | needs owner/ref permission |
| `tag.list` | `GET /projects/{project-name}/tags/` | yes |  | `tag list` |  |
| `tag.get` | `GET /projects/{project-name}/tags/{tag-id}` | yes |  | `tag show` |  |
| `tag.delete` | `DELETE /projects/{project-name}/tags/{tag-id}` | yes |  | `tag delete` | needs owner/ref permission |
| `tag.delete-many` | `POST /projects/{project-name}/tags:delete` | yes |  | `call` | needs owner/ref permission |
| `commit.get` | `GET /projects/{project-name}/commits/{commit-id}` | yes |  | `project commit` |  |
| `commit.get-included-in` | `GET /projects/{project-name}/commits/{commit-id}/in` | yes |  | `project commit --in` |  |
| `commit.cherry-pick` | `POST /projects/{project-name}/commits/{commit-id}/cherrypick` | yes |  | `call` |  |
| `commit.list-files` | `GET /projects/{project-name}/commits/{commit-id}/files/` | yes |  | `call` |  |
| `dashboard.list` | `GET /projects/{project-name}/dashboards/` | yes |  | `project dashboards` |  |
| `dashboard.get` | `GET /projects/{project-name}/dashboards/{dashboard-id}` | yes |  | `call` |  |
| `dashboard.create` | `PUT /projects/{project-name}/dashboards/{dashboard-id}` | yes |  | `call` | needs owner/ref permission |
| `dashboard.update` | `PUT /projects/{project-name}/dashboards/{dashboard-id}` | yes |  | `call` | needs owner/ref permission |
| `dashboard.delete` | `DELETE /projects/{project-name}/dashboards/{dashboard-id}` | yes |  | `call` | needs owner/ref permission |
| `label.list` | `GET /projects/{project-name}/labels/` | yes |  | `project labels` |  |
| `label.get` | `GET /projects/{project-name}/labels/{label-name}` | yes |  | `call` |  |
| `label.create` | `PUT /projects/{project-name}/labels/{label-name}` | yes |  | `call` | needs owner/ref permission |
| `label.set` | `PUT /projects/{project-name}/labels/{label-name}` | yes |  | `call` | needs owner/ref permission |
| `label.delete` | `DELETE /projects/{project-name}/labels/{label-name}` | yes |  | `call` | needs owner/ref permission |
| `label.batch-update` | `POST /projects/{project-name}/labels/` | yes |  | `call` | needs owner/ref permission |
| `label.create-change-for-review` | `POST /projects/{project-name}/labels:review` | no (3.7+) |  | `call` | needs owner/ref permission |
| `submit-requirement.create` | `PUT /projects/{project-name}/submit_requirements/{submit-requirement-name}` | no (3.7+) |  | `call` | needs owner/ref permission |
| `submit-requirement.update` | `PUT /projects/{project-name}/submit_requirements/{submit-requirement-name}` | no (3.7+) |  | `call` | needs owner/ref permission |
| `submit-requirement.get` | `GET /projects/{project-name}/submit_requirements/{submit-requirement-name}` | no (3.7+) |  | `call` |  |
| `submit-requirement.list` | `GET /projects/{project-name}/submit_requirements` | no (3.7+) |  | `call` |  |
| `submit-requirement.delete` | `DELETE /projects/{project-name}/submit_requirements/{submit-requirement-name}` | no (3.7+) |  | `call` | needs owner/ref permission |
| `submit-requirement.batch-update` | `POST /projects/{project-name}/submit_requirements/` | no (3.7+) |  | `call` | needs owner/ref permission |
| `submit-requirement.create-change-for-review` | `POST /projects/{project-name}/submit_requirements:review` | no (3.7+) |  | `call` | needs owner/ref permission |
| `submit-requirement.get-templates` | `GET /projects/{project-name}/submit_requirements_templates` | no (3.7+) |  | `call` |  |
| `submit-requirement.get-template` | `GET /projects/{project-name}/submit_requirements_templates/{submit-requirement-template-name}` | no (3.7+) |  | `call` |  |
| `submit-requirement.migrate-labels` | `POST /projects/{project-name}/migrate-labels` | no (3.7+) |  | `call` | needs owner/ref permission |
| `submit-requirement.migrate-labels-for-review` | `POST /projects/{project-name}/migrate-labels:review` | no (3.7+) |  | `call` | needs owner/ref permission |

### Config (server) (40 endpoints)

| ID | Request | 3.6.8 | gerry today | Planned | Notes |
|---|---|---|---|---|---|
| `config.get-version` | `GET /config/server/version` | yes | init | `server version` |  |
| `config.get-info` | `GET /config/server/info` | yes |  | `server info` |  |
| `config.deactivate-stale-accounts` | `POST /config/server/deactivate.stale.accounts` | no (3.7+) |  | `call` | admin capability |
| `config.check-consistency` | `POST /config/server/check.consistency` | yes |  | `call` | admin capability |
| `config.reload` | `POST /config/server/reload` | yes |  | `call` | admin capability |
| `config.confirm-email` | `PUT /config/server/email.confirm` | yes |  | `call` | admin capability |
| `config.list-caches` | `GET /config/server/caches/` | yes |  | `call` | admin capability |
| `config.cache-operations` | `POST /config/server/caches/` | yes |  | `call` | admin capability |
| `config.get-cache` | `GET /config/server/caches/{cache-name}` | yes |  | `call` | admin capability |
| `config.flush-cache` | `POST /config/server/caches/{cache-name}/flush` | yes |  | `call` | admin capability |
| `config.get-summary` | `GET /config/server/summary` | yes |  | `call` | admin capability |
| `config.list-capabilities` | `GET /config/server/capabilities` | yes |  | `server capabilities` |  |
| `config.list-experiments` | `GET /config/server/experiments` | no (3.7+) |  | `call` |  |
| `config.list-global-labels` | `GET /config/server/labels` | no (3.7+) |  | `call` |  |
| `config.list-global-submit-requirements` | `GET /config/server/submit-requirements` | no (3.7+) |  | `call` |  |
| `config.list-tasks` | `GET /config/server/tasks/` | yes |  | `call` | admin capability |
| `config.get-task` | `GET /config/server/tasks/{task-id}` | yes |  | `call` | admin capability |
| `config.list-metrics` | `GET /config/server/metrics` | no (3.7+) |  | `call` | admin capability |
| `config.get-metric` | `GET /config/server/metrics/{metric-id}` | no (3.7+) |  | `call` | admin capability |
| `config.delete-task` | `DELETE /config/server/tasks/{task-id}` | yes |  | `call` | admin capability |
| `config.get-top-menus` | `GET /config/server/top-menus` | yes |  | `server info` |  |
| `config.get-default-user-preferences` | `GET /config/server/preferences` | yes |  | `call` |  |
| `config.set-default-user-preferences` | `PUT /config/server/preferences` | yes |  | `call` | admin capability |
| `config.get-default-diff-preferences` | `GET /config/server/preferences.diff` | yes |  | `call` |  |
| `config.set-default-diff-preferences` | `PUT /config/server/preferences.diff` | yes |  | `call` | admin capability |
| `config.get-default-edit-preferences` | `GET /config/server/preferences.edit` | yes |  | `call` |  |
| `config.set-default-edit-preferences` | `PUT /config/server/preferences.edit` | yes |  | `call` | admin capability |
| `config.index-changes` | `POST /config/server/index.changes` | no (3.7+) |  | `call` | admin capability |
| `config.list-indexes` | `GET /config/server/indexes` | no (3.7+) |  | `call` | admin capability |
| `config.get-index` | `GET /config/server/indexes/{index-name}` | no (3.7+) |  | `call` | admin capability |
| `config.list-index-versions` | `GET /config/server/indexes/{index-name}/versions` | no (3.7+) |  | `call` | admin capability |
| `config.get-index-version` | `GET /config/server/indexes/{index-name}/versions/{index-version}` | no (3.7+) |  | `call` | admin capability |
| `config.create-index-snapshot` | `POST /config/server/snapshot.indexes` | no (3.7+) |  | `call` | admin capability |
| `config.reindex` | `POST /config/server/indexes/{index-name}/versions/{index-version}/reindex` | no (3.7+) |  | `call` | admin capability |
| `config.flush-index` | `POST /config/server/indexes/{index-name}/flush` | no (3.7+) |  | `call` | admin capability |
| `config.cleanup-changes` | `POST /config/server/cleanup.changes` | no (3.7+) |  | `call` | admin capability |
| `config.cleanup-draft-comments` | `POST /config/server/cleanup.draft.comments` | no (3.7+) |  | `call` | admin capability |
| `config.passwords-to-tokens` | `POST /config/server/passwords.to.tokens` | no (3.7+) |  | `call` | admin capability |
| `config.reduce-token-lifetime` | `POST /config/server/reduce.token.lifetime` | no (3.7+) |  | `call` | admin capability |
| `config.get-experiment` | `GET /config/server/experiments/{experiment-name}` | no (3.7+) |  | `call` |  |

### Access (1 endpoints)

| ID | Request | 3.6.8 | gerry today | Planned | Notes |
|---|---|---|---|---|---|
| `access.list` | `GET /access/` | yes |  | `project access` |  |

### Plugins (7 endpoints)

| ID | Request | 3.6.8 | gerry today | Planned | Notes |
|---|---|---|---|---|---|
| `plugin.list` | `GET /plugins/` | yes |  | `plugin list` | admin capability |
| `plugin.install` | `PUT /plugins/{plugin-id}.jar` | yes |  | `call` | admin capability |
| `plugin.get-status` | `GET /plugins/{plugin-id}/gerrit~status` | yes |  | `call` | admin capability |
| `plugin.enable` | `POST /plugins/{plugin-id}/gerrit~enable` | yes |  | `call` | admin capability |
| `plugin.disable` | `POST /plugins/{plugin-id}/gerrit~disable` | yes |  | `call` | admin capability |
| `plugin.disable-delete` | `DELETE /plugins/{plugin-id}` | yes |  | `call` | admin capability |
| `plugin.reload` | `POST /plugins/{plugin-id}/gerrit~reload` | yes |  | `call` | admin capability |

### Documentation (1 endpoints)

| ID | Request | 3.6.8 | gerry today | Planned | Notes |
|---|---|---|---|---|---|
| `docs.search` | `GET /Documentation/` | yes |  | `docs search` |  |
