package cmd

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

var (
	voteCR       int
	voteQA       int
	voteLint     int
	votePR       int
	voteVerified int
	voteCRSet    bool
	voteQASet    bool
	voteLintSet  bool
	votePRSet    bool
	voteVerSet   bool
	voteLabels   []string
	voteMessage  string
)

var voteCmd = &cobra.Command{
	Use:   "vote <change-id>",
	Short: "Vote on review labels for a change",
	Long: `Post label votes (Code-Review, QA-Review, Product-Review, Lint-Review, Verified)
on a Gerrit change. Use shortcut flags for common labels or -l NAME=VALUE for any label.

With only -m and no label flags, posts a message-only change comment (no vote).

Examples:
  gerry vote 12345 --cr +2
  gerry vote 12345 --cr +1 --qa +1 -m "LGTM"
  gerry vote 12345 --pr +1 --verified +1
  gerry vote 12345 -l Code-Review=+2 -l QA-Review=+1
  gerry vote 12345 -m "responded to feedback"   # message only, no vote`,
	Args: cobra.ExactArgs(1),
	RunE: runVote,
}

func init() {
	voteCmd.Flags().IntVar(&voteCR, "cr", 0, "Code-Review vote (-2..+2)")
	voteCmd.Flags().IntVar(&voteQA, "qa", 0, "QA-Review vote")
	voteCmd.Flags().IntVar(&votePR, "pr", 0, "Product-Review vote")
	voteCmd.Flags().IntVar(&voteLint, "lint", 0, "Lint-Review vote")
	voteCmd.Flags().IntVar(&voteVerified, "verified", 0, "Verified vote")
	voteCmd.Flags().StringArrayVarP(&voteLabels, "label", "l", nil, "Arbitrary label vote NAME=VALUE (repeatable)")
	voteCmd.Flags().StringVarP(&voteMessage, "message", "m", "", "Optional message to attach")
}

func runVote(cmd *cobra.Command, args []string) error {
	changeID := args[0]
	if err := utils.ValidateChangeID(changeID); err != nil {
		return apperr.Usage("invalid change ID: %v", err)
	}

	labels := map[string]int{}
	if cmd.Flags().Changed("cr") {
		labels["Code-Review"] = voteCR
	}
	if cmd.Flags().Changed("qa") {
		labels["QA-Review"] = voteQA
	}
	if cmd.Flags().Changed("pr") {
		labels["Product-Review"] = votePR
	}
	if cmd.Flags().Changed("lint") {
		labels["Lint-Review"] = voteLint
	}
	if cmd.Flags().Changed("verified") {
		labels["Verified"] = voteVerified
	}
	if err := parseLabels(voteLabels, labels); err != nil {
		return err
	}

	if len(labels) == 0 && voteMessage == "" {
		return apperr.Usage("provide a vote flag (--cr, --qa, --pr, --lint, --verified, or -l NAME=VALUE) or a message (-m)")
	}

	_, client, err := loadConfigAndClient()
	if err != nil {
		return err
	}

	revision, err := getCurrentRevision(client, changeID)
	if err != nil {
		return err
	}

	// Message-only: post a plain change-level comment without touching any
	// label, so it doesn't read as (or clobber) a vote.
	if len(labels) == 0 {
		if err := client.PostReview(changeID, revision, voteMessage); err != nil {
			return err
		}
		return done(map[string]any{"change": changeID, "revision": revision, "message": voteMessage}, "Comment posted on %s", changeID)
	}

	if err := client.PostVote(changeID, revision, voteMessage, labels); err != nil {
		return err
	}

	names := make([]string, 0, len(labels))
	for name := range labels {
		names = append(names, name)
	}
	sort.Strings(names)
	parts := make([]string, 0, len(labels))
	for _, name := range names {
		parts = append(parts, fmt.Sprintf("%s%s", name, formatVote(labels[name])))
	}
	return done(map[string]any{"change": changeID, "revision": revision, "labels": labels, "message": voteMessage}, "Voted on %s: %s", changeID, strings.Join(parts, ", "))
}

func formatVote(v int) string {
	if v > 0 {
		return fmt.Sprintf("+%d", v)
	}
	return strconv.Itoa(v)
}

// parseLabels reads NAME=VALUE pairs into labels.
func parseLabels(raw []string, labels map[string]int) error {
	for _, r := range raw {
		name, val, ok := strings.Cut(r, "=")
		name = strings.TrimSpace(name)
		if !ok || name == "" {
			return apperr.Usage("invalid --label value %q (expected NAME=VALUE)", r)
		}
		n, err := strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(val), "+"))
		if err != nil {
			return apperr.Usage("invalid --label value %q: %v", r, err)
		}
		labels[name] = n
	}
	return nil
}
