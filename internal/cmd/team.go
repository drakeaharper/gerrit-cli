package cmd

import (
	"fmt"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

var (
	teamDetailed    bool
	teamLimit       int
	teamStatus      string
	teamAllVerified bool
	teamFilter      string
)

var teamCmd = &cobra.Command{
	Use:   "team",
	Short: "Show changes where you are a reviewer or CC'd",
	Long:  `Show changes where you are either a reviewer or CC'd on.`,
	RunE:  runTeam,
}

func init() {
	teamCmd.Flags().BoolVar(&teamDetailed, "detailed", false, "Show detailed information")
	teamCmd.Flags().IntVarP(&teamLimit, "limit", "n", 25, "Maximum number of changes to show")
	teamCmd.Flags().StringVar(&teamStatus, "status", "open", "Filter by status (open, merged, abandoned)")
	teamCmd.Flags().BoolVar(&teamAllVerified, "all-verified", false, "Include changes with all verified states (default: only Verified+1)")
	teamCmd.Flags().StringVarP(&teamFilter, "filter", "f", "", "Additional Gerrit query filter (e.g., 'ownerin:learning-experience' or '-owner:user@example.com')")
}

func runTeam(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return apperr.Config("invalid configuration: %v", err)
	}

	verifiedFilter := ""
	if !teamAllVerified {
		verifiedFilter = " label:Verified=1"
	}

	var query string
	if teamStatus == "open" {
		query = fmt.Sprintf("(is:open -is:ignored -is:wip -status:merged%s cc:%s OR is:open -owner:%s -is:wip -is:ignored -status:merged%s reviewer:%s)",
			verifiedFilter, cfg.User, cfg.User, verifiedFilter, cfg.User)
	} else if teamStatus == "merged" {
		query = fmt.Sprintf("(status:merged%s cc:%s OR status:merged%s reviewer:%s)", verifiedFilter, cfg.User, verifiedFilter, cfg.User)
	} else {
		query = fmt.Sprintf("(status:%s -status:merged%s cc:%s OR status:%s -status:merged%s reviewer:%s)", teamStatus, verifiedFilter, cfg.User, teamStatus, verifiedFilter, cfg.User)
	}

	if teamFilter != "" {
		query = fmt.Sprintf("(%s) %s", query, teamFilter)
	}

	utils.Debugf("Query: %s", query)

	changes, err := listChangesREST(cfg, query, teamLimit)
	if err != nil {
		return err
	}

	if jsonOutput {
		rules := reviewRulesFromConfig(cfg)
		return printChanges(cfg, changes, &rules)
	}
	if len(changes) == 0 {
		fmt.Println("No changes found where you are a reviewer or CC'd.")
		return nil
	}

	if teamDetailed {
		displayDetailedChanges(changes)
	} else {
		displayTeamSimpleChanges(changes, cfg)
	}
	return nil
}

func displayTeamSimpleChanges(changes []gerrit.Change, cfg *config.Config) {
	headers := []string{"Change", "Subject", "Owner", "CR", "QR", "LR", "V", "M", "Updated"}

	displayChangeSections(headers, changes, reviewRulesFromConfig(cfg), func(change gerrit.Change) []string {
		return []string{
			utils.BoldCyan(change.ChangeNumberStr()),
			utils.TruncateString(change.Subject, 45),
			change.Owner.DisplayName(),
			getLabelStatus(change, "Code-Review"),
			getLabelStatus(change, "QA-Review"),
			getLabelStatus(change, "Lint-Review"),
			getLabelStatus(change, "Verified"),
			getMergeableStatus(change),
			utils.FormatTimeAgoShort(change.UpdatedTime()),
		}
	})
}
