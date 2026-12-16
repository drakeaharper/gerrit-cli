package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

var changeCmd = &cobra.Command{
	Use:   "change",
	Short: "Less common change operations: create, move, delete, inspect",
	Example: `  gerry change create --project demo/app --branch main --subject "Spike"
  gerry change move 12345 release-1.2
  gerry change included-in 12345
  gerry change mergeable 12345 --json`,
}

// changeGet builds a read-only subcommand that prints a Gerrit object as JSON,
// with an optional human summary.
func changeGet(use, short string, path func(cmd *cobra.Command, change string) (string, error), human func(body []byte) error) *cobra.Command {
	return &cobra.Command{
		Use:   use + " <change>",
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			change, err := changeArg(args[0])
			if err != nil {
				return err
			}
			p, err := path(cmd, change)
			if err != nil {
				return err
			}
			s, err := newSession(cmd)
			if err != nil {
				return err
			}
			body, err := getRaw(s, p, nil)
			if err != nil {
				return err
			}
			if jsonOutput || human == nil {
				if len(body) == 0 {
					return printJSON(map[string]any{})
				}
				return printRawJSON(body)
			}
			return human(body)
		},
	}
}

func changeSub(rest ...string) func(*cobra.Command, string) (string, error) {
	return func(_ *cobra.Command, change string) (string, error) {
		return gerrit.Path(append([]string{"changes", change}, rest...)...), nil
	}
}

func revisionSub(rest ...string) func(*cobra.Command, string) (string, error) {
	return func(cmd *cobra.Command, change string) (string, error) {
		return revisionPath(cmd, change, rest...)
	}
}

func printChangeList(body []byte) error {
	var list []actionChange
	if err := decodeInto(body, &list, "changes"); err != nil {
		var wrapped struct {
			Changes []actionChange `json:"changes"`
		}
		if json.Unmarshal(body, &wrapped) != nil {
			return err
		}
		list = wrapped.Changes
	}
	if len(list) == 0 {
		fmt.Fprintln(stdout, "None")
	}
	for _, c := range list {
		fmt.Fprintf(stdout, "%-7d %-8s %s\n", c.Number, c.Status, c.Subject)
	}
	return nil
}

var (
	changeIncludedInCmd = changeGet("included-in", "List the branches and tags a merged change is in", changeSub("in"), func(body []byte) error {
		var in struct {
			Branches []string            `json:"branches"`
			Tags     []string            `json:"tags"`
			External map[string][]string `json:"external"`
		}
		if err := decodeInto(body, &in, "included-in"); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "Branches: %s\nTags: %s\n", joinOrNone(in.Branches), joinOrNone(in.Tags))
		return nil
	})
	changeSubmittedTogetherCmd = changeGet("submitted-together", "List the changes that would be submitted with this one", changeSub("submitted_together"), printChangeList)
	changeMergeableCmd         = changeGet("mergeable", "Check whether a patch set merges cleanly", revisionSub("mergeable"), func(body []byte) error {
		var m struct {
			Mergeable     bool     `json:"mergeable"`
			SubmitType    string   `json:"submit_type"`
			Strategy      string   `json:"strategy"`
			ConflictFiles []string `json:"conflicts"`
		}
		if err := decodeInto(body, &m, "mergeable"); err != nil {
			return err
		}
		state := utils.Green("mergeable")
		if !m.Mergeable {
			state = utils.Red("has conflicts")
		}
		fmt.Fprintf(stdout, "%s (%s)\n", state, strings.ToLower(m.SubmitType))
		for _, f := range m.ConflictFiles {
			fmt.Fprintf(stdout, "  %s\n", f)
		}
		return nil
	})
	changeActionsCmd = changeGet("actions", "List what you can do to a patch set (submit, rebase, ...)", revisionSub("actions"), func(body []byte) error {
		var actions map[string]struct {
			Label   string `json:"label"`
			Title   string `json:"title"`
			Enabled bool   `json:"enabled"`
		}
		if err := decodeInto(body, &actions, "actions"); err != nil {
			return err
		}
		names := make([]string, 0, len(actions))
		for name := range actions {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			a := actions[name]
			state := utils.Green("enabled ")
			if !a.Enabled {
				state = utils.Dim("disabled")
			}
			fmt.Fprintf(stdout, "%s %-12s %s\n", state, name, a.Title)
		}
		return nil
	})
	changeCheckCmd      = changeGet("check", "Run Gerrit's consistency check on a change", changeSub("check"), nil)
	changeCommitCmd     = changeGet("commit", "Show a patch set's commit: parents, author, message", revisionSub("commit"), nil)
	changePureRevertCmd = changeGet("pure-revert", "Check whether a change is a pure revert of its target", changeSub("pure_revert"), func(body []byte) error {
		var p struct {
			IsPureRevert bool `json:"is_pure_revert"`
		}
		if err := decodeInto(body, &p, "pure revert"); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "pure revert: %t\n", p.IsPureRevert)
		return nil
	})
)

