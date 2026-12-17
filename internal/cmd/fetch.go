package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	checkoutFetch bool
	noVerify      bool
)

var fetchCmd = &cobra.Command{
	Use:   "fetch <change-id> [patchset]",
	Short: "Fetch a change",
	Long:  `Fetch a change and checkout to FETCH_HEAD. If patchset is not specified, fetches the current patch set.`,
	Args:  cobra.RangeArgs(1, 2),
	RunE:  runFetch,
}

func init() {
	fetchCmd.Flags().BoolVarP(&checkoutFetch, "checkout", "c", true, "Checkout to FETCH_HEAD after fetching")
	fetchCmd.Flags().BoolVar(&noVerify, "no-verify", false, "Skip git hooks during checkout")
}

func runFetch(cmd *cobra.Command, args []string) error {
	changeID := args[0]
	// Validate change ID
	if err := utils.ValidateChangeID(changeID); err != nil {
		return apperr.Usage("invalid change ID: %v", err)
	}

	patchset := ""
	if len(args) > 1 {
		patchset = args[1]
		// Basic validation for patchset number
		if patchset != "" && !regexp.MustCompile(`^\d+$`).MatchString(patchset) {
			return apperr.Usage("invalid patchset number: %s", patchset)
		}
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return apperr.Config("invalid configuration: %v", err)
	}

	// Check if we're in a git repository
	if !isGitRepository() {
		return fmt.Errorf("not in a git repository")
	}

	utils.Debugf("Fetching change %s patchset %s", changeID, patchset)

	// Get change details to build the fetch ref
	change, err := getChangeForFetch(cfg, changeID)
	if err != nil {
		return fmt.Errorf("failed to get change details: %w", err)
	}

	// Determine patchset number
	patchsetNum := patchset
	if patchsetNum == "" {
		patchsetNum = getCurrentPatchsetNumber(change)
		if patchsetNum == "" {
			return fmt.Errorf("could not determine current patchset")
		}
	}

	// Build the refs path
	refsPath := changeRef(change.ChangeNumber(), patchsetNum)

	utils.Debugf("Fetching from refs: %s", refsPath)

	// Get git remote URL for the server
	remoteURL := buildRemoteURL(cfg, change.Project)

	fmt.Printf("Fetching change %s (patchset %s) from %s...\n",
		utils.BoldCyan(changeID),
		utils.BoldYellow(patchsetNum),
		cfg.Server)

	// Execute git fetch
	if err := gitFetch(remoteURL, refsPath); err != nil {
		return fmt.Errorf("git fetch failed: %w", err)
	}

	fmt.Printf("%s Successfully fetched change\n", color.GreenString("✓"))

	// Checkout to FETCH_HEAD if requested
	if checkoutFetch {
		fmt.Print("Checking out to FETCH_HEAD... ")
		if err := gitCheckout("FETCH_HEAD", noVerify); err != nil {
			fmt.Println(color.RedString("FAILED"))
			return fmt.Errorf("checkout failed: %w", err)
		}
		fmt.Println(color.GreenString("SUCCESS"))

		// Show current HEAD info
		if head, err := getGitHead(); err == nil {
			fmt.Printf("HEAD is now at %s\n", utils.Gray(head))
		}
	}

	fmt.Printf("\n%s Change %s is ready for review\n",
		color.GreenString("🎉"),
		utils.BoldCyan(changeID))

	if !checkoutFetch {
		fmt.Println("Use 'git checkout FETCH_HEAD' to switch to the fetched change")
	}
	return nil
}

func getChangeForFetch(cfg *config.Config, changeID string) (*gerrit.Change, error) {
	return restClient(cfg).GetChange(changeID)
}

func getCurrentPatchsetNumber(change *gerrit.Change) string {
	if psNum := change.CurrentPatchSetNumber(); psNum > 0 {
		return fmt.Sprintf("%d", psNum)
	}
	return ""
}

// changeRef is the ref Gerrit keeps a patch set under, such as
// refs/changes/05/12305/2.
func changeRef(number int, patchSet string) string {
	return fmt.Sprintf("refs/changes/%02d/%d/%s", number%100, number, patchSet)
}

// buildRemoteURL points git at the change's own project over SSH.
func buildRemoteURL(cfg *config.Config, project string) string {
	if project == "" {
		project = cfg.Project
	}
	port := cfg.Port
	if port == 0 {
		port = config.DefaultSSHPort
	}
	base := fmt.Sprintf("ssh://%s@%s:%d", cfg.User, cfg.Host(), port)
	if project == "" {
		return base
	}
	return base + "/" + project
}

func isGitRepository() bool {
	_, err := os.Stat(".git")
	if err == nil {
		return true
	}

	// Check if we're in a subdirectory of a git repo
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	return cmd.Run() == nil
}

func gitFetch(remoteURL, refsPath string) error {
	cmd := exec.Command("git", "fetch", remoteURL, refsPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func gitCheckout(ref string, noVerify bool) error {
	args := []string{"checkout"}
	if noVerify {
		args = append(args, "--no-verify")
	}
	args = append(args, ref)

	cmd := exec.Command("git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func getGitHead() (string, error) {
	cmd := exec.Command("git", "log", "--oneline", "-1", "--no-decorate")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}
