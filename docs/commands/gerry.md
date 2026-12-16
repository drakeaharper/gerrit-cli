## gerry

Gerrit Code Review from the terminal

### Synopsis

gerry is a command-line client for Gerrit Code Review.

Daily review:
  gerry team                     changes waiting on you
  gerry show 12345               labels, reviewers, files, commit message
  gerry comments 12345           unresolved threads
  gerry comments reply 12345 -t 2 -m "Fixed in PS4"
  gerry vote 12345 --cr +1 -m "LGTM"

Every Gerrit REST endpoint:
  gerry endpoints                list all 335 documented endpoints
  gerry call change.get-topic change-id=12345
  gerry api GET /changes/12345/topic

For scripts and agents:
  --json       machine-readable output on every read command
  --dry-run    print write requests instead of sending them
  --no-input   never prompt; fail with exit code 2 instead
  Exit codes: 0 ok, 1 error, 2 usage, 3 config, 4 auth, 5 forbidden,
  6 not found, 7 conflict, 8 rejected input, 9 network or server error.

### Options

```
      --config string      config file (default $GERRY_CONFIG or ~/.gerry/config.json)
      --dry-run            print write requests to stderr instead of sending them
  -h, --help               help for gerry
      --json               print machine-readable JSON
      --no-color           disable colored output (also NO_COLOR)
      --no-input           never prompt; fail when a value is missing
      --timeout duration   timeout for each Gerrit request (default 1m0s)
  -v, --verbose            log requests and debug details to stderr
```

### SEE ALSO

* [gerry abandon](gerry_abandon.md)	 - Abandon a change
* [gerry account](gerry_account.md)	 - Read accounts: yours by default
* [gerry analyze](gerry_analyze.md)	 - Analyze merged changes across repositories
* [gerry api](gerry_api.md)	 - Send any REST request to Gerrit (raw escape hatch)
* [gerry attention](gerry_attention.md)	 - Show or change who a change is waiting on
* [gerry auth](gerry_auth.md)	 - Show, store, or move the Gerrit HTTP credential
* [gerry blame](gerry_blame.md)	 - Show which commits last touched each line range of a file
* [gerry branch](gerry_branch.md)	 - List, show, create and delete branches
* [gerry call](gerry_call.md)	 - Call a documented Gerrit endpoint by registry ID
* [gerry cat](gerry_cat.md)	 - Print a file as it is in a patch set
* [gerry change](gerry_change.md)	 - Less common change operations: create, move, delete, inspect
* [gerry cherry](gerry_cherry.md)	 - Cherry-pick a change
* [gerry comment](gerry_comment.md)	 - Post a change-level comment (no vote)
* [gerry comments](gerry_comments.md)	 - View and manage comments on a change
* [gerry completion](gerry_completion.md)	 - Generate the autocompletion script for the specified shell
* [gerry details](gerry_details.md)	 - Show change details
* [gerry diff](gerry_diff.md)	 - Show a patch set's diff
* [gerry docs](gerry_docs.md)	 - Search the server's documentation
* [gerry drafts](gerry_drafts.md)	 - List, add, edit, delete and publish your draft comments
* [gerry edit](gerry_edit.md)	 - Change files on a change from the server, without a local checkout
* [gerry endpoints](gerry_endpoints.md)	 - List every Gerrit REST endpoint gerry can call
* [gerry failures](gerry_failures.md)	 - Get the most recent build failure link
* [gerry fetch](gerry_fetch.md)	 - Fetch a change
* [gerry files](gerry_files.md)	 - List the files a patch set changes
* [gerry group](gerry_group.md)	 - Read groups and their members
* [gerry hashtags](gerry_hashtags.md)	 - Show, add or remove a change's hashtags
* [gerry init](gerry_init.md)	 - Initialize gerry configuration
* [gerry list](gerry_list.md)	 - List changes
* [gerry mcp](gerry_mcp.md)	 - Run an MCP server on stdio so AI agents can use Gerrit
* [gerry messages](gerry_messages.md)	 - Show a change's message history
* [gerry patch](gerry_patch.md)	 - Print a patch set as a git-format patch
* [gerry plugin](gerry_plugin.md)	 - List installed plugins (needs admin on most servers)
* [gerry project](gerry_project.md)	 - Read projects: list, config, access, labels, files
* [gerry ready](gerry_ready.md)	 - Mark a work-in-progress change ready for review
* [gerry rebase](gerry_rebase.md)	 - Rebase a change onto a new base
* [gerry related](gerry_related.md)	 - List the changes this one depends on or that depend on it
* [gerry restore](gerry_restore.md)	 - Restore an abandoned change
* [gerry retrigger](gerry_retrigger.md)	 - Retrigger Canvas LMS build for a change
* [gerry revert](gerry_revert.md)	 - Create a change that reverts a merged change
* [gerry review](gerry_review.md)	 - Send a full review: message, votes, drafts, reviewers
* [gerry reviewers](gerry_reviewers.md)	 - List reviewers and CCs, or suggest new ones
* [gerry saved](gerry_saved.md)	 - Name Gerrit queries you run often
* [gerry search](gerry_search.md)	 - Search changes with a raw Gerrit query
* [gerry server](gerry_server.md)	 - Read the server's version, config and capabilities
* [gerry share](gerry_share.md)	 - Add reviewers or CCs to a change
* [gerry star](gerry_star.md)	 - Star a change, or unstar it with --off
* [gerry submit](gerry_submit.md)	 - Submit (merge) a change
* [gerry tag](gerry_tag.md)	 - List, show, create and delete tags
* [gerry team](gerry_team.md)	 - Show changes where you are a reviewer or CC'd
* [gerry topic](gerry_topic.md)	 - Show, set or clear a change's topic
* [gerry tree](gerry_tree.md)	 - Manage git worktrees for Gerrit changes
* [gerry trees](gerry_trees.md)	 - List all git worktrees
* [gerry unshare](gerry_unshare.md)	 - Remove reviewers or CCs from changes (defaults to you)
* [gerry update](gerry_update.md)	 - Update gerry from its source checkout
* [gerry version](gerry_version.md)	 - Print the version number of gerry
* [gerry vote](gerry_vote.md)	 - Vote on review labels for a change
* [gerry votes](gerry_votes.md)	 - Show every vote on a change, or delete one
* [gerry watch](gerry_watch.md)	 - Wait until a change is verified, merged, submittable, or changes at all
* [gerry wip](gerry_wip.md)	 - Mark a change work in progress

