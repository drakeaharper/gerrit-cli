package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/AlecAivazis/survey/v2"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var (
	jsonOutput bool
	dryRun     bool
	noInput    bool
	timeout    time.Duration
)

var (
	stdout io.Writer = os.Stdout
	stderr io.Writer = os.Stderr
	stdin  io.Reader = os.Stdin
)

var interactive = func() bool {
	return isatty.IsTerminal(os.Stdin.Fd()) && isatty.IsTerminal(os.Stdout.Fd())
}

func canPrompt() bool { return !noInput && !jsonOutput && interactive() }

// needInput fails when a prompt cannot run, naming the flag that would supply
// the value.
func needInput(flag string) error {
	if canPrompt() {
		return nil
	}
	return apperr.Usage("%s is required when not running in a terminal", flag)
}

// ask runs an interactive prompt, or fails naming flag when it cannot.
func ask(p survey.Prompt, response any, flag string, opts ...survey.AskOpt) error {
	if err := needInput(flag); err != nil {
		return err
	}
	if err := survey.AskOne(p, response, opts...); err != nil {
		return apperr.Wrap(apperr.KindUsage, err, "canceled")
	}
	return nil
}

// confirm asks before an action that cannot be undone. --yes or --dry-run
// skips the question; without a terminal --yes is required.
func confirm(cmd *cobra.Command, question string) error {
	if yes, _ := cmd.Flags().GetBool("yes"); yes || dryRun {
		return nil
	}
	ok := false
	if err := ask(&survey.Confirm{Message: question}, &ok, "--yes"); err != nil {
		return err
	}
	if !ok {
		return apperr.Usage("canceled")
	}
	return nil
}

// session holds what most commands need: the loaded config, a client with the
// global flags applied, and a context.
type session struct {
	cfg    *config.Config
	client *gerrit.Client
	rest   *gerrit.RESTClient
	ctx    context.Context
}

func newSession(cmd *cobra.Command) (*session, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	client, err := newClient(cfg)
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	if cmd != nil && cmd.Context() != nil {
		ctx = cmd.Context()
	}
	return &session{cfg: cfg, client: client, rest: gerrit.WrapClient(client, ctx), ctx: ctx}, nil
}

func loadConfig() (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, apperr.Wrap(apperr.KindConfig, err, "invalid configuration")
	}
	return cfg, nil
}

func newClient(cfg *config.Config) (*gerrit.Client, error) {
	client, err := gerrit.ClientFromConfig(cfg)
	if err != nil {
		return nil, err
	}
	client.DryRun = dryRun
	client.DryRunOut = stderr
	if timeout > 0 {
		client.Timeout = timeout
	}
	client.Debugf = utils.Debugf
	return client, nil
}

// restClient returns the older call-shape client, with global flags applied.
func restClient(cfg *config.Config) *gerrit.RESTClient {
	client, err := newClient(cfg)
	if err != nil {
		return gerrit.FailedClient(err)
	}
	return gerrit.WrapClient(client, context.Background())
}

func jsonEncoder(w io.Writer) *json.Encoder {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc
}

func printJSON(v any) error { return jsonEncoder(stdout).Encode(v) }

// done reports a completed write. In JSON mode it prints result; in a dry run
// it says nothing was sent.
func done(result any, format string, args ...any) error {
	if jsonOutput {
		if dryRun {
			return printJSON(map[string]any{"dry_run": true})
		}
		return printJSON(result)
	}
	msg := fmt.Sprintf(format, args...)
	if dryRun {
		fmt.Fprintf(stdout, "dry run, nothing sent: %s\n", msg)
		return nil
	}
	fmt.Fprintf(stdout, "%s %s\n", utils.Green("✓"), msg)
	return nil
}

// printRawJSON indents a Gerrit response body as-is, so field names stay
// Gerrit's own.
func printRawJSON(body []byte) error {
	var buf bytes.Buffer
	if err := json.Indent(&buf, bytes.TrimSpace(body), "", "  "); err != nil {
		return apperr.Wrap(apperr.KindOther, err, "Gerrit returned invalid JSON")
	}
	buf.WriteByte('\n')
	_, err := stdout.Write(buf.Bytes())
	return err
}

// resetFlags puts every flag back to its default, so the command tree can run
// again in the same process (tests and the MCP server do this).
func resetFlags(c *cobra.Command) {
	reset := func(f *pflag.Flag) {
		if sv, ok := f.Value.(pflag.SliceValue); ok {
			_ = sv.Replace(nil)
		} else {
			_ = f.Value.Set(f.DefValue)
		}
		f.Changed = false
	}
	c.Flags().VisitAll(reset)
	c.PersistentFlags().VisitAll(reset)
	for _, sub := range c.Commands() {
		resetFlags(sub)
	}
}
