# gerry - Gerrit CLI Tool

A command-line interface for interacting with Gerrit Code Review, designed for developers who prefer terminal workflows over web interfaces.

## Features

- **Easy Setup**: Interactive configuration wizard with `gerry init`
- **List Changes**: View your open changes with `gerry list` (includes mergeable status)
- **Team Review**: See changes where you're a reviewer or CC'd with `gerry team`
- **Share Changes**: Add reviewers and CCs to changes with `gerry share`, and remove them with `gerry unshare`
- **Review Comments**: Read, reply to, add, resolve, and unresolve inline comments with `gerry comments` (supports batch posting)
- **Review History**: Crawl every comment you (or anyone) left across many changes with `gerry comments mine`
- **Vote on Changes**: Post label votes (Code-Review, QA-Review, Product-Review, Lint-Review, Verified) with `gerry vote`, or a message-only comment with `gerry comment`
- **Change Details**: Get comprehensive change information with `gerry details`
- **Local Workflow**: Fetch and cherry-pick changes with `gerry fetch` and `gerry cherry-pick`
- **Worktree Management**: Review changes in isolated worktrees with `gerry tree`
- **Build Management**: Retrigger builds and view failures with `gerry retrigger` and `gerry failures`
- **Cross-Repo Analysis**: Analyze merged changes across all repositories with `gerry analyze`
- **Rebase Changes**: Trigger server-side rebase with `gerry rebase`
- **Whole review from the terminal**: `files`, `diff`, `cat`, `drafts`, `attention`, `review`, `submit`, `abandon`, `revert`, `wip`, `ready`, `topic`, `hashtags`, server-side `edit`, and the `change` group
- **Projects and accounts**: `project`, `branch`, `tag`, `account`, `group`, `server`
- **Every REST endpoint**: `gerry endpoints`, `gerry call <id>`, and the raw `gerry api`
- **Built for scripts and agents**: `--json` on every read, `--dry-run` on every write, specific exit codes, and an MCP server (`gerry mcp`)
- **Safer credentials**: macOS keychain, `~/.netrc` or environment variables, with `gerry auth`

## Installation

### From Source

1. **Prerequisites**
   - Go 1.21 or later
   - Git
   - SSH access to your Gerrit server (only for `fetch`, `cherry` and `tree`)
   - Gerrit HTTP password (found in Gerrit Settings → HTTP Password)

2. **Clone the repository**
   ```bash
   git clone https://github.com/drakeaharper/gerrit-cli.git
   cd gerrit-cli
   ```

3. **Build and install**
   ```bash
   # Easy install (recommended - handles PATH automatically)
   ./install.sh
   
   # Or manually
   make install
   
   # Or install to $GOPATH/bin using go install
   make install-go
   ```

4. **Initialize configuration**
   ```bash
   gerry init
   ```

### Using Go Install

```bash
go install github.com/drakeaharper/gerrit-cli/cmd/gerry@latest
gerry init
```

## Quick Start

1. **Initialize gerry** (first time only)
   ```bash
   gerry init
   ```
   This will walk you through setting up your Gerrit server connection.

2. **List your open changes**
   ```bash
   gerry list
   ```

3. **View comments on a change**
   ```bash
   gerry comments 384465
   ```

4. **Fetch a change locally**
   ```bash
   gerry fetch 384465
   ```

## Scripts and agents

Every read takes `--json`; field names are listed in
[docs/json.md](docs/json.md). Logs and progress go to stderr, so stdout
stays parseable. Every write takes `--dry-run`, which prints the request
to stderr and sends nothing. `--no-input` makes a missing value an error
instead of a prompt, and prompts never run without a terminal.

```bash
gerry list --reviewer --json | jq -r '.[] | select(.reviewable) | .number'
gerry review 12345 -l Code-Review=+1 -m "LGTM" --dry-run
gerry details 4242 --json; echo $?   # 6: not found
```

