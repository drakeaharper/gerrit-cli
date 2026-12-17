package cmd

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

var notifyValues = []string{"NONE", "OWNER", "OWNER_REVIEWERS", "ALL"}

func notifyFlag(cmd *cobra.Command) (string, error) {
	n, _ := cmd.Flags().GetString("notify")
	if n == "" {
		return "", nil
	}
	n = strings.ToUpper(n)
	for _, v := range notifyValues {
		if n == v {
			return n, nil
		}
	}
	return "", apperr.Usage("--notify must be one of %s", strings.Join(notifyValues, ", "))
}

var reviewCmd = &cobra.Command{
	Use:   "review <change>",
	Short: "Send a full review: message, votes, drafts, reviewers",
	Long: `Send one review, as the Reply button in Gerrit's web UI does. Your
drafts on every patch set are published unless --keep-drafts is set.

--input takes a ReviewInput JSON object (a file, or - for stdin) for anything
the flags do not cover, such as inline comments. Flags given alongside it
override its fields.`,
	Example: `  gerry review 12345 -m "Looks good" -l Code-Review=+1
  gerry review 12345 -l Verified=-1 -m "Fails on Safari" --notify OWNER
  gerry review 12345 -r alice --cc team-ui --ready
  gerry review 12345 --input review.json --dry-run`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		path, err := revisionPath(cmd, change, "review")
		if err != nil {
			return err
		}
		in := gerrit.ReviewInput{}
		if file, _ := cmd.Flags().GetString("input"); file != "" {
			data, err := readInput(file)
			if err != nil {
				return err
			}
			if err := json.Unmarshal(data, &in); err != nil {
				return apperr.Usage("--input is not a ReviewInput JSON object: %v", err)
			}
		}
		f := cmd.Flags()
		if f.Changed("message") {
			in.Message, _ = f.GetString("message")
		}
		raw, _ := f.GetStringArray("label")
		if len(raw) > 0 {
			if in.Labels == nil {
				in.Labels = map[string]int{}
			}
			if err := parseLabels(raw, in.Labels); err != nil {
				return err
			}
		}
		if keep, _ := f.GetBool("keep-drafts"); keep {
			in.Drafts = "KEEP"
		} else if in.Drafts == "" {
			in.Drafts = "PUBLISH_ALL_REVISIONS"
		}
		if n, err := notifyFlag(cmd); err != nil {
			return err
		} else if n != "" {
			in.Notify = n
		}
		if tag, _ := f.GetString("tag"); tag != "" {
			in.Tag = tag
		}
		reviewers, _ := f.GetStringArray("reviewer")
		for _, r := range reviewers {
			in.Reviewers = append(in.Reviewers, gerrit.ReviewerInput{Reviewer: r})
		}
		ccs, _ := f.GetStringArray("cc")
		for _, r := range ccs {
			in.Reviewers = append(in.Reviewers, gerrit.ReviewerInput{Reviewer: r, State: "CC"})
		}
		ready, _ := f.GetBool("ready")
		wip, _ := f.GetBool("wip")
		if ready && wip {
			return apperr.Usage("--ready and --wip cannot be used together")
		}
		in.Ready = in.Ready || ready
		in.WorkInProgress = in.WorkInProgress || wip

		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		var out map[string]any
		if err := s.client.Post(s.ctx, path, in, &out); err != nil {
			return err
		}
		return done(out, "Review sent on %s%s", change, describeLabels(in.Labels))
	},
}

func describeLabels(labels map[string]int) string {
	if len(labels) == 0 {
		return ""
	}
	names := make([]string, 0, len(labels))
	for n := range labels {
		names = append(names, n)
	}
	sort.Strings(names)
	parts := make([]string, len(names))
	for i, n := range names {
		parts[i] = n + formatVote(labels[n])
	}
	return ": " + strings.Join(parts, ", ")
}

type actionChange struct {
	Number  int    `json:"_number"`
	Status  string `json:"status"`
	Subject string `json:"subject"`
	Project string `json:"project"`
}

