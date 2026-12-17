# JSON output contract

Every read command accepts `--json`. Output goes to stdout as
indented JSON. Logs, progress and warnings go to stderr, so
`gerry ... --json | jq` always gets clean input.

Field names below are stable. New fields may be added; existing
ones will not be renamed or change type without a major version
bump and a CHANGELOG entry. Fields marked *optional* are left out
when empty.

## Errors

With `--json`, a failing command writes one object to stderr and
exits with the code from the table below.

```json
{"error": {"kind": "not_found", "message": "...", "exit_code": 6,
           "status": 404, "method": "GET", "path": "changes/4242",
           "gerrit_message": "Not found: 4242"}}
```

`status`, `method`, `path` and `gerrit_message` appear only when
Gerrit answered with an HTTP error.

| exit | kind | meaning |
|---|---|---|
| 0 | | success |
| 1 | `error` | anything else |
| 2 | `usage` | bad arguments, flags or input; missing value with no terminal |
| 3 | `config` | no config, invalid config, no credential found |
| 4 | `auth` | Gerrit returned 401 |
| 5 | `forbidden` | 403 |
| 6 | `not_found` | 404 |
| 7 | `conflict` | 409 or 412, such as a rebase conflict or existing drafts |
| 8 | `bad_request` | 400, 405 or 422 |
| 9 | `network` | connection failure, timeout, 408, 429 or 5xx |

## Writes

Write commands print `{"dry_run": true}` under `--dry-run` and
send nothing; the request they would have sent goes to stderr.
Otherwise they print the result object named for each command,
or `{}` when Gerrit's answer carries nothing useful.

## Change (`list`, `team`, `search`)

An array of:

| field | type | notes |
|---|---|---|
| `number` | int | |
| `id` | string | Gerrit's `project~branch~Change-Id` triplet, *optional* |
| `change_id` | string | `I...` Change-Id, *optional* |
| `project`, `branch`, `subject`, `status` | string | |
| `topic` | string | *optional* |
| `owner` | account | |
| `created`, `updated` | string | Gerrit timestamp, UTC, *optional* |
| `url` | string | web URL of the change |
| `patch_set` | int | current patch set, *optional* |
| `current_revision` | string | commit SHA, *optional* |
| `mergeable` | bool | *optional* |
| `labels` | map of label | *optional* |
| `reviewable` | bool | `team` and `list --reviewer` only |
| `blocked_by` | []string | reasons it is not reviewable, such as `merge_conflict` or `Code-Review=-1` |

Account: `account_id` (int), `name`, `username`, `email`, all
*optional*.

Label: `value` (the lowest negative vote, else the highest vote),
`min`, `max`, and `voted` (true when anyone cast a non-zero vote).

## `details` / `show`

