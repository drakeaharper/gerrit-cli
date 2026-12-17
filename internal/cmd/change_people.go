package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

func decodeInto(body []byte, out any, what string) error {
	if err := json.Unmarshal(body, out); err != nil {
		return apperr.Wrap(apperr.KindOther, err, "decode %s", what)
	}
	return nil
}

var attentionCmd = &cobra.Command{
	Use:   "attention <change>",
	Short: "Show or change who a change is waiting on",
	Long: `With only a change, lists its attention set: the people Gerrit thinks
need to act next.`,
	Example: `  gerry attention 12345
  gerry attention add 12345 alice --reason "Please take a look"
  gerry attention remove 12345 self`,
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
		body, err := getRaw(s, gerrit.Path("changes", change, "attention"), nil)
		if err != nil {
			return err
		}
		if jsonOutput {
			return printRawJSON(body)
		}
		var set []struct {
			Account    gerrit.Account `json:"account"`
			LastUpdate string         `json:"last_update"`
			Reason     string         `json:"reason"`
		}
		if err := decodeInto(body, &set, "attention set"); err != nil {
			return err
		}
		if len(set) == 0 {
			fmt.Fprintln(stdout, "Nobody is in the attention set")
			return nil
		}
		for _, a := range set {
			fmt.Fprintf(stdout, "%s %s\n  %s\n", utils.BoldWhite(a.Account.DisplayName()), utils.Dim(utils.FormatTimeAgo(a.LastUpdate)), a.Reason)
		}
		return nil
	},
}

func attentionReason(cmd *cobra.Command) string {
	r, _ := cmd.Flags().GetString("reason")
	return r
}

var attentionAddCmd = &cobra.Command{
	Use:     "add <change> <account>...",
	Short:   "Add people to the attention set",
	Example: `  gerry attention add 12345 alice bob --reason "Ready for another look"`,
	Args:    cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		for _, who := range args[1:] {
			in := gerrit.AttentionSetInput{User: who, Reason: attentionReason(cmd)}
			if err := s.client.Post(s.ctx, gerrit.Path("changes", change, "attention"), in, nil); err != nil {
				return err
			}
		}
		return done(map[string]any{"added": args[1:]}, "Added %s to the attention set of %s", strings.Join(args[1:], ", "), change)
	},
}

var attentionRemoveCmd = &cobra.Command{
	Use:     "remove <change> <account>...",
	Short:   "Remove people from the attention set",
	Example: `  gerry attention remove 12345 self --reason "Reviewed"`,
	Args:    cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		for _, who := range args[1:] {
			in := gerrit.AttentionSetInput{Reason: attentionReason(cmd)}
			if err := s.client.Post(s.ctx, gerrit.Path("changes", change, "attention", who, "delete"), in, nil); err != nil {
				return err
			}
		}
		return done(map[string]any{"removed": args[1:]}, "Removed %s from the attention set of %s", strings.Join(args[1:], ", "), change)
	},
}

type reviewerInfo struct {
	gerrit.Account
	Approvals map[string]string `json:"approvals"`
}

var reviewersCmd = &cobra.Command{
	Use:   "reviewers <change>",
	Short: "List reviewers and CCs, or suggest new ones",
	Long: `With only a change, lists its reviewers with their current votes. Use
'gerry share' and 'gerry unshare' to add or remove them.`,
	Example: `  gerry reviewers 12345
  gerry reviewers suggest 12345 ali`,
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
		body, err := getRaw(s, gerrit.Path("changes", change, "reviewers")+"/", nil)
		if err != nil {
			return err
		}
		if jsonOutput {
			return printRawJSON(body)
		}
		var list []reviewerInfo
		if err := decodeInto(body, &list, "reviewers"); err != nil {
			return err
		}
		if len(list) == 0 {
			fmt.Fprintln(stdout, "No reviewers")
			return nil
		}
		for _, r := range list {
			labels := make([]string, 0, len(r.Approvals))
			for name, v := range r.Approvals {
				labels = append(labels, name+"="+strings.TrimSpace(v))
			}
			sort.Strings(labels)
			fmt.Fprintf(stdout, "%-28s %s\n", r.DisplayName(), strings.Join(labels, " "))
		}
		return nil
	},
}

