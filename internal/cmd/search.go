package cmd

import (
	"fmt"
	"strings"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

var (
	searchLimit    int
	searchDetailed bool
)

var searchCmd = &cobra.Command{
	Use:   "search QUERY",
	Short: "Search changes with a raw Gerrit query",
	Long: `Search changes using a raw Gerrit search query.

The query is passed through to Gerrit unchanged, so any Gerrit search
operator is supported.

Examples:
  gerry search "owner:pat@example.com status:open i18next migrate label:Verified+1"
  gerry search "project:demo/app status:merged"
  gerry search 'message:"fix flaky" status:open'
  gerry search --saved mine-ui is:wip`,
	Args: cobra.ArbitraryArgs,
	RunE: runSearch,
}

func init() {
	searchCmd.Flags().IntVarP(&searchLimit, "limit", "n", 25, "Maximum number of changes to show")
	searchCmd.Flags().BoolVar(&searchDetailed, "detailed", false, "Show detailed information")
}

func runSearch(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	query := strings.Join(args, " ")
	if name, _ := cmd.Flags().GetString("saved"); name != "" {
		if query, err = savedQuery(cfg, name, args); err != nil {
			return err
		}
	} else if query == "" {
		return apperr.Usage("give a query, or --saved NAME")
	}
	utils.Debugf("Query: %s", query)

	changes, err := listChangesREST(cfg, query, searchLimit)
	if err != nil {
		return err
	}

	if jsonOutput {
		return printChanges(cfg, changes, nil)
	}
	if len(changes) == 0 {
		fmt.Println("No changes found.")
		return nil
	}

	if searchDetailed {
		displayDetailedChanges(changes)
	} else {
		displaySimpleChanges(changes)
	}
	return nil
}
