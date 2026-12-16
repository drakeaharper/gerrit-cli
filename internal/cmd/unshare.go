package cmd

import (
	"fmt"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

var unshareReviewers []string

var unshareCmd = &cobra.Command{
	Use:   "unshare <change-id>...",
	Short: "Remove reviewers or CCs from changes (defaults to you)",
	Long: `Remove reviewers or CCs from one or more Gerrit changes.

With no --reviewer, removes you. Removing a reviewer also deletes any votes
they cast on the change.

Examples:
  gerry unshare 12345
  gerry unshare 12345 23456 34567
  gerry unshare 12345 -r john.doe -r learning-experience`,
	Args: cobra.MinimumNArgs(1),
	RunE: runUnshare,
}

func init() {
	unshareCmd.Flags().StringArrayVarP(&unshareReviewers, "reviewer", "r", nil, "Reviewer or CC to remove (repeatable, default: you)")
}

func runUnshare(cmd *cobra.Command, args []string) error {
	for _, changeID := range args {
		if err := utils.ValidateChangeID(changeID); err != nil {
			return apperr.Usage("invalid change ID %s: %v", changeID, err)
		}
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return apperr.Config("invalid configuration: %v", err)
	}

	client := restClient(cfg)

	accounts := unshareReviewers
	if len(accounts) == 0 {
		accounts = []string{"self"}
	}

	type removal struct {
		Change  string `json:"change"`
		Account string `json:"account"`
		Error   string `json:"error,omitempty"`
	}
	var results []removal
	var firstErr error
	for _, changeID := range args {
		for _, account := range accounts {
			r := removal{Change: changeID, Account: account}
			if err := client.RemoveReviewer(changeID, account); err != nil {
				r.Error = err.Error()
				if firstErr == nil {
					firstErr = err
				}
				if !jsonOutput {
					fmt.Fprintf(stderr, "failed to remove %s from %s: %v\n", account, changeID, err)
				}
			} else if !jsonOutput {
				_ = done(nil, "Removed %s from %s", account, changeID)
			}
			results = append(results, r)
		}
	}
	if jsonOutput {
		if err := printJSON(results); err != nil {
			return err
		}
	}
	if firstErr != nil {
		failed := 0
		for _, r := range results {
			if r.Error != "" {
				failed++
			}
		}
		return apperr.Wrap(apperr.KindOf(firstErr), firstErr, "%d removal(s) failed", failed)
	}
	return nil
}