Exit codes: 0 ok, 1 other, 2 usage, 3 config, 4 auth, 5 forbidden,
6 not found, 7 conflict, 8 bad request, 9 network or server error. With
`--json`, an error is a JSON object on stderr that includes Gerrit's own
message.

## Credentials

`gerry auth status` shows where the HTTP password comes from without
printing it. Sources, in order: `GERRIT_HTTP_PASSWORD` or `GERRIT_TOKEN`,
the config file, the macOS keychain, then `~/.netrc`.

```bash
gerry auth login --store keychain     # prompts for the password
gerry auth migrate --store keychain   # move a plaintext password out of the config file
printf '%s' "$TOKEN" | gerry init --server gerrit.example.com --user alex --password-stdin --store netrc
```

With `GERRIT_URL` (or `GERRIT_SERVER`) and `GERRIT_USER` set, gerry runs
without a config file. `GERRY_CONFIG` or `--config` picks another file.

## Any REST endpoint

```bash
gerry endpoints attention            # find an endpoint ID
gerry call attention.list change-id=12345
gerry call change.query q="is:open owner:self" n=5
gerry api GET /changes/12345/revisions/current/patch --decode
gerry api POST /changes/12345/wip --body '{"message":"later"}' --dry-run
```

`gerry endpoints` lists all 335 documented endpoints, with the ones that
need admin rights or a newer Gerrit than yours marked.

## MCP server and Claude Code plugin

`gerry mcp` runs a Model Context Protocol server on stdio. It is
read-only unless started with `--allow-writes`, and even then it offers
no submit, abandon or delete.

```bash
claude mcp add gerry -- gerry mcp
```

This repository is also a Claude Code plugin marketplace: the plugin
bundles the MCP server with a `gerry` skill ([skills/gerry/SKILL.md](skills/gerry/SKILL.md)).

```
/plugin install gerry --marketplace drakeaharper/gerrit-cli
```

## Completion and man pages

```bash
gerry completion zsh > "${fpath[1]}/_gerry"   # also bash, fish, powershell
make install-man                               # pages from man/
```

The full command reference is in [docs/commands](docs/commands/README.md).
It and `man/` are generated with `make docs`, and `go test` fails if they
fall out of date.

## Usage Examples

### Daily Workflow

**Morning code review routine:**
```bash
# See changes where you're a reviewer or CC'd
gerry team

# Filter to changes from your team
gerry team -f "ownerin:learning-experience"

# Check details on an interesting change
gerry details 384465

# Read through the comments
gerry comments 384465

# Fetch the change to test locally
gerry fetch 384465

# After testing, cherry-pick it to your branch
git checkout my-feature-branch
gerry cherry 384465
```

**Sharing changes with your team:**
```bash
# Add your team as CC on a change
gerry share 384465 --cc learning-experience

# Add specific reviewers
gerry share 384465 -r alice -r bob

# Mix reviewers and CCs
gerry share 384465 -r lead-reviewer --cc my-team

# Remove yourself as a reviewer (also deletes your votes)
gerry unshare 384465
```

**Working with your own changes:**
```bash
# List your open changes
gerry list

# Get detailed view with files
gerry list --detailed

# Check a specific change with file listing
gerry details 384465 --files

# View only unresolved comments
gerry comments 384465

# View all comments (resolved and unresolved)
gerry comments 384465 --all
```

**Posting comments:**
```bash
# Reply to a comment thread (interactive picker)
gerry comments reply 384465

# Reply to a specific thread by index from `gerry comments` output
gerry comments reply 384465 -t 2 -m "Thanks, fixed in PS3"

# Add a new inline comment on a file/line
gerry comments add 384465 -f main.go -l 42 -m "Consider renaming this"

# Add a resolved comment instead of unresolved
gerry comments add 384465 -f main.go -l 42 -m "nit" --unresolved=false

# Post many comments in a single REST call via a JSON batch file
gerry comments add 384465 --batch comments.json

# Stream a batch from stdin
cat comments.json | gerry comments add 384465 --batch -

# Mark a thread as resolved (or unresolved)
gerry comments resolve 384465 -t 1
gerry comments unresolve 384465 -t 1 -m "Reopening — still an issue"
```

