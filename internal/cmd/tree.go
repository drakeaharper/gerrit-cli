package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var treeCmd = &cobra.Command{
	Use:   "tree",
	Short: "Manage git worktrees for Gerrit changes",
	Long:  `Setup and cleanup git worktrees for reviewing Gerrit changes in isolation.`,
}

var treeSetupCmd = &cobra.Command{
	Use:   "setup [change-id] [patchset]",
	Short: "Create a worktree for a Gerrit change or new work",
	Long: `Create a git worktree for a specific Gerrit change or for new work.
This allows you to review changes or work on new features in isolation
without affecting your main working directory.

Use --name to create a worktree for new work without a change-id.
Otherwise, provide a change-id to fetch and review an existing change.`,
	Args: cobra.MaximumNArgs(2),
	RunE: runTreeSetup,
}

var treeCleanupCmd = &cobra.Command{
	Use:   "cleanup [change-id|name|path]",
	Short: "Remove worktrees",
	Long: `Remove git worktrees. If no argument is provided, lists all worktrees.
If a change-id is provided, removes the worktree for that change.
If a custom name is provided, removes the worktree with that name.
If a path is provided, removes the worktree at that path.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runTreeCleanup,
}

var treesCmd = &cobra.Command{
	Use:   "trees",
	Short: "List all git worktrees",
	Long:  `List all git worktrees in the current repository.`,
	RunE:  runTrees,
}

var treeRebaseCmd = &cobra.Command{
	Use:   "rebase [branch]",
	Short: "Rebase current worktree",
	Long: `Rebase the current worktree onto the specified branch or main branch.
If no branch is specified, rebases onto the main branch.
Must be run from within a worktree.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runTreeRebase,
}

var (
	worktreeBasePath  string
	forceCleanup      bool
	worktreeName      string
	interactiveRebase bool
)

func init() {
	treeSetupCmd.Flags().StringVarP(&worktreeBasePath, "path", "p", "", "Base path for worktrees (default: ../worktrees)")
	treeSetupCmd.Flags().StringVarP(&worktreeName, "name", "n", "", "Custom name for worktree (for new work without change-id)")
	treeCleanupCmd.Flags().BoolVarP(&forceCleanup, "force", "f", false, "Force cleanup even if worktree has uncommitted changes")
	treeRebaseCmd.Flags().BoolVarP(&interactiveRebase, "interactive", "i", false, "Run interactive rebase")

	treeCmd.AddCommand(treeSetupCmd)
	treeCmd.AddCommand(treeCleanupCmd)
	treeCmd.AddCommand(treeRebaseCmd)
}

