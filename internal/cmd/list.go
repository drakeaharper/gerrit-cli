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
	detailed   bool
	reviewer   bool
	listLimit  int
	listStatus string
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List changes",
	Long:  `List your open changes or changes that need your review.`,
	RunE:  runList,
}

func init() {
	listCmd.Flags().BoolVar(&detailed, "detailed", false, "Show detailed information")
	listCmd.Flags().BoolVar(&reviewer, "reviewer", false, "Show changes that need your review")
	listCmd.Flags().IntVarP(&listLimit, "limit", "n", 25, "Maximum number of changes to show")
	listCmd.Flags().StringVar(&listStatus, "status", "open", "Filter by status (open, merged, abandoned)")
}

func runList(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return apperr.Config("invalid configuration: %v", err)
	}

	// Build query based on flags
	var query string
	if reviewer {
		query = fmt.Sprintf("reviewer:%s status:%s", cfg.User, listStatus)
	} else {
		query = fmt.Sprintf("owner:%s status:%s", cfg.User, listStatus)
	}

	utils.Debugf("Query: %s", query)

	changes, err := listChangesREST(cfg, query, listLimit)
	if err != nil {
		return err
	}

	if jsonOutput {
		var rules *reviewRules
		if reviewer {
			r := reviewRulesFromConfig(cfg)
			rules = &r
		}
		return printChanges(cfg, changes, rules)
	}
	if len(changes) == 0 {
		if reviewer {
			fmt.Println("No changes found that need your review.")
		} else {
			fmt.Println("No changes found.")
		}
		return nil
	}

	// Display results
	if detailed {
		displayDetailedChanges(changes)
	} else if reviewer {
		// Reviewing others' changes: split into reviewable / not-reviewable.
		displayReviewerSplitChanges(changes, cfg)
	} else {
		displaySimpleChanges(changes)
	}
	return nil
}

func listChangesREST(cfg *config.Config, query string, limit int) ([]gerrit.Change, error) {
	return restClient(cfg).ListChanges(query, limit)
}

func displaySimpleChanges(changes []gerrit.Change) {
	headers := []string{"Change", "Subject", "CR", "QR", "LR", "V", "M", "Updated"}
	var rows [][]string

	for _, change := range changes {
		rows = append(rows, []string{
			utils.BoldCyan(change.ChangeNumberStr()),
			utils.TruncateString(change.Subject, 60),
			getLabelStatus(change, "Code-Review"),
			getLabelStatus(change, "QA-Review"),
			getLabelStatus(change, "Lint-Review"),
			getLabelStatus(change, "Verified"),
			getMergeableStatus(change),
			utils.FormatTimeAgoShort(change.UpdatedTime()),
		})
	}

	fmt.Print(utils.FormatTable(headers, rows, 2))
}

// displayReviewerSplitChanges renders the reviewer table split into two vertical
// sections: reviewable and not reviewable.
func displayReviewerSplitChanges(changes []gerrit.Change, cfg *config.Config) {
	headers := []string{"Change", "Subject", "CR", "QR", "LR", "V", "M", "Updated"}

	displayChangeSections(headers, changes, reviewRulesFromConfig(cfg), func(change gerrit.Change) []string {
		return []string{
			utils.BoldCyan(change.ChangeNumberStr()),
			utils.TruncateString(change.Subject, 60),
			getLabelStatus(change, "Code-Review"),
			getLabelStatus(change, "QA-Review"),
			getLabelStatus(change, "Lint-Review"),
			getLabelStatus(change, "Verified"),
			getMergeableStatus(change),
			utils.FormatTimeAgoShort(change.UpdatedTime()),
		}
	})
}