var reviewersSuggestCmd = &cobra.Command{
	Use:     "suggest <change> [query]",
	Short:   "Suggest people or groups to review a change",
	Example: `  gerry reviewers suggest 12345 ali -n 5`,
	Args:    cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		q := url.Values{}
		if len(args) == 2 {
			q.Set("q", args[1])
		}
		if n, _ := cmd.Flags().GetInt("limit"); n > 0 {
			q.Set("n", strconv.Itoa(n))
		}
		if cc, _ := cmd.Flags().GetBool("cc"); cc {
			q.Set("reviewer-state", "CC")
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		body, err := getRaw(s, gerrit.Path("changes", change, "suggest_reviewers"), q)
		if err != nil {
			return err
		}
		if jsonOutput {
			return printRawJSON(body)
		}
		var list []struct {
			Account *gerrit.Account `json:"account"`
			Group   *struct {
				Name string `json:"name"`
			} `json:"group"`
		}
		if err := decodeInto(body, &list, "suggestions"); err != nil {
			return err
		}
		for _, sug := range list {
			switch {
			case sug.Account != nil:
				fmt.Fprintf(stdout, "%-28s %s\n", sug.Account.DisplayName(), utils.Dim(sug.Account.Email))
			case sug.Group != nil:
				fmt.Fprintf(stdout, "%-28s %s\n", sug.Group.Name, utils.Dim("group"))
			}
		}
		return nil
	},
}

var votesCmd = &cobra.Command{
	Use:   "votes <change>",
	Short: "Show every vote on a change, or delete one",
	Example: `  gerry votes 12345
  gerry votes delete 12345 Code-Review
  gerry votes delete 12345 Verified --account ci-bot`,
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
		var c struct {
			Labels map[string]struct {
				All []struct {
					gerrit.Account
					Value *int `json:"value"`
				} `json:"all"`
			} `json:"labels"`
		}
		var raw struct {
			Labels json.RawMessage `json:"labels"`
		}
		q := url.Values{"o": {"DETAILED_LABELS", "DETAILED_ACCOUNTS"}}
		body, err := getRaw(s, gerrit.Path("changes", change), q)
		if err != nil {
			return err
		}
		if jsonOutput {
			if err := decodeInto(body, &raw, "change"); err != nil {
				return err
			}
			if raw.Labels == nil {
				raw.Labels = json.RawMessage("{}")
			}
			return printRawJSON(raw.Labels)
		}
		if err := decodeInto(body, &c, "change"); err != nil {
			return err
		}
		names := make([]string, 0, len(c.Labels))
		for name := range c.Labels {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			var votes []string
			for _, v := range c.Labels[name].All {
				if v.Value == nil {
					continue
				}
				votes = append(votes, fmt.Sprintf("%s %s", utils.FormatScore(name, *v.Value), v.DisplayName()))
			}
			if len(votes) == 0 {
				votes = []string{utils.Dim("no votes")}
			}
			fmt.Fprintf(stdout, "%s: %s\n", utils.BoldWhite(name), strings.Join(votes, ", "))
		}
		return nil
	},
}

var votesDeleteCmd = &cobra.Command{
	Use:   "delete <change> <label>",
	Short: "Delete a vote (your own by default)",
	Example: `  gerry votes delete 12345 Code-Review
  gerry votes delete 12345 Verified --account ci-bot --notify NONE`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		account, _ := cmd.Flags().GetString("account")
		in := map[string]any{}
		if notify, _ := cmd.Flags().GetString("notify"); notify != "" {
			in["notify"] = strings.ToUpper(notify)
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		path := gerrit.Path("changes", change, "reviewers", account, "votes", args[1], "delete")
		if err := s.client.Post(s.ctx, path, in, nil); err != nil {
			return err
		}
		return done(map[string]any{"change": change, "account": account, "label": args[1]}, "Deleted %s's %s vote on %s", account, args[1], change)
	},
}

func init() {
	for _, c := range []*cobra.Command{attentionAddCmd, attentionRemoveCmd} {
		c.Flags().String("reason", "Updated with gerry", "reason shown in the change's history")
	}
	reviewersSuggestCmd.Flags().IntP("limit", "n", 10, "most suggestions to show")
	reviewersSuggestCmd.Flags().Bool("cc", false, "suggest CCs instead of reviewers")
	votesDeleteCmd.Flags().String("account", "self", "whose vote to delete")
	votesDeleteCmd.Flags().String("notify", "", "who to email: NONE, OWNER, OWNER_REVIEWERS or ALL")
	attentionCmd.AddCommand(attentionAddCmd, attentionRemoveCmd)
	reviewersCmd.AddCommand(reviewersSuggestCmd)
	votesCmd.AddCommand(votesDeleteCmd)
	rootCmd.AddCommand(attentionCmd, reviewersCmd, votesCmd)
}
