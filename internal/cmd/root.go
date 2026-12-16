package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	cfgFile   string
	verbose   bool
	noColor   bool
	version   string
	buildTime string
)

var rootCmd = &cobra.Command{
	Use:   "gerry",
	Short: "Gerrit Code Review from the terminal",
	Long: `gerry is a command-line client for Gerrit Code Review.

Daily review:
  gerry team                     changes waiting on you
  gerry show 12345               labels, reviewers, files, commit message
  gerry comments 12345           unresolved threads
  gerry comments reply 12345 -t 2 -m "Fixed in PS4"
  gerry vote 12345 --cr +1 -m "LGTM"

Every Gerrit REST endpoint:
  gerry endpoints                list all 335 documented endpoints
  gerry call change.get-topic change-id=12345
  gerry api GET /changes/12345/topic

For scripts and agents:
  --json       machine-readable output on every read command
  --dry-run    print write requests instead of sending them
  --no-input   never prompt; fail with exit code 2 instead
  Exit codes: 0 ok, 1 error, 2 usage, 3 config, 4 auth, 5 forbidden,
  6 not found, 7 conflict, 8 rejected input, 9 network or server error.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if verbose {
			utils.SetLogLevel(utils.DebugLevel)
		}
		if noColor || os.Getenv("NO_COLOR") != "" {
			color.NoColor = true
		}
		config.SetPath(cfgFile)
		return nil
	},
}

func Execute(ver, build string, args []string) int {
	version = ver
	buildTime = build
	rootCmd.SetArgs(args)
	err := rootCmd.Execute()
	if err == nil {
		return 0
	}
	// cobra skips flag parsing when the command name is unknown.
	if !jsonOutput {
		for _, a := range args {
			if a == "--json" || a == "--json=true" {
				jsonOutput = true
			}
		}
	}
	reportError(err)
	return exitCode(err)
}

func exitCode(err error) int {
	if apperr.KindOf(err) == apperr.KindOther && isUsageError(err) {
		return apperr.KindUsage.ExitCode()
	}
	return apperr.ExitCode(err)
}

// isUsageError spots cobra's own argument and flag errors, which are plain
// errors without a kind.
func isUsageError(err error) bool {
	var e *apperr.Error
	if errors.As(err, &e) {
		return false
	}
	msg := err.Error()
	for _, prefix := range []string{"unknown command", "unknown flag", "unknown shorthand flag", "flag needs an argument", "invalid argument", "accepts ", "requires at least", "requires at most", "required flag"} {
		if len(msg) >= len(prefix) && msg[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}

func reportError(err error) {
	if jsonOutput {
		out := map[string]any{"kind": apperr.KindOf(err).String(), "message": err.Error(), "exit_code": exitCode(err)}
		if isUsageError(err) {
			out["kind"] = apperr.KindUsage.String()
		}
		if d, ok := apperr.GerritDetails(err); ok {
			out["status"] = d.Status
			out["method"] = d.Method
			out["path"] = d.Path
			out["gerrit_message"] = d.Gerrit
		}
		enc := jsonEncoder(stderr)
		_ = enc.Encode(map[string]any{"error": out})
		return
	}
	fmt.Fprintf(stderr, "Error: %v\n", err)
}

func init() {
	pf := rootCmd.PersistentFlags()
	pf.StringVar(&cfgFile, "config", "", "config file (default $GERRY_CONFIG or ~/.gerry/config.json)")
	pf.BoolVarP(&verbose, "verbose", "v", false, "log requests and debug details to stderr")
	pf.BoolVar(&jsonOutput, "json", false, "print machine-readable JSON")
	pf.BoolVar(&dryRun, "dry-run", false, "print write requests to stderr instead of sending them")
	pf.BoolVar(&noInput, "no-input", false, "never prompt; fail when a value is missing")
	pf.BoolVar(&noColor, "no-color", false, "disable colored output (also NO_COLOR)")
	pf.DurationVar(&timeout, "timeout", gerrit.DefaultTimeout, "timeout for each Gerrit request")

	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(updateCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(searchCmd)
	rootCmd.AddCommand(teamCmd)
	rootCmd.AddCommand(commentsCmd)
	rootCmd.AddCommand(commentCmd)
	rootCmd.AddCommand(detailsCmd)
	rootCmd.AddCommand(fetchCmd)
	rootCmd.AddCommand(cherryPickCmd)
	rootCmd.AddCommand(treeCmd)
	rootCmd.AddCommand(treesCmd)
	rootCmd.AddCommand(failuresCmd)
	rootCmd.AddCommand(analyzeCmd)
	rootCmd.AddCommand(retriggerCmd)
	rootCmd.AddCommand(shareCmd)
	rootCmd.AddCommand(unshareCmd)
	rootCmd.AddCommand(rebaseCmd)
	rootCmd.AddCommand(voteCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number of gerry",
	RunE: func(cmd *cobra.Command, args []string) error {
		if jsonOutput {
			return printJSON(map[string]string{"version": version, "build_time": buildTime})
		}
		fmt.Fprintf(stdout, "gerry version %s (built %s)\n", version, buildTime)
		return nil
	},
}

// Root returns the command tree, for generating docs.
func Root() *cobra.Command { return rootCmd }