// changeAction builds the abandon/restore/wip/ready style commands: a POST to
// changes/{id}/<endpoint> with an optional message.
func changeAction(use, endpoint, short, verb string, examples ...string) *cobra.Command {
	c := &cobra.Command{
		Use:     use + " <change>",
		Short:   short,
		Example: "  " + strings.Join(examples, "\n  "),
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			change, err := changeArg(args[0])
			if err != nil {
				return err
			}
			in := map[string]any{}
			if m, _ := cmd.Flags().GetString("message"); m != "" {
				in["message"] = m
			}
			if n, err := notifyFlag(cmd); err != nil {
				return err
			} else if n != "" {
				in["notify"] = n
			}
			s, err := newSession(cmd)
			if err != nil {
				return err
			}
			var out json.RawMessage
			if err := s.client.Post(s.ctx, gerrit.Path("changes", change, endpoint), in, &out); err != nil {
				return err
			}
			result := any(map[string]any{"change": change})
			var info actionChange
			if len(out) > 0 && json.Unmarshal(out, &info) == nil && info.Number != 0 {
				result = out
			}
			return done(result, "%s %s", verb, change)
		},
	}
	c.Flags().StringP("message", "m", "", "message to add to the change")
	c.Flags().String("notify", "", "who to email: NONE, OWNER, OWNER_REVIEWERS or ALL")
	return c
}

var (
	abandonCmd = changeAction("abandon", "abandon", "Abandon a change", "Abandoned",
		`gerry abandon 12345 -m "Replaced by 12399"`)
	restoreCmd = changeAction("restore", "restore", "Restore an abandoned change", "Restored",
		"gerry restore 12345")
	wipCmd = changeAction("wip", "wip", "Mark a change work in progress", "Marked work in progress:",
		`gerry wip 12345 -m "Reworking after feedback"`)
	readyCmd = changeAction("ready", "ready", "Mark a work-in-progress change ready for review", "Marked ready for review:",
		"gerry ready 12345")
)

var submitCmd = &cobra.Command{
	Use:   "submit <change>",
	Short: "Submit (merge) a change",
	Long: `Submit a change. Gerrit refuses unless every submit requirement is met;
'gerry details <change>' shows which are not.`,
	Example: `  gerry submit 12345
  gerry submit 12345 --dry-run`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		in := map[string]any{}
		if n, err := notifyFlag(cmd); err != nil {
			return err
		} else if n != "" {
			in["notify"] = n
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		var out json.RawMessage
		if err := s.client.Post(s.ctx, gerrit.Path("changes", change, "submit"), in, &out); err != nil {
			return err
		}
		var info actionChange
		_ = json.Unmarshal(out, &info)
		return done(out, "Submitted %s (%s)", change, info.Status)
	},
}

var revertCmd = &cobra.Command{
	Use:   "revert <change>",
	Short: "Create a change that reverts a merged change",
	Example: `  gerry revert 12345
  gerry revert 12345 -m "Revert: breaks login" --topic hotfix`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		in := map[string]any{}
		if m, _ := cmd.Flags().GetString("message"); m != "" {
			in["message"] = m
		}
		if t, _ := cmd.Flags().GetString("topic"); t != "" {
			in["topic"] = t
		}
		if wip, _ := cmd.Flags().GetBool("wip"); wip {
			in["work_in_progress"] = true
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		var out json.RawMessage
		if err := s.client.Post(s.ctx, gerrit.Path("changes", change, "revert"), in, &out); err != nil {
			return err
		}
		var info actionChange
		_ = json.Unmarshal(out, &info)
		link := ""
		if info.Number != 0 {
			link = fmt.Sprintf(": %d %s\n  %s", info.Number, info.Subject, changeURL(s.cfg, gerrit.Change{Project: info.Project, Number: info.Number}))
		}
		return done(out, "Created revert of %s%s", change, link)
	},
}