func joinOrNone(list []string) string {
	if len(list) == 0 {
		return utils.Dim("none")
	}
	return strings.Join(list, ", ")
}

var changeCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an empty change on a branch",
	Example: `  gerry change create --project demo/app --branch main --subject "Spike: try widgets"
  gerry change create --project demo/app --branch main --subject "Follow-up" --base-change 12345 --wip`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		in := map[string]any{}
		for _, key := range []string{"project", "branch", "subject"} {
			v, _ := f.GetString(key)
			if v == "" {
				return apperr.Usage("--%s is required", key)
			}
			in[key] = v
		}
		if v, _ := f.GetString("topic"); v != "" {
			in["topic"] = v
		}
		if v, _ := f.GetString("base-change"); v != "" {
			in["base_change"] = v
		}
		if wip, _ := f.GetBool("wip"); wip {
			in["work_in_progress"] = true
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		var out json.RawMessage
		if err := s.client.Post(s.ctx, "changes/", in, &out); err != nil {
			return err
		}
		var c actionChange
		_ = json.Unmarshal(out, &c)
		return done(out, "Created change %d: %s\n  %s", c.Number, c.Subject, changeURL(s.cfg, gerrit.Change{Project: c.Project, Number: c.Number}))
	},
}

var changeMoveCmd = &cobra.Command{
	Use:     "move <change> <branch>",
	Short:   "Move a change to another branch",
	Example: `  gerry change move 12345 release-1.2 -m "Belongs on the release branch"`,
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		in := map[string]any{"destination_branch": args[1]}
		if m, _ := cmd.Flags().GetString("message"); m != "" {
			in["message"] = m
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		var out json.RawMessage
		if err := s.client.Post(s.ctx, gerrit.Path("changes", change, "move"), in, &out); err != nil {
			return err
		}
		return done(out, "Moved %s to %s", change, args[1])
	},
}

var changeDeleteCmd = &cobra.Command{
	Use:   "delete <change>",
	Short: "Delete a change for good (new or abandoned changes only)",
	Long: `Delete a change for good. Gerrit allows this only for changes that are
new or abandoned, and only for their owner or an admin. Unlike abandon, it
cannot be undone. Without a terminal, --yes is required.`,
	Example: `  gerry change delete 12345 --yes`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		if err := confirm(cmd, fmt.Sprintf("Delete change %s for good?", change)); err != nil {
			return err
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		if err := s.client.Delete(s.ctx, gerrit.Path("changes", change)); err != nil {
			return err
		}
		return done(map[string]any{"change": change, "deleted": true}, "Deleted change %s", change)
	},
}

var changePrivateCmd = &cobra.Command{
	Use:   "private <change>",
	Short: "Mark a change private, or public again with --off",
	Example: `  gerry change private 12345
  gerry change private 12345 --off`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		off, _ := cmd.Flags().GetBool("off")
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		req := gerrit.Request{Method: "POST", Path: gerrit.Path("changes", change, "private"), Body: map[string]any{}}
		msg := "Marked %s private"
		if off {
			req = gerrit.Request{Method: "POST", Path: gerrit.Path("changes", change, "private.delete"), Body: map[string]any{}}
			msg = "Marked %s public"
		}
		if _, err := s.client.Do(s.ctx, req); err != nil {
			return err
		}
		return done(map[string]any{"change": change, "private": !off}, msg, change)
	},
}