func runTreeSetup(cmd *cobra.Command, args []string) error {
	if !isGitRepository() {
		return fmt.Errorf("not in a git repository")
	}

	// Determine worktree base path
	if worktreeBasePath == "" {
		repoRoot, err := getGitRepoRoot()
		if err != nil {
			return fmt.Errorf("failed to get repository root: %w", err)
		}
		worktreeBasePath = filepath.Join(filepath.Dir(repoRoot), "worktrees")
	} else {
		// Validate and clean user-provided path
		repoRoot, err := getGitRepoRoot()
		if err != nil {
			return fmt.Errorf("failed to get repository root: %w", err)
		}
		repoDir := filepath.Dir(repoRoot)

		validatedPath, err := utils.ValidateAndCleanPath(repoDir, worktreeBasePath)
		if err != nil {
			return apperr.Usage("invalid worktree path: %v", err)
		}
		worktreeBasePath = validatedPath
	}

	// Create worktrees directory if it doesn't exist
	if err := os.MkdirAll(worktreeBasePath, 0755); err != nil {
		return fmt.Errorf("failed to create worktrees directory: %w", err)
	}

	// Handle custom name mode vs change-id mode
	if worktreeName != "" {
		// Custom name mode - create worktree from current HEAD
		if len(args) > 0 {
			return apperr.Usage("cannot specify change-id when using --name flag")
		}

		// Validate worktree name
		safeName, err := utils.SanitizeFilename(worktreeName)
		if err != nil {
			return apperr.Usage("invalid worktree name: %v", err)
		}

		worktreePath := filepath.Join(worktreeBasePath, safeName)

		// Check if worktree already exists
		if _, err := os.Stat(worktreePath); err == nil {
			return fmt.Errorf("worktree already exists at: %s", worktreePath)
		}

		fmt.Printf("Setting up worktree %s from current HEAD...\n", utils.BoldCyan(worktreeName))

		// Create worktree from HEAD
		fmt.Print("Creating worktree... ")
		if err := createWorktree(worktreePath, "HEAD"); err != nil {
			fmt.Println(color.RedString("FAILED"))
			return fmt.Errorf("failed to create worktree: %w", err)
		}
		fmt.Println(color.GreenString("SUCCESS"))

		fmt.Printf("\n%s Worktree created successfully!\n", color.GreenString("✓"))
		fmt.Printf("Path: %s\n", utils.BoldGreen(worktreePath))

		// Change to the worktree directory
		if err := os.Chdir(worktreePath); err != nil {
			fmt.Printf("%s Warning: Failed to change to worktree directory: %v\n", color.YellowString("⚠"), err)
		} else {
			fmt.Printf("Changed to worktree directory\n")
		}
		return nil
	}

	// Change-id mode - need at least one argument
	if len(args) == 0 {
		return fmt.Errorf("must provide change-id or use --name flag for custom worktree")
	}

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

	// Get change details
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

	worktreePath := filepath.Join(worktreeBasePath, fmt.Sprintf("change-%s", changeID))

	// Check if worktree already exists
	if _, err := os.Stat(worktreePath); err == nil {
		return fmt.Errorf("worktree already exists at: %s", worktreePath)
	}

	fmt.Printf("Setting up worktree for change %s (patchset %s)...\n",
		utils.BoldCyan(changeID),
		utils.BoldYellow(patchsetNum))

	// Build the refs path
	refsPath := fmt.Sprintf("refs/changes/%s/%s/%s",
		getChangePrefix(changeID),
		changeID,
		patchsetNum)

	// Get git remote URL
	remoteURL := buildRemoteURL(cfg)

	// Fetch the change first
	fmt.Print("Fetching change... ")
	if err := gitFetch(remoteURL, refsPath); err != nil {
		fmt.Println(color.RedString("FAILED"))
		return fmt.Errorf("git fetch failed: %w", err)
	}
	fmt.Println(color.GreenString("SUCCESS"))

	// Create worktree
	fmt.Print("Creating worktree... ")
	if err := createWorktree(worktreePath, "FETCH_HEAD"); err != nil {
		fmt.Println(color.RedString("FAILED"))
		return fmt.Errorf("failed to create worktree: %w", err)
	}
	fmt.Println(color.GreenString("SUCCESS"))

	fmt.Printf("\n%s Worktree created successfully!\n", color.GreenString("✓"))
	fmt.Printf("Path: %s\n", utils.BoldGreen(worktreePath))

	// Change to the worktree directory
	if err := os.Chdir(worktreePath); err != nil {
		fmt.Printf("%s Warning: Failed to change to worktree directory: %v\n", color.YellowString("⚠"), err)
	} else {
		fmt.Printf("Changed to worktree directory\n")
	}
	return nil
}

func runTreeCleanup(cmd *cobra.Command, args []string) error {
	if !isGitRepository() {
		return fmt.Errorf("not in a git repository")
	}

	if len(args) == 0 {
		return listWorktrees()
	}

	target := args[0]

	// Check if target is a path, change-id, or custom name
	var worktreePath string
	if strings.HasPrefix(target, "/") || strings.HasPrefix(target, "./") || strings.HasPrefix(target, "../") {
		// Treat as path
		worktreePath = target
	} else {
		// Determine base path for worktrees
		repoRoot, err := getGitRepoRoot()
		if err != nil {
			return fmt.Errorf("failed to get repository root: %w", err)
		}
		worktreeBasePath := filepath.Join(filepath.Dir(repoRoot), "worktrees")

		// Try as change-id first (with "change-" prefix), then as custom name
		changeWorktreePath := filepath.Join(worktreeBasePath, fmt.Sprintf("change-%s", target))
		customWorktreePath := filepath.Join(worktreeBasePath, target)

		if _, err := os.Stat(changeWorktreePath); err == nil {
			worktreePath = changeWorktreePath
		} else if _, err := os.Stat(customWorktreePath); err == nil {
			worktreePath = customWorktreePath
		} else {
			return fmt.Errorf("worktree not found for '%s' (tried both change-%s and %s)", target, target, target)
		}
	}

	// Check if worktree exists
	if _, err := os.Stat(worktreePath); os.IsNotExist(err) {
		return fmt.Errorf("worktree does not exist: %s", worktreePath)
	}

	// Check for uncommitted changes unless force is used
	if !forceCleanup {
		if hasUncommittedChanges(worktreePath) {
			return fmt.Errorf("worktree has uncommitted changes. Use --force to cleanup anyway")
		}
	}

	fmt.Printf("Removing worktree: %s\n", worktreePath)

	// Remove worktree
	if err := removeWorktree(worktreePath); err != nil {
		return fmt.Errorf("failed to remove worktree: %w", err)
	}

	fmt.Printf("%s Worktree removed successfully\n", color.GreenString("✓"))
	return nil
}

func runTrees(cmd *cobra.Command, args []string) error {
	if !isGitRepository() {
		return fmt.Errorf("not in a git repository")
	}

	return listWorktrees()
}

