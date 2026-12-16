package cmd

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

type draftComment struct {
	ID         string `json:"id"`
	Path       string `json:"path"`
	PatchSet   int    `json:"patch_set"`
	Line       int    `json:"line"`
	Message    string `json:"message"`
	InReplyTo  string `json:"in_reply_to"`
	Unresolved *bool  `json:"unresolved"`
	Updated    string `json:"updated"`
}

func listDrafts(s *session, change string) ([]draftComment, []byte, error) {
	body, err := getRaw(s, gerrit.Path("changes", change, "drafts"), nil)
	if err != nil {
		return nil, nil, err
	}
	var byFile map[string][]draftComment
	if err := json.Unmarshal(body, &byFile); err != nil {
		return nil, nil, apperr.Wrap(apperr.KindOther, err, "decode drafts")
	}
	var out []draftComment
	for file, list := range byFile {
		for _, d := range list {
			d.Path = file
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Line < out[j].Line
	})
	return out, body, nil
}

func findDraft(s *session, change, id string) (draftComment, error) {
	drafts, _, err := listDrafts(s, change)
	if err != nil {
		return draftComment{}, err
	}
	for _, d := range drafts {
		if d.ID == id {
			return d, nil
		}
	}
	return draftComment{}, apperr.New(apperr.KindNotFound, "no draft %s on change %s; run 'gerry drafts %s' to list them", id, change, change)
}