var topicCmd = &cobra.Command{
	Use:   "topic <change> [topic]",
	Short: "Show, set or clear a change's topic",
	Example: `  gerry topic 12345
  gerry topic 12345 widgets
  gerry topic 12345 --clear`,
	Args: cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		clear, _ := cmd.Flags().GetBool("clear")
		if clear && len(args) == 2 {
			return apperr.Usage("give a topic or --clear, not both")
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		path := gerrit.Path("changes", change, "topic")
		switch {
		case clear:
			if err := s.client.Delete(s.ctx, path); err != nil {
				return err
			}
			return done(map[string]string{"topic": ""}, "Cleared the topic of %s", change)
		case len(args) == 2:
			var topic string
			if err := s.client.Put(s.ctx, path, map[string]string{"topic": args[1]}, &topic); err != nil {
				return err
			}
			return done(map[string]string{"topic": args[1]}, "Set the topic of %s to %s", change, args[1])
		}
		var topic string
		if err := s.client.Get(s.ctx, path, nil, &topic); err != nil {
			return err
		}
		if jsonOutput {
			return printJSON(map[string]string{"topic": topic})
		}
		if topic == "" {
			fmt.Fprintln(stdout, utils.Dim("(no topic)"))
			return nil
		}
		fmt.Fprintln(stdout, topic)
		return nil
	},
}

var hashtagsCmd = &cobra.Command{
	Use:   "hashtags <change>",
	Short: "Show, add or remove a change's hashtags",
	Example: `  gerry hashtags 12345
  gerry hashtags 12345 --add needs-qa --remove draft`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		add, _ := cmd.Flags().GetStringSlice("add")
		remove, _ := cmd.Flags().GetStringSlice("remove")
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		path := gerrit.Path("changes", change, "hashtags")
		tags := []string{}
		if len(add) == 0 && len(remove) == 0 {
			if err := s.client.Get(s.ctx, path, nil, &tags); err != nil {
				return err
			}
			if jsonOutput {
				return printJSON(map[string][]string{"hashtags": tags})
			}
			if len(tags) == 0 {
				fmt.Fprintln(stdout, utils.Dim("(no hashtags)"))
			}
			for _, t := range tags {
				fmt.Fprintln(stdout, t)
			}
			return nil
		}
		in := map[string][]string{}
		if len(add) > 0 {
			in["add"] = add
		}
		if len(remove) > 0 {
			in["remove"] = remove
		}
		if err := s.client.Post(s.ctx, path, in, &tags); err != nil {
			return err
		}
		return done(map[string][]string{"hashtags": tags}, "Hashtags on %s: %s", change, strings.Join(tags, ", "))
	},
}

func init() {
	addPatchSetFlag(reviewCmd)
	f := reviewCmd.Flags()
	f.StringP("message", "m", "", "change-level message")
	f.StringArrayP("label", "l", nil, "vote NAME=VALUE, such as Code-Review=+1 (repeatable)")
	f.StringArrayP("reviewer", "r", nil, "add a reviewer (repeatable)")
	f.StringArray("cc", nil, "add a CC (repeatable)")
	f.Bool("keep-drafts", false, "leave your drafts unpublished")
	f.Bool("ready", false, "mark the change ready for review")
	f.Bool("wip", false, "mark the change work in progress")
	f.String("tag", "", "tag for the review, such as autogenerated:ci")
	f.String("notify", "", "who to email: NONE, OWNER, OWNER_REVIEWERS or ALL")
	f.String("input", "", "ReviewInput JSON file, or - for stdin")
	submitCmd.Flags().String("notify", "", "who to email: NONE, OWNER, OWNER_REVIEWERS or ALL")
	revertCmd.Flags().StringP("message", "m", "", "commit message for the revert")
	revertCmd.Flags().String("topic", "", "topic for the revert change")
	revertCmd.Flags().Bool("wip", false, "create the revert as work in progress")
	topicCmd.Flags().Bool("clear", false, "remove the topic")
	hashtagsCmd.Flags().StringSlice("add", nil, "hashtags to add (comma-separated or repeated)")
	hashtagsCmd.Flags().StringSlice("remove", nil, "hashtags to remove (comma-separated or repeated)")
	rootCmd.AddCommand(reviewCmd, submitCmd, abandonCmd, restoreCmd, revertCmd, wipCmd, readyCmd, topicCmd, hashtagsCmd)
}