Batch JSON shape:
```json
[
  {"file": "main.go", "line": 10, "message": "rename"},
  {"file": "main.go", "line": 42, "message": "nit", "unresolved": false},
  {"file": "util.go", "line": 7,  "message": "dead code"}
]
```

**Crawling your own review history:**

Gerrit has no "all comments by user" endpoint, so `gerry comments mine` walks the
search API and pulls each matching change's comments, keeping the ones by the
target author. Comments stay grouped into their reply threads.

```bash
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

| Flag | Purpose |
|------|---------|
| `--author` | Whose comments to collect (email, username, or `self`) |
| `--owner` | Only changes owned by this account |
| `--project` / `--status` | Narrow by repo or change status |
| `--since` / `--until` | Date window on change update time (`YYYY-MM-DD`) |
| `-q, --query` | Extra raw Gerrit query terms to AND in |
| `-n, --limit` | Cap changes crawled (`0` = all matching) |
| `--thread` | Keep other people's comments in each matched thread |
| `--unresolved` | Only threads still unresolved (skips change-level messages) |
| `--no-messages` | Inline comments only |
| `-f, --format` | `text` (default), `json`, `markdown` |
| `-o, --output` | Write to a file instead of stdout |
| `--concurrency` | Changes fetched in parallel (default 8) |

Progress goes to stderr, so `--format json` is safe to pipe straight into `jq`.

**Voting on changes:**
```bash
# Code-Review +2
gerry vote 384465 --cr +2

# Multiple labels with a message
gerry vote 384465 --cr +1 --qa +1 -m "LGTM after CI"

# Product-Review and Verified
gerry vote 384465 --pr +1 --verified +1

# Arbitrary label via -l NAME=VALUE (repeatable)
gerry vote 384465 -l Code-Review=+2 -l QA-Review=+1

# Message only, no vote (also: gerry vote 384465 -m "...")
gerry comment 384465 -m "responded to the feedback above"
```

### Analysis Workflows

**Generate contribution reports:**
```bash
# Analyze all repos for the current year
gerry analyze --start-date 2025-01-01 --end-date 2025-12-31

# Analyze a specific repository
gerry analyze --repo canvas-lms --start-date 2025-01-01

# Export to different formats
gerry analyze --start-date 2025-01-01 --format json -o report.json
gerry analyze --start-date 2025-01-01 --format csv -o report.csv

# Monthly team report
gerry analyze --start-date 2025-11-01 --end-date 2025-11-30 -o nov_report.md
```

### Advanced Usage

**Worktree workflows:**
```bash
# Create an isolated worktree to review a change
gerry tree setup 384465

# List all worktrees
gerry trees

# Rebase the current worktree
gerry tree rebase

# Clean up worktrees when done
gerry tree cleanup
```

**Build management:**
```bash
# Retrigger a failed build
gerry retrigger 384465

# Get the failure link to investigate
gerry failures 384465
```

**Rebasing changes:**
```bash
# Rebase a change onto the target branch HEAD
gerry rebase 384465

# Rebase onto a specific branch or commit
gerry rebase 384465 --base main
gerry rebase 384465 --base abc123def

# Rebase onto another change's patchset
gerry rebase 384465 --base 67890~2

# Allow rebasing with conflicts (creates conflict markers)
gerry rebase 384465 --allow-conflicts
```

**Cherry-picking workflows:**
```bash
# Cherry-pick without committing (for review/modification)
gerry cherry 384465 --no-commit

# Cherry-pick a specific patchset
gerry cherry 384465 3

# Cherry-pick skipping git hooks
gerry cherry 384465 --no-verify
```

**Fetching workflows:**
```bash
# Fetch without checking out (stays on current branch)
gerry fetch 384465 --no-checkout

