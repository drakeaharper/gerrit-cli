# gerry command reference

Generated from the binary by `go run ./cmd/gendocs`; do not edit by hand.
`go test ./internal/cmd` fails when these pages are out of date.

| Command | What it does |
|---|---|
| [`gerry abandon`](gerry_abandon.md) | Abandon a change |
| [`gerry account`](gerry_account.md) | Read accounts: yours by default |
| [`gerry account capabilities`](gerry_account_capabilities.md) | List an account's global capabilities |
| [`gerry account emails`](gerry_account_emails.md) | List an account's email addresses |
| [`gerry account groups`](gerry_account_groups.md) | List the groups an account is in |
| [`gerry account prefs`](gerry_account_prefs.md) | Show an account's preferences |
| [`gerry account query`](gerry_account_query.md) | Search accounts |
| [`gerry account show`](gerry_account_show.md) | Show an account (yours by default) |
| [`gerry account ssh-keys`](gerry_account_ssh-keys.md) | List an account's SSH public keys |
| [`gerry account watched`](gerry_account_watched.md) | List the projects an account watches |
| [`gerry analyze`](gerry_analyze.md) | Analyze merged changes across repositories |
| [`gerry api`](gerry_api.md) | Send any REST request to Gerrit (raw escape hatch) |
| [`gerry attention`](gerry_attention.md) | Show or change who a change is waiting on |
| [`gerry attention add`](gerry_attention_add.md) | Add people to the attention set |
| [`gerry attention remove`](gerry_attention_remove.md) | Remove people from the attention set |
| [`gerry auth`](gerry_auth.md) | Show, store, or move the Gerrit HTTP credential |
| [`gerry auth login`](gerry_auth_login.md) | Store a new HTTP credential |
| [`gerry auth logout`](gerry_auth_logout.md) | Remove the stored credential from the keychain and config file |
| [`gerry auth migrate`](gerry_auth_migrate.md) | Move a plaintext config-file password into the keychain or ~/.netrc |
| [`gerry auth status`](gerry_auth_status.md) | Show which source supplies the credential |
| [`gerry blame`](gerry_blame.md) | Show which commits last touched each line range of a file |
| [`gerry branch`](gerry_branch.md) | List, show, create and delete branches |
| [`gerry branch create`](gerry_branch_create.md) | Create a branch |
| [`gerry branch delete`](gerry_branch_delete.md) | Delete a branch |
| [`gerry branch list`](gerry_branch_list.md) | List branches |
| [`gerry branch show`](gerry_branch_show.md) | Show a branch |
| [`gerry call`](gerry_call.md) | Call a documented Gerrit endpoint by registry ID |
| [`gerry cat`](gerry_cat.md) | Print a file as it is in a patch set |
| [`gerry change`](gerry_change.md) | Less common change operations: create, move, delete, inspect |
| [`gerry change actions`](gerry_change_actions.md) | List what you can do to a patch set (submit, rebase, ...) |
| [`gerry change check`](gerry_change_check.md) | Run Gerrit's consistency check on a change |
| [`gerry change cherry-pick`](gerry_change_cherry-pick.md) | Cherry-pick a patch set onto another branch, on the server |
| [`gerry change commit`](gerry_change_commit.md) | Show a patch set's commit: parents, author, message |
| [`gerry change create`](gerry_change_create.md) | Create an empty change on a branch |
| [`gerry change delete`](gerry_change_delete.md) | Delete a change for good (new or abandoned changes only) |
| [`gerry change description`](gerry_change_description.md) | Show or set a patch set's description |
| [`gerry change included-in`](gerry_change_included-in.md) | List the branches and tags a merged change is in |
| [`gerry change mergeable`](gerry_change_mergeable.md) | Check whether a patch set merges cleanly |
| [`gerry change message`](gerry_change_message.md) | Replace the commit message (creates a new patch set) |
| [`gerry change move`](gerry_change_move.md) | Move a change to another branch |
| [`gerry change private`](gerry_change_private.md) | Mark a change private, or public again with --off |
| [`gerry change pure-revert`](gerry_change_pure-revert.md) | Check whether a change is a pure revert of its target |
| [`gerry change submitted-together`](gerry_change_submitted-together.md) | List the changes that would be submitted with this one |
| [`gerry cherry`](gerry_cherry.md) | Cherry-pick a change |
| [`gerry comment`](gerry_comment.md) | Post a change-level comment (no vote) |
| [`gerry comments`](gerry_comments.md) | View and manage comments on a change |
| [`gerry comments add`](gerry_comments_add.md) | Add a new inline comment on a file |
| [`gerry comments mine`](gerry_comments_mine.md) | Crawl every comment you left across many changes |
| [`gerry comments reply`](gerry_comments_reply.md) | Reply to an inline comment thread |
| [`gerry comments resolve`](gerry_comments_resolve.md) | Mark a comment thread as resolved |
| [`gerry comments unresolve`](gerry_comments_unresolve.md) | Mark a comment thread as unresolved |
| [`gerry completion`](gerry_completion.md) | Generate the autocompletion script for the specified shell |
| [`gerry completion bash`](gerry_completion_bash.md) | Generate the autocompletion script for bash |
| [`gerry completion fish`](gerry_completion_fish.md) | Generate the autocompletion script for fish |
| [`gerry completion powershell`](gerry_completion_powershell.md) | Generate the autocompletion script for powershell |
| [`gerry completion zsh`](gerry_completion_zsh.md) | Generate the autocompletion script for zsh |
| [`gerry details`](gerry_details.md) | Show change details |
| [`gerry diff`](gerry_diff.md) | Show a patch set's diff |
| [`gerry docs`](gerry_docs.md) | Search the server's documentation |
| [`gerry docs search`](gerry_docs_search.md) | Search the server's documentation |
| [`gerry drafts`](gerry_drafts.md) | List, add, edit, delete and publish your draft comments |
| [`gerry drafts add`](gerry_drafts_add.md) | Save a draft comment without publishing it |
| [`gerry drafts delete`](gerry_drafts_delete.md) | Delete drafts |
| [`gerry drafts edit`](gerry_drafts_edit.md) | Change a draft's message |
| [`gerry drafts publish`](gerry_drafts_publish.md) | Publish every draft on the change, on all patch sets |
| [`gerry edit`](gerry_edit.md) | Change files on a change from the server, without a local checkout |
| [`gerry edit cat`](gerry_edit_cat.md) | Print a file as it is in the pending edit |
| [`gerry edit discard`](gerry_edit_discard.md) | Throw away the pending edit |
| [`gerry edit message`](gerry_edit_message.md) | Change the commit message in the pending edit |
| [`gerry edit mv`](gerry_edit_mv.md) | Rename a file in the pending edit |
| [`gerry edit publish`](gerry_edit_publish.md) | Publish the pending edit as a new patch set |
| [`gerry edit put`](gerry_edit_put.md) | Replace or add a file in the pending edit |
| [`gerry edit rebase`](gerry_edit_rebase.md) | Rebase the pending edit onto the latest patch set |
| [`gerry edit restore`](gerry_edit_restore.md) | Undo the edit's changes to a file |
| [`gerry edit rm`](gerry_edit_rm.md) | Delete a file in the pending edit |
| [`gerry edit show`](gerry_edit_show.md) | Show the pending edit and the files it changes |
| [`gerry endpoints`](gerry_endpoints.md) | List every Gerrit REST endpoint gerry can call |
| [`gerry failures`](gerry_failures.md) | Get the most recent build failure link |
| [`gerry fetch`](gerry_fetch.md) | Fetch a change |
| [`gerry files`](gerry_files.md) | List the files a patch set changes |
| [`gerry group`](gerry_group.md) | Read groups and their members |
| [`gerry group list`](gerry_group_list.md) | List groups you can see |
| [`gerry group members`](gerry_group_members.md) | List a group's members |
| [`gerry group show`](gerry_group_show.md) | Show a group with its members and subgroups |
| [`gerry group subgroups`](gerry_group_subgroups.md) | List a group's subgroups |
| [`gerry hashtags`](gerry_hashtags.md) | Show, add or remove a change's hashtags |
| [`gerry init`](gerry_init.md) | Initialize gerry configuration |
| [`gerry list`](gerry_list.md) | List changes |
| [`gerry mcp`](gerry_mcp.md) | Run an MCP server on stdio so AI agents can use Gerrit |
| [`gerry messages`](gerry_messages.md) | Show a change's message history |
| [`gerry patch`](gerry_patch.md) | Print a patch set as a git-format patch |
| [`gerry plugin`](gerry_plugin.md) | List installed plugins (needs admin on most servers) |
| [`gerry plugin list`](gerry_plugin_list.md) | List installed plugins |
| [`gerry project`](gerry_project.md) | Read projects: list, config, access, labels, files |
| [`gerry project access`](gerry_project_access.md) | Show a project's access rights |
| [`gerry project cat`](gerry_project_cat.md) | Print a file from a commit in a project |
| [`gerry project check-access`](gerry_project_check-access.md) | Check whether an account can use a ref or permission |
| [`gerry project children`](gerry_project_children.md) | List a project's child projects |
| [`gerry project commit`](gerry_project_commit.md) | Show a commit in a project |
| [`gerry project config`](gerry_project_config.md) | Show a project's configuration |
| [`gerry project dashboards`](gerry_project_dashboards.md) | List a project's dashboards |
| [`gerry project labels`](gerry_project_labels.md) | List the review labels a project defines |
| [`gerry project list`](gerry_project_list.md) | List projects you can see |
| [`gerry project show`](gerry_project_show.md) | Show a project |
| [`gerry ready`](gerry_ready.md) | Mark a work-in-progress change ready for review |
| [`gerry rebase`](gerry_rebase.md) | Rebase a change onto a new base |
| [`gerry related`](gerry_related.md) | List the changes this one depends on or that depend on it |
| [`gerry restore`](gerry_restore.md) | Restore an abandoned change |
| [`gerry retrigger`](gerry_retrigger.md) | Retrigger Canvas LMS build for a change |
| [`gerry revert`](gerry_revert.md) | Create a change that reverts a merged change |
| [`gerry review`](gerry_review.md) | Send a full review: message, votes, drafts, reviewers |
| [`gerry reviewers`](gerry_reviewers.md) | List reviewers and CCs, or suggest new ones |
| [`gerry reviewers suggest`](gerry_reviewers_suggest.md) | Suggest people or groups to review a change |
| [`gerry saved`](gerry_saved.md) | Name Gerrit queries you run often |
| [`gerry saved add`](gerry_saved_add.md) | Save a query under a name (replaces one with the same name) |
| [`gerry saved rm`](gerry_saved_rm.md) | Forget a saved query |
| [`gerry search`](gerry_search.md) | Search changes with a raw Gerrit query |
| [`gerry server`](gerry_server.md) | Read the server's version, config and capabilities |
| [`gerry server capabilities`](gerry_server_capabilities.md) | List the global capabilities the server defines |
| [`gerry server info`](gerry_server_info.md) | Show the server's public configuration |
| [`gerry server version`](gerry_server_version.md) | Show the Gerrit version |
| [`gerry share`](gerry_share.md) | Add reviewers or CCs to a change |
| [`gerry star`](gerry_star.md) | Star a change, or unstar it with --off |
| [`gerry submit`](gerry_submit.md) | Submit (merge) a change |
| [`gerry tag`](gerry_tag.md) | List, show, create and delete tags |
| [`gerry tag create`](gerry_tag_create.md) | Create a tag |
| [`gerry tag delete`](gerry_tag_delete.md) | Delete a tag |
| [`gerry tag list`](gerry_tag_list.md) | List tags |
| [`gerry tag show`](gerry_tag_show.md) | Show a tag |
| [`gerry team`](gerry_team.md) | Show changes where you are a reviewer or CC'd |
| [`gerry topic`](gerry_topic.md) | Show, set or clear a change's topic |
| [`gerry tree`](gerry_tree.md) | Manage git worktrees for Gerrit changes |
| [`gerry tree cleanup`](gerry_tree_cleanup.md) | Remove worktrees |
| [`gerry tree rebase`](gerry_tree_rebase.md) | Rebase current worktree |
| [`gerry tree setup`](gerry_tree_setup.md) | Create a worktree for a Gerrit change or new work |
| [`gerry trees`](gerry_trees.md) | List all git worktrees |
| [`gerry unshare`](gerry_unshare.md) | Remove reviewers or CCs from changes (defaults to you) |
| [`gerry update`](gerry_update.md) | Update gerry from its source checkout |
| [`gerry version`](gerry_version.md) | Print the version number of gerry |
| [`gerry vote`](gerry_vote.md) | Vote on review labels for a change |
| [`gerry votes`](gerry_votes.md) | Show every vote on a change, or delete one |
| [`gerry votes delete`](gerry_votes_delete.md) | Delete a vote (your own by default) |
| [`gerry watch`](gerry_watch.md) | Wait until a change is verified, merged, submittable, or changes at all |
| [`gerry wip`](gerry_wip.md) | Mark a change work in progress |
