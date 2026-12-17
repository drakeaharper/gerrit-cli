package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

var savedCmd = &cobra.Command{
	Use:   "saved",
	Short: "Name Gerrit queries you run often",
	Long: `Saved searches live in the config file under saved_searches. Run one
with 'gerry search --saved NAME', adding more terms after it if needed.`,
	Example: `  gerry saved add mine-ui "owner:self status:open project:demo/app"
  gerry search --saved mine-ui is:wip
  gerry saved
  gerry saved rm mine-ui`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig()
		if err != nil {
			return err
		}
		if jsonOutput {
			out := cfg.SavedSearches
			if out == nil {
				out = map[string]string{}
			}
			return printJSON(out)
		}
		if len(cfg.SavedSearches) == 0 {
			fmt.Fprintln(stdout, "No saved searches. Add one with 'gerry saved add NAME QUERY'.")
			return nil
		}
		names := make([]string, 0, len(cfg.SavedSearches))
		for n := range cfg.SavedSearches {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			row("%-20s %s", n, cfg.SavedSearches[n])
		}
		return nil
	},
}

var savedAddCmd = &cobra.Command{
	Use:   "add <name> <query...>",
	Short: "Save a query under a name (replaces one with the same name)",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig()
		if err != nil {
			return err
		}
		if cfg.SavedSearches == nil {
			cfg.SavedSearches = map[string]string{}
		}
		query := strings.Join(args[1:], " ")
		cfg.SavedSearches[args[0]] = query
		if err := config.Save(cfg); err != nil {
			return err
		}
		return done(map[string]string{"name": args[0], "query": query}, "Saved %s: %s", args[0], query)
	},
}

var savedRmCmd = &cobra.Command{
	Use:     "rm <name>",
	Aliases: []string{"remove"},
	Short:   "Forget a saved query",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig()
		if err != nil {
			return err
		}
		if _, ok := cfg.SavedSearches[args[0]]; !ok {
			return apperr.New(apperr.KindNotFound, "no saved search named %q", args[0])
		}
		delete(cfg.SavedSearches, args[0])
		if err := config.Save(cfg); err != nil {
			return err
		}
		return done(map[string]string{"name": args[0]}, "Removed saved search %s", args[0])
	},
}

// savedQuery expands --saved NAME and appends any extra terms.
func savedQuery(cfg *config.Config, name string, extra []string) (string, error) {
	q, ok := cfg.SavedSearches[name]
	if !ok {
		names := make([]string, 0, len(cfg.SavedSearches))
		for n := range cfg.SavedSearches {
			names = append(names, n)
		}
		sort.Strings(names)
		return "", apperr.Usage("no saved search named %q (have: %s)", name, orNone(names))
	}
	return strings.TrimSpace(q + " " + strings.Join(extra, " ")), nil
}

// watchSleep is swapped in tests.
var watchSleep = func(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

type watchState struct {
	Number      int    `json:"_number"`
	Status      string `json:"status"`
	Updated     string `json:"updated"`
	Submittable bool   `json:"submittable"`
	Labels      map[string]struct {
		All []struct {
			Value *int `json:"value"`
		} `json:"all"`
	} `json:"labels"`
	Revisions map[string]struct {
		Number int `json:"_number"`
	} `json:"revisions"`
	CurrentRevision string `json:"current_revision"`
}

// labelVote is the lowest negative vote on a label, else the highest, and
// whether anyone voted.
func (w watchState) labelVote(label string) (int, bool) {
	lo, hi, voted := 0, 0, false
	for _, v := range w.Labels[label].All {
		if v.Value == nil || *v.Value == 0 {
			continue
		}
		voted = true
		lo, hi = min(lo, *v.Value), max(hi, *v.Value)
	}
	if lo < 0 {
		return lo, voted
	}
	return hi, voted
}

func (w watchState) summary() string {
	parts := []string{w.Status, fmt.Sprintf("PS%d", w.Revisions[w.CurrentRevision].Number)}
	labels := make([]string, 0, len(w.Labels))
	for name := range w.Labels {
		labels = append(labels, name)
	}
	sort.Strings(labels)
	for _, name := range labels {
		if v, ok := w.labelVote(name); ok {
			parts = append(parts, name+formatVote(v))
		}
	}
	if w.Submittable {
		parts = append(parts, "submittable")
	}
	return strings.Join(parts, " ")
}

var watchConditions = []string{"verified", "merged", "submittable", "change"}

var watchCmd = &cobra.Command{
	Use:   "watch <change>",
	Short: "Wait until a change is verified, merged, submittable, or changes at all",
	Long: `Poll a change until a condition holds, printing a line each time its state
changes. Exits 0 when the condition is met, 7 if the change is abandoned (or
merged while waiting for something else), and 9 after --max-wait.

  verified     a Verified vote (any value) on the current patch set
  merged       the change is merged
  submittable  Gerrit says it can be submitted
  change       anything about it changes (new patch set, vote, message)`,
	Example: `  gerry watch 12345 --until verified && gerry failures 12345
  gerry watch 12345 --until merged --interval 2m --max-wait 2h`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		until, _ := cmd.Flags().GetString("until")
		valid := false
		for _, c := range watchConditions {
			valid = valid || c == until
		}
		if !valid {
			return apperr.Usage("--until must be one of %s", strings.Join(watchConditions, ", "))
		}
		interval, _ := cmd.Flags().GetDuration("interval")
		limit, _ := cmd.Flags().GetDuration("max-wait")
		if interval < time.Second {
			return apperr.Usage("--interval must be at least 1s")
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		ctx := s.ctx
		if limit > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, limit)
			defer cancel()
		}
		q := url.Values{"o": {"DETAILED_LABELS", "CURRENT_REVISION", "SUBMITTABLE"}}
		var first, last string
		for {
			var w watchState
			body, err := getRaw(s, gerrit.Path("changes", change), q)
			if err != nil {
				return err
			}
			if err := json.Unmarshal(body, &w); err != nil {
				return apperr.Wrap(apperr.KindOther, err, "decode change")
			}
			line := w.summary()
			if line != last && !jsonOutput {
				fmt.Fprintf(stdout, "%s %s %s\n", utils.Dim(utils.Now().Format("15:04:05")), change, line)
			}
			last = line
			if first == "" {
				first = w.Updated
			}
			_, verified := w.labelVote("Verified")
			met := map[string]bool{
				"verified":    verified,
				"merged":      w.Status == "MERGED",
				"submittable": w.Submittable,
				"change":      w.Updated != first,
			}[until]
			if met {
				if jsonOutput {
					return printRawJSON(body)
				}
				return nil
			}
			if w.Status == "ABANDONED" || (w.Status == "MERGED" && until != "merged") {
				return apperr.New(apperr.KindConflict, "change %s is %s; it will not become %s", change, strings.ToLower(w.Status), until)
			}
			if err := watchSleep(ctx, interval); err != nil {
				return apperr.New(apperr.KindNetwork, "timed out after %s waiting for %s to be %s", limit, change, until)
			}
		}
	},
}

func init() {
	searchCmd.Flags().String("saved", "", "run a saved search (see 'gerry saved'), adding any other terms")
	watchCmd.Flags().String("until", "verified", "condition: "+strings.Join(watchConditions, ", "))
	watchCmd.Flags().Duration("interval", 30*time.Second, "time between checks")
	watchCmd.Flags().Duration("max-wait", time.Hour, "give up after this long (0 waits forever)")
	savedCmd.AddCommand(savedAddCmd, savedRmCmd)
	rootCmd.AddCommand(savedCmd, watchCmd)
}