# Fetch a specific patchset
gerry fetch 384465 2

# Fetch and skip git hooks during checkout
gerry fetch 384465 --no-verify
```

**Using different filters:**
```bash
# See merged changes
gerry list --status merged

# Limit number of results
gerry list --limit 10

# Combine filters
gerry list --reviewer --status open --limit 5
```

## Updating

How you update gerry depends on how you installed it:

### If installed from source (git clone)

Use the built-in update command from anywhere:
```bash
gerry update
```

Or manually from the source directory:
```bash
cd gerrit-cli
git pull
make install
```

### If installed with go install

Reinstall with the latest version:
```bash
go install github.com/drakeaharper/gerrit-cli/cmd/gerry@latest
```

Or install a specific version:
```bash
go install github.com/drakeaharper/gerrit-cli/cmd/gerry@v0.2.0
```

### Check your current version

```bash
gerry version
```

## Configuration

Configuration is stored in `~/.gerry/config.json`. You can also use environment variables:

- `GERRIT_SERVER`: Gerrit server hostname
- `GERRIT_PORT`: SSH port (default: 29418)
- `GERRIT_USER`: Your Gerrit username
- `GERRIT_HTTP_PASSWORD`: Your HTTP password
- `GERRIT_PROJECT`: Default project

### Configuration File Format

```json
{
  "server": "gerrit.example.com",
  "port": 29418,
  "http_port": 8080,
  "user": "your-username",
  "http_password": "your-http-password",
  "project": "default-project",
  "reviewability": {
    "block_merge_conflict": true,
    "blocking_labels": {
      "Code-Review": -1,
      "QA-Review": -1,
      "Lint-Review": -2
    }
  }
}
```

**Note about configuration:**
- `port`: SSH port (usually 29418)
- `http_port`: HTTP/HTTPS port for REST API (common values: 443, 8080, 8443)
  - If not specified, auto-detection will try to determine the correct port
  - For SSH port 29418, it defaults to HTTPS on port 443
- SSH key selection is handled by your SSH client configuration (`~/.ssh/config`)
  - Ensure your SSH keys are properly configured for the Gerrit server
  - The SSH client will use your default keys or those specified in `~/.ssh/config`

#### Reviewability rules

`gerry list --reviewer` and `gerry team` split changes into **Reviewable** and
**Not reviewable** sections. The `reviewability` block controls what lands in
"Not reviewable". It is optional — omit it entirely and the built-in defaults
shown above apply.

- `block_merge_conflict`: when `true` (default), a change with a merge conflict
  is not reviewable (the author must rebase first). Set `false` to ignore it.
- `blocking_labels`: maps a label name to a vote **threshold**. A change is not
  reviewable when its lowest vote for that label is **at or below** the
  threshold. Defaults: `Code-Review` and `QA-Review` block at `-1` (i.e. -1 or
  -2), `Lint-Review` only at `-2`.
  - To only treat `Code-Review -2` as blocking (e.g. so a sticky -2 that carries
    across patchsets doesn't hide everything), set `"Code-Review": -2`.
  - Remove a label from the map to stop it blocking at all.
  - Add any custom label your Gerrit uses.

Environment variables take precedence over configuration file values.

## Commands

### `gerry init`
Interactive setup wizard that configures your Gerrit connection.

### `gerry list`
List your open changes.
- `--detailed`: Show detailed information including patch set numbers
- `--reviewer`: Show changes that need your review
- `--status`: Filter by status (open, merged, abandoned)
- `--limit`: Maximum number of changes to show

Column headers are abbreviated to keep the table compact: `CR` (Code-Review), `QR` (QA-Review), `LR` (Lint-Review), `V` (Verified), `M` (Mergeable). `Updated` shows a compact relative time (`5h`, `2d`, `3w`).

### `gerry team`
Show changes where you are a reviewer or CC'd.
- `--detailed`: Show detailed information
- `--status`: Filter by status (open, merged, abandoned)
- `--all-verified`: Include changes with all verified states (default: only Verified+1)
- `-f, --filter`: Additional Gerrit query filter (e.g., `ownerin:learning-experience`)
- `-n, --limit`: Maximum number of changes to show (default 25)

Uses the same abbreviated columns as `gerry list`: `CR`, `QR`, `LR`, `V` (Verified), `M` (Mergeable), plus compact relative times in `Updated`.

### `gerry share <change-id>`
Add reviewers or CCs to a change.
- `-r, --reviewer`: Add reviewer (can be user or group, repeatable)
- `--cc`: Add CC (can be user or group, repeatable)

Examples:
```bash
gerry share 12345 -r john.doe
gerry share 12345 --cc learning-experience
gerry share 12345 -r alice -r bob --cc my-team
```

### `gerry unshare <change-id>...`
Remove reviewers or CCs from one or more changes. With no `-r`, removes you. Removing a reviewer also deletes any votes they cast.
- `-r, --reviewer`: Reviewer or CC to remove (repeatable, default: you)

Examples:
```bash
gerry unshare 12345
gerry unshare 12345 23456 34567
gerry unshare 12345 -r john.doe
```

### `gerry analyze`
Analyze merged changes across all repositories or a specific repository within a date range.
- `--start-date`: Start date for analysis (YYYY-MM-DD)
- `--end-date`: End date for analysis (YYYY-MM-DD)
- `--repo`: Filter by specific repository
- `--format`: Output format (markdown, json, csv)
- `--output`: Save report to file

See [docs/analyze_command.md](docs/analyze_command.md) for detailed usage examples.

### `gerry comments <change-id>`
View comments on a specific change.
- `--all`: Show all comments (default: unresolved only)

Subcommands:

- `gerry comments reply <change-id>` — Reply to an inline comment thread.
  - `-t, --thread`: Thread index (from `gerry comments` output); omit for an interactive picker.
  - `-m, --message`: Reply message.
- `gerry comments add <change-id>` — Add a new inline comment.
  - `-f, --file`: File path to comment on.
  - `-l, --line`: Line number.
  - `-m, --message`: Comment message.
  - `--unresolved`: Mark new thread as unresolved (default `true`).
  - `--batch`: Path to a JSON file with multiple comments, or `-` for stdin. Posts all entries in a single REST call.
- `gerry comments resolve <change-id>` — Mark a thread as resolved.
  - `-t, --thread`: Thread index.
  - `-m, --message`: Optional message (defaults to `Done`).
- `gerry comments unresolve <change-id>` — Mark a thread as unresolved.
  - `-t, --thread`: Thread index.
  - `-m, --message`: Optional message.

### `gerry vote <change-id>`
Post label votes via Gerrit's Set Review API. Shortcut flags cover common labels; use `-l NAME=VALUE` for any other label.
- `--cr`: Code-Review vote (`-2`..`+2`)
- `--qa`: QA-Review vote
- `--pr`: Product-Review vote
- `--lint`: Lint-Review vote
- `--verified`: Verified vote
- `-l, --label`: Arbitrary `NAME=VALUE` label vote (repeatable)
- `-m, --message`: Optional message to attach

Examples:
```bash
gerry vote 12345 --cr +2
gerry vote 12345 --cr +1 --qa +1 -m "LGTM"
gerry vote 12345 -l Code-Review=+2 -l QA-Review=+1
```

### `gerry details <change-id>`
Show comprehensive information about a change including files, reviewers, and scores.

### `gerry fetch <change-id> [patchset]`
Fetch a change and checkout to FETCH_HEAD. If patchset is not specified, fetches the current patch set.

### `gerry cherry <change-id> [patchset]`
Fetch and cherry-pick a change. If patchset is not specified, uses the current patch set.
- `--no-commit`: Don't commit the cherry-pick
- `--no-verify`: Skip git hooks during cherry-pick

Also available as `gerry cherry-pick` for familiarity with git.

### `gerry tree`
Manage git worktrees for reviewing Gerrit changes in isolation.

Subcommands:
- `gerry tree setup <change-id>`: Create a worktree for a Gerrit change
- `gerry tree cleanup`: Remove worktrees
- `gerry tree rebase`: Rebase current worktree

### `gerry trees`
List all git worktrees in the current repository.

### `gerry retrigger <change-id>`
Retrigger Canvas LMS build for a change by posting a `__TRIGGER_CANVAS_LMS__` comment.

### `gerry failures <change-id>`
Get the most recent build failure link from Service Cloud Jenkins for a change.

### `gerry rebase <change-id>`
Rebase a change using Gerrit's server-side rebase API.
- `-b, --base`: Base to rebase onto (commit SHA, branch, or change~patchset)
- `--allow-conflicts`: Allow rebasing with conflicts (creates conflict markers)

Examples:
```bash
gerry rebase 12345
gerry rebase 12345 --base main
gerry rebase 12345 --base 67890~2
gerry rebase 12345 --allow-conflicts
```

### `gerry update`
Update gerry to the latest version by pulling from git and rebuilding. Must be run from the source directory.
- `--skip-pull`: Skip git pull and just rebuild

## Development

### Building from Source

```bash
# Build for current platform
make build

