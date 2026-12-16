package cmd

import (
	"fmt"
	"strings"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

var (
	shareReviewers []string
	shareCCs       []string
)

var shareCmd = &cobra.Command{
	Use:   "share <change-id>",
	Short: "Add reviewers or CCs to a change",
	Long: `Add reviewers or CCs to a Gerrit change.

Examples:
  gerry share 12345 -r john.doe
  gerry share 12345 --cc learning-experience
  gerry share 12345 -r alice -r bob --cc my-team`,
	Args: cobra.ExactArgs(1),
	RunE: runShare,
}

func init() {
	shareCmd.Flags().StringArrayVarP(&shareReviewers, "reviewer", "r", nil, "Add reviewer (can be user or group, repeatable)")
	shareCmd.Flags().StringArrayVar(&shareCCs, "cc", nil, "Add CC (can be user or group, repeatable)")
}

func runShare(cmd *cobra.Command, args []string) error {
	changeID := args[0]

	if len(shareReviewers) == 0 && len(shareCCs) == 0 {
		return apperr.Usage("at least one --reviewer (-r) or --cc is required")
	}

	if err := utils.ValidateChangeID(changeID); err != nil {
		return apperr.Usage("invalid change ID: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return apperr.Config("invalid configuration: %v", err)
	}

	client := restClient(cfg)

	if len(shareReviewers) == 0 && len(shareCCs) == 0 {
		return apperr.Usage("pass at least one -r/--reviewer or --cc")
	}
	added := map[string][]string{"reviewers": {}, "ccs": {}}
	for _, reviewer := range shareReviewers {
		if err := client.AddReviewer(changeID, reviewer, "REVIEWER"); err != nil {
			return fmt.Errorf("failed to add reviewer %s: %w", reviewer, err)
		}
		added["reviewers"] = append(added["reviewers"], reviewer)
	}
	for _, cc := range shareCCs {
		if err := client.AddReviewer(changeID, cc, "CC"); err != nil {
			return fmt.Errorf("failed to add CC %s: %w", cc, err)
		}
		added["ccs"] = append(added["ccs"], cc)
	}
	return done(map[string]any{"change": changeID, "added": added}, "Shared %s with %s", changeID, strings.Join(append(append([]string{}, shareReviewers...), shareCCs...), ", "))
}