var changeMessageCmd = &cobra.Command{
	Use:   "message <change>",
	Short: "Replace the commit message (creates a new patch set)",
	Long: `Replace the commit message of the current patch set. Gerrit creates a new
patch set. Keep the Change-Id footer; gerry adds it back if it is missing.`,
	Example: `  gerry change message 12345 -m "Better subject

Body text."
  gerry change message 12345 --from msg.txt`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		msg, _ := cmd.Flags().GetString("message")
		if from, _ := cmd.Flags().GetString("from"); from != "" {
			data, err := readInput(from)
			if err != nil {
				return err
			}
			msg = string(data)
		}
		if strings.TrimSpace(msg) == "" {
			return apperr.Usage("--message or --from is required")
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		if !strings.Contains(msg, "\nChange-Id: ") {
			var c struct {
				ChangeID string `json:"change_id"`
			}
			if err := s.client.Get(s.ctx, gerrit.Path("changes", change), nil, &c); err != nil {
				return err
			}
			msg = strings.TrimRight(msg, "\n") + "\n\nChange-Id: " + c.ChangeID + "\n"
		}
		if _, err := s.client.Do(s.ctx, gerrit.Request{Method: "PUT", Path: gerrit.Path("changes", change, "message"), Body: map[string]string{"message": msg}}); err != nil {
			return err
		}
		return done(map[string]any{"change": change}, "Updated the commit message of %s", change)
	},
}

var changeDescriptionCmd = &cobra.Command{
	Use:   "description <change> [text]",
	Short: "Show or set a patch set's description",
	Example: `  gerry change description 12345
  gerry change description 12345 "Addresses review comments" -p 4`,
	Args: cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		path, err := revisionPath(cmd, change, "description")
		if err != nil {
			return err
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		if len(args) == 2 {
			if _, err := s.client.Do(s.ctx, gerrit.Request{Method: "PUT", Path: path, Body: map[string]string{"description": args[1]}}); err != nil {
				return err
			}
			return done(map[string]string{"description": args[1]}, "Set the description on %s", change)
		}
		var desc string
		if err := s.client.Get(s.ctx, path, nil, &desc); err != nil {
			return err
		}
		if jsonOutput {
			return printJSON(map[string]string{"description": desc})
		}
		fmt.Fprintln(stdout, desc)
		return nil
	},
}

var changeCherryPickCmd = &cobra.Command{
	Use:   "cherry-pick <change> <branch>",
	Short: "Cherry-pick a patch set onto another branch, on the server",
	Long: `Create a new change on another branch from a patch set, without a local
checkout. For a local cherry-pick use 'gerry cherry'.`,
	Example: `  gerry change cherry-pick 12345 release-1.2
  gerry change cherry-pick 12345 release-1.2 -m "Backport widget fix" --allow-conflicts`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		path, err := revisionPath(cmd, change, "cherrypick")
		if err != nil {
			return err
		}
		in := map[string]any{"destination": args[1]}
		if m, _ := cmd.Flags().GetString("message"); m != "" {
			in["message"] = m
		}
		if ac, _ := cmd.Flags().GetBool("allow-conflicts"); ac {
			in["allow_conflicts"] = true
		}
		if t, _ := cmd.Flags().GetString("topic"); t != "" {
			in["topic"] = t
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		var out json.RawMessage
		if err := s.client.Post(s.ctx, path, in, &out); err != nil {
			return err
		}
		var c actionChange
		_ = json.Unmarshal(out, &c)
		return done(out, "Cherry-picked %s onto %s as %d\n  %s", change, args[1], c.Number, changeURL(s.cfg, gerrit.Change{Project: c.Project, Number: c.Number}))
	},
}

