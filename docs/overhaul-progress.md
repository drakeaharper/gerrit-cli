# Overhaul progress

Running log for the `gerry-overhaul` branch. The plan is in
[overhaul-plan.md](overhaul-plan.md); user-facing changes are in
[../CHANGELOG.md](../CHANGELOG.md).

## Done

All eight phases of the plan have landed.

| Phase | What |
|---|---|
| 0 | Plan and REST coverage matrix |
| 1 | REST client (timeouts, GET/HEAD retries, XSSI, dry-run, pagination), error kinds and exit codes, 335-row endpoint registry, `api`, `call`, `endpoints`; every command moved onto the client and the SSH data fallbacks removed |
| 2 | `auth status/login/migrate/logout`; credentials from env, config file, macOS keychain or netrc; scriptable `init`; no prompts without a terminal |
| 3 | `--json` on every read; the deleted-line reply fix; `files`, `diff`, `cat`, `patch`, `related`, `messages`, `drafts`, `attention`, `reviewers`, `votes`, `review`, `submit`, `abandon`, `restore`, `revert`, `wip`, `ready`, `topic`, `hashtags` |
| 4 | `edit ...`, `change ...`, `blame`, `star` |
| 5 | `project`, `branch`, `tag`, `account`, `group`, `server`, `plugin`, `docs` |
| 6 | `gerry mcp` (read-only unless `--allow-writes`), `skills/gerry/SKILL.md`, `.claude-plugin/` |
| 7 | Generated `docs/commands` and `man/` with a sync test, completion (cobra), golangci-lint config and goreleaser config. No GitHub Actions: Drake chose to keep CI out of the repo |
| 8 | `saved` searches, `watch`, `update` safety checks |

Fixes found along the way: thread indexes that meant different
threads in different views, `fetch`/`cherry`/`tree` refs and remotes,
`api --decode` against real servers, docs search under `/a/`.

## Coverage (`go test -cover ./...`)

| Package | main (v0.20.0) | now |
|---|---|---|
| internal/apperr | n/a | 95.6% |
| internal/cmd | 13.9% | 67.7% |
| internal/config | 0% | 88.6% |
| internal/gerrit | 11.1% | 73.5% |
| internal/utils | 46.5% | 46.5% |
| total (internal/...) | | 63.7% |

Endpoint coverage:

- All 335 registry rows go through the client against an echo server
  in `TestEveryEndpointRoundTrips`, so each is reachable with `call`.
- 99 rows are exercised by command tests against httptest fixtures,
  measured by mapping every request the fake server saw to a registry
  ID.
- Of the 236 rows with no command test: 59 need an admin capability,
  32 need owner or ref permissions, 49 are newer than Gerrit 3.6.8,
  3 are deprecated, and 93 are ordinary endpoints reachable only
  through `call` (account settings writes, GPG keys, ported comments,
  per-revision reviewer views, group and project detail getters, and
  similar).

Live checks against Gerrit 3.6.8 were GET only: every new read
command, `mcp` read tools, and `watch`. Writes were tested against
httptest only.

## Decisions made

- Retries only for GET and HEAD. A write that reached Gerrit before
  the connection dropped should not be sent twice.
- `show` is an alias of `details`.
- The config key for a full base URL is `url`, matching `GERRIT_URL`.
- Reads of a single Gerrit object print Gerrit's JSON unchanged so its
  docs apply; list commands print the smaller views in
  [json.md](json.md).
- `review` publishes drafts on every patch set by default, like the
  web UI's Reply; `--keep-drafts` opts out.
- `change delete`, `branch delete` and `tag delete` ask first and need
  `--yes` without a terminal.
- The MCP server offers no submit, abandon or delete tools, caps tool
  output at 100 KB, and refuses write endpoints through
  `call_endpoint` unless started with `--allow-writes`.
- `watch --max-wait` instead of `--timeout`, which is the global
  per-request timeout.
- No GitHub Actions workflows. Run `go test -race ./...` and
  golangci-lint locally before merging. goreleaser runs by hand, and
  its config makes a draft release.
- The doc generator lives in `cmd/gendocs`, so the markdown and man
  libraries stay out of the gerry binary.
- Help text, README examples and one unit test used real colleagues'
  names and emails; they now use invented ones.

## Needs Drake

- **Draft fallback on the reply path.** When no patch set still has
  the file, gerry saves a draft on the thread's own patch set and
  publishes it. It refuses when you already have drafts on the change,
  so it cannot publish unsent work. Tested on httptest only; a live
  check would be a write to a real change.
- **License.** aaronshaf/ger and troy-mitchell/gerrit-cli say MIT in
  their READMEs but ship no LICENSE file. No code was copied; ideas
  only (draft fallback, base64 `cat`, diff layout). This repo also has
  no LICENSE file.
- **Keychain write exposure.** `security add-generic-password -w
  SECRET` puts the secret in the process list for a moment. Fixing it
  needs cgo against Security.framework. Netrc and env do not have this
  issue.
- **Stale files to delete by hand.** The old hand-written `gerry.1`
  at the repo root is superseded by `man/`, and an empty
  `internal/cmd/zz_debug_test.go` is left untracked from a coverage
  measurement. My shell's removal guard blocked deleting both.
- **Plugin icon.** `claude plugin validate` passes but warns there is
  no icon (a square PNG at `.claude-plugin/icon.png`).
- **`failures` relies on the CI host name** in build messages; test
  fixtures keep that host name so the parser matches.
- **Breaking changes** are listed in the CHANGELOG: SSH data fallbacks
  gone, `init` no longer tests SSH, specific exit codes, new error
  text, and thread numbers that can differ from before.
