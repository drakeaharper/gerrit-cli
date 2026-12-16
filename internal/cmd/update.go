package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

const modulePath = "github.com/drakeaharper/gerrit-cli"

var skipPull bool

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update gerry from its source checkout",
	Long: `Pull the gerry source checkout you are in, rebuild it, and install the new
binary where gerry is installed now.

It refuses to run outside a gerry checkout, to pull over uncommitted
changes, and to replace a file at the install path that is not gerry.
--dry-run shows what it would do.`,
	Example: `  cd ~/code/gerrit-cli && gerry update
  gerry update --skip-pull --dry-run`,
	Args: cobra.NoArgs,
	RunE: runUpdate,
}

func init() {
	updateCmd.Flags().BoolVar(&skipPull, "skip-pull", false, "rebuild the checkout as it is, without git pull")
}

// checkGerryCheckout confirms dir is a git checkout of this module.
func checkGerryCheckout(dir string) error {
	f, err := os.Open(filepath.Join(dir, "go.mod"))
	if err != nil {
		return apperr.Usage("no go.mod here; run 'gerry update' from the gerry source checkout")
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if mod, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "module "); ok {
			if strings.TrimSpace(mod) != modulePath {
				return apperr.Usage("this checkout is %s, not gerry (%s)", mod, modulePath)
			}
			if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
				return apperr.Usage("%s is not a git checkout", dir)
			}
			return nil
		}
	}
	return apperr.Usage("go.mod has no module line")
}

// checkReplaceable refuses to overwrite a file that does not answer like
// gerry, so a typo in PATH cannot clobber another program.
func checkReplaceable(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}
	out, err := exec.Command(path, "version").Output()
	if err != nil || !strings.HasPrefix(string(out), "gerry version") {
		return apperr.New(apperr.KindConflict, "%s exists and is not gerry; move it away or install by hand", path)
	}
	return nil
}

// installAtomic copies src next to dst and renames it into place. Writing
// over a running Mach-O in place breaks its code signature on macOS.
func installAtomic(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	tmp := dst + ".new"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

func binaryVersion(path string) string {
	out, err := exec.Command(path, "version").Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(strings.TrimPrefix(string(out), "gerry version "))
}

func runUpdate(cmd *cobra.Command, args []string) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	if err := checkGerryCheckout(dir); err != nil {
		return err
	}
	if !skipPull {
		status, err := exec.Command("git", "status", "--porcelain").Output()
		if err != nil {
			return apperr.Wrap(apperr.KindOther, err, "git status")
		}
		if len(strings.TrimSpace(string(status))) > 0 {
			return apperr.New(apperr.KindConflict, "the checkout has uncommitted changes; commit or stash them, or pass --skip-pull to build it as it is")
		}
	}
	target, err := getInstallPath()
	if err != nil {
		return err
	}
	if err := checkReplaceable(target); err != nil {
		return err
	}
	built := filepath.Join(dir, "bin", "gerry")
	if runtime.GOOS == "windows" {
		built += ".exe"
	}

	if dryRun {
		steps := []string{}
		if !skipPull {
			steps = append(steps, "git pull --ff-only")
		}
		steps = append(steps, "make build", "install "+built+" to "+target)
		return done(map[string]any{"steps": steps, "target": target}, "would run: %s", strings.Join(steps, "; "))
	}

	old := binaryVersion(target)
	if !skipPull {
		if err := runStep("git", "pull", "--ff-only"); err != nil {
			return apperr.Wrap(apperr.KindOther, err, "git pull")
		}
	}
	if err := runStep("make", "build"); err != nil {
		return apperr.Wrap(apperr.KindOther, err, "build")
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	if err := installAtomic(built, target); err != nil {
		return apperr.Wrap(apperr.KindOther, err, "install to %s", target)
	}
	if !strings.HasPrefix(target, "/usr/local/bin") && !onPath(filepath.Dir(target)) {
		fmt.Fprintf(stderr, "%s %s is not on your PATH\n", utils.Yellow("note:"), filepath.Dir(target))
	}
	return done(map[string]string{"from": old, "to": binaryVersion(target), "path": target},
		"Updated gerry %s -> %s at %s", old, binaryVersion(target), target)
}

func runStep(name string, args ...string) error {
	fmt.Fprintf(stderr, "%s %s\n", name, strings.Join(args, " "))
	c := exec.Command(name, args...)
	c.Stdout, c.Stderr = stderr, stderr
	return c.Run()
}

func onPath(dir string) bool {
	for _, p := range filepath.SplitList(os.Getenv("PATH")) {
		if filepath.Clean(p) == filepath.Clean(dir) {
			return true
		}
	}
	return false
}

func isWritable(path string) bool {
	testFile := filepath.Join(path, ".gerry-test")
	file, err := os.Create(testFile)
	if err != nil {
		return false
	}
	_ = file.Close()
	_ = os.Remove(testFile)
	return true
}

func getInstallPath() (string, error) {
	if isWritable("/usr/local/bin") {
		return "/usr/local/bin/gerry", nil
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, "bin", "gerry"), nil
}
