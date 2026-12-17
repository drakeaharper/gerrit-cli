package cmd

import (
	"fmt"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

var retriggerCmd = &cobra.Command{
	Use:   "retrigger <change-id>",
	Short: "Retrigger Canvas LMS build for a change",
	Long:  `Posts a comment with __TRIGGER_CANVAS_LMS__ to retrigger the build pipeline.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runRetrigger,
}

func runRetrigger(cmd *cobra.Command, args []string) error {
	changeID := args[0]

	// Validate change ID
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

	utils.Debugf("Retriggering build for change %s", changeID)

	client := restClient(cfg)

	// Post the trigger comment
	if err := client.PostReview(changeID, "current", "__TRIGGER_CANVAS_LMS__"); err != nil {
		return err
	}
	return done(map[string]string{"change": changeID}, "Build retrigger requested on %s", changeID)
}
