package cmd

import (
	"fmt"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

var (
	rebaseBase           string
	rebaseAllowConflicts bool
)

var rebaseCmd = &cobra.Command{
	Use:   "rebase <change-id>",
	Short: "Rebase a change onto a new base",
	Long: `Rebase a Gerrit change using the server-side rebase API.

By default, rebases the change onto the target branch's HEAD.
Use --base to specify a different base commit or change.

Examples:
  gerry rebase 12345
  gerry rebase 12345 --base main
  gerry rebase 12345 --base abc123def
  gerry rebase 12345 --base 67890~2
  gerry rebase 12345 --allow-conflicts`,
	Args: cobra.ExactArgs(1),
	RunE: runRebase,
}

func init() {
	rebaseCmd.Flags().StringVarP(&rebaseBase, "base", "b", "", "Base to rebase onto (commit SHA, branch, or change~patchset)")
	rebaseCmd.Flags().BoolVar(&rebaseAllowConflicts, "allow-conflicts", false, "Allow rebasing with conflicts (creates conflict markers)")
}

func runRebase(cmd *cobra.Command, args []string) error {
	changeID := args[0]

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

	change, err := client.RebaseChange(changeID, rebaseBase, rebaseAllowConflicts)
	if err != nil {
		return err
	}
	onto := "the target branch"
	if rebaseBase != "" {
		onto = rebaseBase
	}
	return done(change, "Rebased %s onto %s", changeID, onto)
}