func createWorktree(path, commitish string) error {
	cmd := exec.Command("git", "worktree", "add", path, commitish)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func removeWorktree(path string) error {
	cmd := exec.Command("git", "worktree", "remove", path)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

type worktreeView struct {
	Path     string `json:"path"`
	Head     string `json:"head,omitempty"`
	Branch   string `json:"branch,omitempty"`
	Detached bool   `json:"detached,omitempty"`
	Bare     bool   `json:"bare,omitempty"`
}

func parseWorktreePorcelain(out string) []worktreeView {
	var trees []worktreeView
	for _, block := range strings.Split(strings.TrimSpace(out), "\n\n") {
		var w worktreeView
		for _, line := range strings.Split(block, "\n") {
			key, val, _ := strings.Cut(line, " ")
			switch key {
			case "worktree":
				w.Path = val
			case "HEAD":
				w.Head = val
			case "branch":
				w.Branch = strings.TrimPrefix(val, "refs/heads/")
			case "detached":
				w.Detached = true
			case "bare":
				w.Bare = true
			}
		}
		if w.Path != "" {
			trees = append(trees, w)
		}
	}
	return trees
}

func listWorktrees() error {
	if jsonOutput {
		out, err := exec.Command("git", "worktree", "list", "--porcelain").Output()
		if err != nil {
			return fmt.Errorf("failed to list worktrees: %w", err)
		}
		return printJSON(parseWorktreePorcelain(string(out)))
	}
	cmd := exec.Command("git", "worktree", "list")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to list worktrees: %w", err)
	}

	fmt.Println("Current worktrees:")
	fmt.Print(string(output))
	return nil
}

func hasUncommittedChanges(worktreePath string) bool {
	cmd := exec.Command("git", "-C", worktreePath, "status", "--porcelain")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return len(strings.TrimSpace(string(output))) > 0
}

func getGitRepoRoot() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

func runTreeRebase(cmd *cobra.Command, args []string) error {
	if !isGitRepository() {
		return fmt.Errorf("not in a git repository")
	}

	// Check if we're in a worktree first
	if !isInWorktree() {
		return fmt.Errorf("not in a worktree. Use this command from within a worktree directory")
	}

	// Check for uncommitted changes
	if hasUncommittedChanges(".") {
		return fmt.Errorf("you have uncommitted changes. Please commit or stash them before rebasing")
	}

	// Determine target branch
	targetBranch := "main"
	if len(args) > 0 {
		targetBranch = args[0]
	}

	// Check if target branch exists
	if !branchExists(targetBranch) {
		return fmt.Errorf("target branch '%s' does not exist", targetBranch)
	}

	fmt.Printf("Rebasing current worktree onto %s...\n", utils.BoldCyan(targetBranch))

	// Perform the rebase
	var rebaseCmd *exec.Cmd
	if interactiveRebase {
		rebaseCmd = exec.Command("git", "rebase", "-i", targetBranch)
	} else {
		rebaseCmd = exec.Command("git", "rebase", targetBranch)
	}

	rebaseCmd.Stdin = os.Stdin
	rebaseCmd.Stdout = os.Stdout
	rebaseCmd.Stderr = os.Stderr

	if err := rebaseCmd.Run(); err != nil {
		return fmt.Errorf("rebase failed: %w", err)
	}

	fmt.Printf("%s Rebase completed successfully\n", color.GreenString("✓"))
	return nil
}

func isInWorktree() bool {
	// Check if we're in a worktree by looking for .git file (not directory)
	gitPath, err := os.Stat(".git")
	if err != nil {
		return false
	}

	// If .git is a file (not directory), we're in a worktree
	if !gitPath.IsDir() {
		return true
	}

	// Additional check: if we have worktrees and current dir is not main repo
	cmd := exec.Command("git", "worktree", "list", "--porcelain")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	currentDir, err := os.Getwd()
	if err != nil {
		return false
	}

	lines := strings.Split(string(output), "\n")
	mainRepoPath := ""
	worktreeCount := 0

	for _, line := range lines {
		if strings.HasPrefix(line, "worktree ") {
			worktreePath := strings.TrimPrefix(line, "worktree ")
			worktreeCount++
			if worktreeCount == 1 {
				// First entry is always the main repository
				mainRepoPath = worktreePath
			} else if worktreePath == currentDir {
				// We found current directory in worktree list (and it's not the main repo)
				return true
			}
		}
	}

	// If current directory is the main repository and there are worktrees, we're not in a worktree
	return currentDir != mainRepoPath && worktreeCount > 1
}

func branchExists(branch string) bool {
	cmd := exec.Command("git", "show-ref", "--verify", "--quiet", "refs/heads/"+branch)
	return cmd.Run() == nil
}