Gerrit's own ChangeInfo, unchanged, with these options:
`DETAILED_LABELS`, `DETAILED_ACCOUNTS`, `CURRENT_REVISION`,
`CURRENT_COMMIT`, `SUBMIT_REQUIREMENTS`, `SUBMITTABLE`, plus
`CURRENT_FILES` with `--files`. See the
[ChangeInfo docs](https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#change-info).

## `comments`

An array of threads:

| field | type | notes |
|---|---|---|
| `index` | int | the number `comments reply` and `resolve` take |
| `file` | string | `/PATCHSET_LEVEL` for change-level threads |
| `line` | int | *optional* (file-level threads have none) |
| `patch_set` | int | patch set of the root comment, *optional* |
| `resolved` | bool | state of the newest comment |
| `comments` | []comment | oldest first |

Comment: `id`, `patch_set`, `line`, `author` (account), `message`,
`updated`, `unresolved` (bool), `in_reply_to` (*optional*).

## `comments reply` / `comments resolve`

| field | type | notes |
|---|---|---|
| `file` | string | |
| `line` | int | *optional*; absent when posted at file level |
| `in_reply_to` | string | comment id |
| `revision` | string | revision the reply went to |
| `strategy` | string | `current`, `current-file-level`, `patch-set`, `patch-set-file-level` or `draft` |

## `failures`

`found` (bool), `summary_link` (*optional*), `sections`: an array
of `title` and `failures` (each `name`, `link`).

## `unshare`

An array of `change`, `account`, and `error` (*optional*). The
exit code reflects the first failure.

## `trees`

An array of `path`, `head`, `branch`, `detached`, `bare`.

## `auth status`

`server`, `url`, `user`, `source` (`env`, `file`, `keychain`,
`netrc` or `none`), `detail`, `config_path`, `checked`, `valid`
(with `--check`), `account`, `warning`. Never includes a secret.

## `endpoints`

An array of registry rows: `id`, `title`, `method`, `path`,
`query`, `raw`, `requires` (`admin` or `permission`), `since`,
`deprecated`, `sensitive`, `doc`, `group`, `params`, `doc_url`.

## Gerrit objects passed through

These commands print Gerrit's own JSON unchanged, so Gerrit's
[REST docs](https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html)
are the field reference.

| command | output |
|---|---|
| `files` | map of path to FileInfo |
| `diff <change> <file>` | DiffInfo |
| `diff <change> [file file...]` | map of path to DiffInfo (`/COMMIT_MSG` and other magic files left out when no file is named) |
| `related` | RelatedChangesInfo |
| `messages` | array of ChangeMessageInfo, after `--no-auto` and `-n` |
| `drafts` | map of path to array of CommentInfo |
| `attention` | array of AttentionSetInfo |
| `reviewers` | array of ReviewerInfo |
| `reviewers suggest` | array of SuggestedReviewerInfo |
| `votes` | the change's `labels` object (DETAILED_LABELS) |
| `review`, `drafts publish` | ReviewResult |
| `submit`, `abandon`, `restore`, `revert` | ChangeInfo (for `revert`, the new change) |
| `drafts add`, `drafts edit` | CommentInfo |
| `edit show` | EditInfo with its file list (`{}` when there is no edit) |
| `change create`, `change move`, `change cherry-pick` | ChangeInfo |
| `change included-in` | IncludedInInfo |
| `change submitted-together` | array of ChangeInfo |
| `change mergeable` | MergeableInfo |
| `change actions` | map of action name to ActionInfo |
| `change check` | ChangeInfo with `problems` |
| `change commit` | CommitInfo |
| `change pure-revert` | PureRevertInfo |
| `blame` | array of BlameInfo |
| `project`, `branch`, `tag`, `account`, `group`, `server`, `plugin`, `docs` reads | the matching Gerrit object or list (for example ProjectInfo map, BranchInfo array, AccountDetailInfo) |
| `branch create`, `tag create` | BranchInfo / TagInfo |

## Small gerry objects

| command | fields |
|---|---|
| `cat` | `file`, and `content` (UTF-8 text) or `content_base64` (anything else) |
| `patch` | `patch` |
| `topic` | `topic` (empty string when none) |
| `hashtags` | `hashtags` (array) |
| `wip`, `ready` | `change` |
| `drafts delete` | `deleted` (array of draft IDs) |
| `attention add` / `remove` | `added` / `removed` (array of accounts) |
| `votes delete` | `change`, `account`, `label` |
| `edit put` | `change`, `file`, `bytes` |
| other `edit` writes, `change message` | `change` |
| `change delete` | `change`, `deleted` |
| `change private` | `change`, `private` |
| `change description` | `description` |
| `star` | `change`, `starred` |
| `branch delete`, `tag delete` | `project`, `branch` or `tag`, `deleted` |

## `api` and `call`

Gerrit's response body with the XSSI prefix removed, pretty
printed. Sensitive endpoints have secret fields replaced with
`"[redacted]"` unless `--show-secret` is given.

## `version`

`version`, `build_time`.