var draftsCmd = &cobra.Command{
	Use:   "drafts <change>",
	Short: "List, add, edit, delete and publish your draft comments",
	Long: `With only a change, lists your unpublished draft comments on it.
Drafts are visible only to you until you publish them.`,
	Example: `  gerry drafts 12345
  gerry drafts add 12345 -f src/app.ts -l 10 -m "Is this needed?"
  gerry drafts edit 12345 <draft-id> -m "Reworded"
  gerry drafts delete 12345 --all
  gerry drafts publish 12345 -m "Second pass done"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		drafts, body, err := listDrafts(s, change)
		if err != nil {
			return err
		}
		if jsonOutput {
			return printRawJSON(body)
		}
		if len(drafts) == 0 {
			fmt.Fprintln(stdout, "No drafts")
			return nil
		}
		for _, d := range drafts {
			where := d.Path
			if d.Line > 0 {
				where += ":" + strconv.Itoa(d.Line)
			}
			fmt.Fprintf(stdout, "%s %s %s\n  %s\n", utils.BoldWhite(where), utils.Dim(fmt.Sprintf("PS%d", d.PatchSet)), utils.Dim(d.ID), d.Message)
		}
		return nil
	},
}

var draftsAddCmd = &cobra.Command{
	Use:   "add <change>",
	Short: "Save a draft comment without publishing it",
	Example: `  gerry drafts add 12345 -f src/app.ts -l 10 -m "Is this needed?"
  gerry drafts add 12345 -f src/app.ts -m "File-level note" --resolved`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		file, _ := cmd.Flags().GetString("file")
		msg, _ := cmd.Flags().GetString("message")
		if file == "" || msg == "" {
			return apperr.Usage("--file and --message are required")
		}
		path, err := revisionPath(cmd, change, "drafts")
		if err != nil {
			return err
		}
		line, _ := cmd.Flags().GetInt("line")
		replyTo, _ := cmd.Flags().GetString("reply-to")
		resolved, _ := cmd.Flags().GetBool("resolved")
		unresolved := !resolved
		in := gerrit.CommentInput{Path: file, Line: line, Message: msg, InReplyTo: replyTo, Unresolved: &unresolved}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		var out map[string]any
		if err := s.client.Put(s.ctx, path, in, &out); err != nil {
			return err
		}
		return done(out, "Saved draft on %s (publish with 'gerry drafts publish %s')", file, change)
	},
}

var draftsEditCmd = &cobra.Command{
	Use:     "edit <change> <draft-id>",
	Short:   "Change a draft's message",
	Example: `  gerry drafts edit 12345 <draft-id> -m "Reworded"`,
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		msg, _ := cmd.Flags().GetString("message")
		if msg == "" {
			return apperr.Usage("--message is required")
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		d, err := findDraft(s, change, args[1])
		if err != nil {
			return err
		}
		in := gerrit.CommentInput{ID: d.ID, Path: d.Path, Line: d.Line, InReplyTo: d.InReplyTo, Message: msg, Unresolved: d.Unresolved}
		if cmd.Flags().Changed("resolved") {
			resolved, _ := cmd.Flags().GetBool("resolved")
			unresolved := !resolved
			in.Unresolved = &unresolved
		}
		var out map[string]any
		path := gerrit.Path("changes", change, "revisions", strconv.Itoa(d.PatchSet), "drafts", d.ID)
		if err := s.client.Put(s.ctx, path, in, &out); err != nil {
			return err
		}
		return done(out, "Updated draft %s", d.ID)
	},
}

var draftsDeleteCmd = &cobra.Command{
	Use:   "delete <change> [draft-id...]",
	Short: "Delete drafts",
	Example: `  gerry drafts delete 12345 <draft-id>
  gerry drafts delete 12345 --all`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		all, _ := cmd.Flags().GetBool("all")
		if all == (len(args) > 1) {
			return apperr.Usage("give draft IDs or --all, not both")
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		drafts, _, err := listDrafts(s, change)
		if err != nil {
			return err
		}
		want := map[string]bool{}
		for _, id := range args[1:] {
			want[id] = true
		}
		var targets []draftComment
		for _, d := range drafts {
			if all || want[d.ID] {
				targets = append(targets, d)
				delete(want, d.ID)
			}
		}
		for _, id := range args[1:] {
			if want[id] {
				return apperr.New(apperr.KindNotFound, "no draft %s on change %s", id, change)
			}
		}
		deleted := []string{}
		for _, d := range targets {
			if err := s.client.Delete(s.ctx, gerrit.Path("changes", change, "revisions", strconv.Itoa(d.PatchSet), "drafts", d.ID)); err != nil {
				return err
			}
			deleted = append(deleted, d.ID)
		}
		return done(map[string]any{"deleted": deleted}, "Deleted %d draft(s)", len(deleted))
	},
}

var draftsPublishCmd = &cobra.Command{
	Use:   "publish <change>",
	Short: "Publish every draft on the change, on all patch sets",
	Example: `  gerry drafts publish 12345
  gerry drafts publish 12345 -m "Second pass done"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		msg, _ := cmd.Flags().GetString("message")
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		in := gerrit.ReviewInput{Message: msg, Drafts: "PUBLISH_ALL_REVISIONS"}
		var out map[string]any
		if err := s.client.Post(s.ctx, gerrit.Path("changes", change, "revisions", "current", "review"), in, &out); err != nil {
			return err
		}
		return done(out, "Published drafts on %s", change)
	},
}

func init() {
	addPatchSetFlag(draftsAddCmd)
	f := draftsAddCmd.Flags()
	f.StringP("file", "f", "", "file path the draft is on")
	f.IntP("line", "l", 0, "line number (omit for a file-level draft)")
	f.StringP("message", "m", "", "draft text")
	f.String("reply-to", "", "comment ID this draft replies to")
	f.Bool("resolved", false, "mark the thread resolved when published")
	draftsEditCmd.Flags().StringP("message", "m", "", "new draft text")
	draftsEditCmd.Flags().Bool("resolved", false, "mark the thread resolved when published")
	draftsDeleteCmd.Flags().Bool("all", false, "delete every draft you have on the change")
	draftsPublishCmd.Flags().StringP("message", "m", "", "change-level message to post with the drafts")
	draftsCmd.AddCommand(draftsAddCmd, draftsEditCmd, draftsDeleteCmd, draftsPublishCmd)
	rootCmd.AddCommand(draftsCmd)
}