var blameCmd = &cobra.Command{
	Use:   "blame <change> <file>",
	Short: "Show which commits last touched each line range of a file",
	Example: `  gerry blame 12345 src/app.ts
  gerry blame 12345 src/app.ts --base   # blame the file before the change`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		path, err := revisionPath(cmd, change, "files", args[1], "blame")
		if err != nil {
			return err
		}
		q := url.Values{}
		if base, _ := cmd.Flags().GetBool("base"); base {
			q.Set("base", "t")
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		body, err := getRaw(s, path, q)
		if err != nil {
			return err
		}
		if jsonOutput {
			return printRawJSON(body)
		}
		var blames []struct {
			Author    string `json:"author"`
			ID        string `json:"id"`
			Time      int64  `json:"time"`
			CommitMsg string `json:"commit_msg"`
			Ranges    []struct {
				Start int `json:"start"`
				End   int `json:"end"`
			} `json:"ranges"`
		}
		if err := decodeInto(body, &blames, "blame"); err != nil {
			return err
		}
		type row struct {
			start, end   int
			id, who, msg string
		}
		var rows []row
		for _, b := range blames {
			subject, _, _ := strings.Cut(b.CommitMsg, "\n")
			for _, r := range b.Ranges {
				rows = append(rows, row{r.Start, r.End, shortSHA(b.ID), b.Author, subject})
			}
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i].start < rows[j].start })
		for _, r := range rows {
			fmt.Fprintf(stdout, "%5d-%-5d %s %-20s %s\n", r.start, r.end, utils.Yellow(fmt.Sprintf("%-8s", r.id)), utils.TruncateString(r.who, 20), r.msg)
		}
		return nil
	},
}

func shortSHA(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

var starCmd = &cobra.Command{
	Use:   "star <change>",
	Short: "Star a change, or unstar it with --off",
	Long:  `Starred changes show up in 'gerry search is:starred'.`,
	Example: `  gerry star 12345
  gerry star 12345 --off`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		off, _ := cmd.Flags().GetBool("off")
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		path := gerrit.Path("accounts", "self", "starred.changes", change)
		method, msg := "PUT", "Starred %s"
		if off {
			method, msg = "DELETE", "Unstarred %s"
		}
		if _, err := s.client.Do(s.ctx, gerrit.Request{Method: method, Path: path}); err != nil {
			return err
		}
		return done(map[string]any{"change": change, "starred": !off}, msg, change)
	},
}

func init() {
	for _, c := range []*cobra.Command{changeMergeableCmd, changeActionsCmd, changeCommitCmd, changeDescriptionCmd, changeCherryPickCmd, blameCmd} {
		addPatchSetFlag(c)
	}
	cf := changeCreateCmd.Flags()
	cf.String("project", "", "project to create the change in")
	cf.String("branch", "", "target branch")
	cf.String("subject", "", "commit subject")
	cf.String("topic", "", "topic")
	cf.String("base-change", "", "base the new change on this change")
	cf.Bool("wip", false, "create as work in progress")
	changeMoveCmd.Flags().StringP("message", "m", "", "message to add to the change")
	changeDeleteCmd.Flags().BoolP("yes", "y", false, "do not ask for confirmation")
	changePrivateCmd.Flags().Bool("off", false, "make the change public again")
	changeMessageCmd.Flags().StringP("message", "m", "", "the full new commit message")
	changeMessageCmd.Flags().String("from", "", "read the message from a file, or - for stdin")
	changeCherryPickCmd.Flags().StringP("message", "m", "", "commit message for the new change")
	changeCherryPickCmd.Flags().Bool("allow-conflicts", false, "create the change even with conflicts")
	changeCherryPickCmd.Flags().String("topic", "", "topic for the new change")
	blameCmd.Flags().Bool("base", false, "blame the file as it was before the change")
	starCmd.Flags().Bool("off", false, "remove the star")
	changeCmd.AddCommand(changeCreateCmd, changeMoveCmd, changeDeleteCmd, changePrivateCmd, changeMessageCmd, changeDescriptionCmd,
		changeIncludedInCmd, changeSubmittedTogetherCmd, changeMergeableCmd, changeActionsCmd, changeCheckCmd, changeCommitCmd,
		changePureRevertCmd, changeCherryPickCmd)
	rootCmd.AddCommand(changeCmd, blameCmd, starCmd)
}