# Run tests
make test

# Run tests with coverage
make test-coverage

# Cross-compile for multiple platforms
make build-all

# Clean build artifacts
make clean

# Format code
make fmt

# Run go vet
make vet

# Install dependencies
make deps
```

### Makefile Targets

- `make build` - Build the binary for current platform
- `make install` - Build and install to best available location
- `make install-go` - Build and install to $GOPATH/bin
- `make install-man` - Install man page to appropriate location
- `make update` - Clean, build, and install (for development)
- `make test` - Run all tests
- `make test-coverage` - Run tests with coverage report
- `make deps` - Download and tidy dependencies
- `make clean` - Remove build artifacts
- `make build-linux` - Build for Linux AMD64
- `make build-windows` - Build for Windows AMD64
- `make build-darwin` - Build for macOS (Intel and Apple Silicon)
- `make build-all` - Build for all platforms
- `make run` - Run the application directly
- `make fmt` - Format Go code
- `make vet` - Run go vet
- `make lint` - Run golangci-lint (requires golangci-lint installation)

## Troubleshooting

### Common Issues

**"Config file not found" error:**
```bash
# Run the setup wizard
gerry init
```

**"Authentication failed" error:**
```bash
# Check your HTTP password in Gerrit Settings → HTTP Password
# Regenerate if needed and run init again
gerry init
```

**"Not in a git repository" error:**
```bash
# Make sure you're in a git repository
git status

# Or clone the repository first
git clone <repo-url>
cd <repo-name>
```

**"Working directory is not clean" error (cherry-pick):**
```bash
# Commit or stash your changes first
git add .
git commit -m "Work in progress"

# Or stash them
git stash
```

**SSH connection issues:**
```bash
# Test SSH connection manually
ssh -p 29418 username@gerrit.server.com gerrit version

# Check SSH key permissions (for your default keys)
chmod 600 ~/.ssh/id_rsa ~/.ssh/id_ed25519 ~/.ssh/id_ecdsa

# If using a specific key, configure it in ~/.ssh/config:
# Host gerrit.server.com
#   IdentityFile ~/.ssh/your_key
#   Port 29418
```

**REST API timeout issues:**
```bash
# Check if the HTTP port is correct
# Common ports: 443 (HTTPS), 8080 (HTTP)
gerry init  # Reconfigure with correct port
```

### Getting Help

**Command-specific help:**
```bash
gerry <command> --help
```

**Verbose output for debugging:**
```bash
gerry --verbose list
```

**Check version:**
```bash
gerry version
```

**View manual page:**
```bash
man gerry  # If man page is installed
```

**Update to latest version:**
```bash
# From source directory
gerry update
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT
