# Overhaul progress

Running log for the `gerry-overhaul` branch. The plan is in
[overhaul-plan.md](overhaul-plan.md); user-facing changes are in
[../CHANGELOG.md](../CHANGELOG.md).

## Done

| Phase | What | Commit |
|---|---|---|
| 0 | Plan and REST coverage matrix | `docs: add overhaul plan...` |
| 1 | REST client, error kinds and exit codes, dry-run, retries, pagination, 335-row endpoint registry | `feat(gerrit): add REST client core...` |
| 1 | Every command on the new client; SSH data fallbacks removed | `feat: move commands onto the new client...` |
| 1 | `api`, `call`, `endpoints` | `feat: add api, call and endpoints...` |
| 2 | `auth status/login/migrate/logout`, keychain, netrc, env, scriptable `init`, non-TTY prompt guard | `feat: add auth commands...` |
| 3 (part) | Deleted-line reply fix, `--json` on every read, write results through one helper, usage/config exit codes, command golden tests | `fix(comments): reply when a thread's file left the diff` |

## Next

1. Phase 3 curated commands: `files`, `diff`, `cat`, `patch`,
   `related`, `messages`, `drafts`, `attention`, `reviewers`,
   `votes`, `review`, `submit`, `abandon`, `restore`, `revert`,
   `wip`, `ready`, `topic`, `hashtags`.
2. Phase 4: `edit ...`, `change ...`, `blame`, `star`.
3. Phase 5: project, branch, tag, account, group, server, plugin,
   docs.
4. Phase 6: `gerry mcp`, skill, `.claude-plugin`.
5. Phase 7: completion, man page, `docs/commands`, CI, goreleaser.
6. Phase 8: `watch`, saved searches, `update` checks.

## Coverage (`go test -cover ./...`)

| Package | main (v0.20.0) | now |
|---|---|---|
| internal/apperr | n/a | 95.6% |
| internal/cmd | 13.9% | 55.1% |
| internal/config | 0% | 89.4% |
| internal/gerrit | 11.1% | 73.2% |
| internal/utils | 46.5% | 46.5% |

Every one of the 335 registry rows is sent through the client
against an echo server by `TestEveryEndpointRoundTrips`.

## Decisions made

- Retries only for GET and HEAD (plan said idempotent PUT and
  DELETE too). A write that reached Gerrit before the connection
  dropped should not be sent twice.
- `show` is an alias of `details` with the same output, rather
  than a new command.
- The config key for a full base URL is `url`, matching
  `GERRIT_URL`.
- `--json` on `details` returns Gerrit's ChangeInfo unchanged, so
  agents can follow Gerrit's own docs. List commands return the
  smaller `changeView` documented in [json.md](json.md).
- Golden tests pin the clock and replace the test server's port,
  so they stay stable.
- A pre-existing unit test held real email addresses and a real
  project name; it now uses invented ones.

## Needs Drake

- **Draft fallback on the reply path.** When no patch set still
  has the file, gerry creates a draft on the thread's own patch
  set and publishes it with `drafts: PUBLISH`. It refuses when the
  user already has drafts on that change, so it cannot publish
  someone's unsent work. Tested only against httptest; a live
  check would need a write to a real change.
- **License.** aaronshaf/ger and troy-mitchell/gerrit-cli say MIT
  in their READMEs but ship no LICENSE file. No code has been
  copied; ideas only (draft fallback, base64 `cat`, diff layout).
- **Keychain write exposure.** `security add-generic-password -w
  SECRET` puts the secret in the process argument list for a
  moment, where another local user's `ps` could see it. The
  `security` tool has no stdin option for this; the fix would be
  cgo against Security.framework. Netrc and env do not have this
  issue.
- **`failures` relies on the CI host name** in build messages.
  Test fixtures keep that host so the parser matches; no people or
  real changes appear in them.
