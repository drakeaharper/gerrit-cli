package cmd

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	analyzeStartDate string
	analyzeEndDate   string
	analyzeRepo      string
	analyzeFormat    string
	analyzeOutput    string
	analyzePageSize  int
	analyzeMaxLimit  int
	analyzeTimeout   int
)

var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Analyze merged changes across repositories",
	Long: `Analyze merged changes across all repositories or a specific repository within a date range.
This command fetches all merged changes and generates statistics about contributions,
repositories, and timelines. Supports pagination for large result sets.

Examples:
  # Analyze all repositories for the current year
  gerry analyze --start-date 2025-01-01 --end-date 2025-12-31

  # Analyze a specific repository
  gerry analyze --repo demo/app --start-date 2025-01-01

  # Save output to a file
  gerry analyze --start-date 2025-01-01 --output analysis.md

  # Get JSON output
  gerry analyze --start-date 2025-01-01 --format json --output changes.json

  # Analyze last 30 days in a specific repo
  gerry analyze --repo demo/app --start-date 2025-11-10 --end-date 2025-12-10
`,
	RunE: runAnalyze,
}

func init() {
	analyzeCmd.Flags().StringVarP(&analyzeStartDate, "start-date", "s", "", "Start date (YYYY-MM-DD; default January 1 of this year)")
	analyzeCmd.Flags().StringVarP(&analyzeEndDate, "end-date", "e", "", "End date (YYYY-MM-DD; default today)")
	analyzeCmd.Flags().StringVarP(&analyzeRepo, "repo", "r", "", "Filter by specific repository (project)")
	analyzeCmd.Flags().StringVarP(&analyzeFormat, "format", "f", "markdown", "Output format: markdown, json, csv")
	analyzeCmd.Flags().StringVarP(&analyzeOutput, "output", "o", "", "Output file (default: stdout)")
	analyzeCmd.Flags().IntVar(&analyzePageSize, "page-size", 500, "Number of results per page")
	analyzeCmd.Flags().IntVar(&analyzeMaxLimit, "max-changes", 10000, "Maximum total changes to fetch (safety limit)")
	analyzeCmd.Flags().IntVar(&analyzeTimeout, "timeout", 300, "Request timeout in seconds (default: 300)")
}

type AnalysisData struct {
	StartDate    string          `json:"start_date"`
	EndDate      string          `json:"end_date"`
	Repository   string          `json:"repository,omitempty"`
	GeneratedAt  string          `json:"generated_at"`
	TotalChanges int             `json:"total_changes"`
	Changes      []gerrit.Change `json:"changes"`
}

func runAnalyze(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return apperr.Config("invalid configuration: %v", err)
	}

	now := utils.Now()
	if analyzeStartDate == "" {
		analyzeStartDate = time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	}
	if analyzeEndDate == "" {
		analyzeEndDate = now.Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", analyzeStartDate); err != nil {
		return apperr.Usage("invalid start date format (use YYYY-MM-DD): %v", err)
	}
	if _, err := time.Parse("2006-01-02", analyzeEndDate); err != nil {
		return apperr.Usage("invalid end date format (use YYYY-MM-DD): %v", err)
	}

	utils.Infof("Analyzing changes from %s to %s", analyzeStartDate, analyzeEndDate)
	if analyzeRepo != "" {
		utils.Infof("Repository filter: %s", analyzeRepo)
	} else {
		utils.Info("Analyzing all repositories")
	}

	client, err := newClient(cfg)
	if err != nil {
		return err
	}
	if !cmd.Flags().Changed("timeout") || timeout == 0 {
		client.Timeout = time.Duration(analyzeTimeout) * time.Second
	}
	changes, err := fetchAllChangesWithPagination(cmd.Context(), client)
	if err != nil {
		return fmt.Errorf("failed to fetch changes: %w", err)
	}

	if len(changes) == 0 {
		utils.Info("No changes found in the specified date range")
		return nil
	}

	fmt.Fprintf(stderr, "%s Fetched %d total changes\n", color.GreenString("✓"), len(changes))

	analysisData := AnalysisData{
		StartDate:    analyzeStartDate,
		EndDate:      analyzeEndDate,
		Repository:   analyzeRepo,
		GeneratedAt:  time.Now().Format(time.RFC3339),
		TotalChanges: len(changes),
		Changes:      changes,
	}

	if jsonOutput {
		analyzeFormat = "json"
	}
	var output string
	switch strings.ToLower(analyzeFormat) {
	case "markdown", "md":
		output = generateMarkdownReport(analysisData)
	case "json":
		output = generateJSONReport(analysisData)
	case "csv":
		output = generateCSVReport(analysisData)
	default:
		return fmt.Errorf("unknown format: %s (supported: markdown, json, csv)", analyzeFormat)
	}

	if analyzeOutput != "" {
		if err := utils.WriteFile(analyzeOutput, []byte(output)); err != nil {
			return fmt.Errorf("failed to write output file: %w", err)
		}
		fmt.Printf("%s Report saved to: %s\n", color.GreenString("✓"), analyzeOutput)
	} else {
		fmt.Print(output)
	}
	return nil
}

func fetchAllChangesWithPagination(ctx context.Context, client *gerrit.Client) ([]gerrit.Change, error) {
	queryParts := []string{"status:merged", "after:" + analyzeStartDate, "before:" + analyzeEndDate}
	if analyzeRepo != "" {
		queryParts = append(queryParts, "project:"+analyzeRepo)
	}
	query := strings.Join(queryParts, " ")
	utils.Debugf("Query: %s", query)

	fmt.Fprint(stderr, "Fetching changes...")
	changes, err := gerrit.Paginate(analyzePageSize, analyzeMaxLimit, func(start, n int) ([]gerrit.Change, bool, error) {
		q := url.Values{"q": {query}, "n": {strconv.Itoa(n)}, "S": {strconv.Itoa(start)}, "o": {"DETAILED_ACCOUNTS", "DETAILED_LABELS", "MESSAGES"}}
		var page []gerrit.Change
		if err := client.Get(ctx, "changes/", q, &page); err != nil {
			return nil, false, err
		}
		fmt.Fprintf(stderr, "\rFetching changes... %d so far", start+len(page))
		more := len(page) > 0 && page[len(page)-1].MoreChanges
		return page, more, nil
	})
	fmt.Fprintln(stderr)
	return changes, err
}

func generateMarkdownReport(data AnalysisData) string {
	var sb strings.Builder

	sb.WriteString("# Gerrit Change Analysis\n\n")
	fmt.Fprintf(&sb, "**Analysis Period:** %s to %s\n", data.StartDate, data.EndDate)
	if data.Repository != "" {
		fmt.Fprintf(&sb, "**Repository:** %s\n", data.Repository)
	} else {
		sb.WriteString("**Repository:** All repositories\n")
	}
	fmt.Fprintf(&sb, "**Generated:** %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Fprintf(&sb, "**Total Changes:** %d\n\n", data.TotalChanges)

	if data.Repository == "" {
		sb.WriteString("## Changes by Repository\n\n")
		repoStats := analyzeByRepository(data.Changes)
		sb.WriteString("| Repository | Change Count |\n")
		sb.WriteString("|------------|-------------|\n")
		for _, stat := range repoStats {
			fmt.Fprintf(&sb, "| %s | %d |\n", stat.Name, stat.Count)
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Changes by Author\n\n")
	authorStats := analyzeByAuthor(data.Changes)
	sb.WriteString("| Author | Change Count | Repositories |\n")
	sb.WriteString("|--------|--------------|-------------|\n")
	for _, stat := range authorStats {
		fmt.Fprintf(&sb, "| %s | %d | %d |\n", stat.Name, stat.Count, stat.RepoCount)
	}
	sb.WriteString("\n")

	sb.WriteString("## Timeline Analysis\n\n")
	sb.WriteString("Changes merged per month:\n\n")
	timelineStats := analyzeTimeline(data.Changes)
	sb.WriteString("| Month | Change Count |\n")
	sb.WriteString("|-------|-------------|\n")
	for _, stat := range timelineStats {
		fmt.Fprintf(&sb, "| %s | %d |\n", stat.Name, stat.Count)
	}
	sb.WriteString("\n")

	sb.WriteString("## Top 20 Contributors\n\n")
	sb.WriteString("| Rank | Author | Changes | Repositories |\n")
	sb.WriteString("|------|--------|---------|-------------|\n")
	for i, stat := range authorStats {
		if i >= 20 {
			break
		}
		fmt.Fprintf(&sb, "| %d | %s | %d | %d |\n", i+1, stat.Name, stat.Count, stat.RepoCount)
	}
	sb.WriteString("\n")

	sb.WriteString("---\n")
	sb.WriteString("*Generated by gerry analyze*\n")

	return sb.String()
}

func generateJSONReport(data AnalysisData) string {
	output := map[string]interface{}{
		"metadata": map[string]interface{}{
			"start_date":    data.StartDate,
			"end_date":      data.EndDate,
			"repository":    data.Repository,
			"generated_at":  data.GeneratedAt,
			"total_changes": data.TotalChanges,
		},
		"changes": data.Changes,
		"analysis": map[string]interface{}{
			"by_author":     analyzeByAuthor(data.Changes),
			"by_repository": analyzeByRepository(data.Changes),
			"timeline":      analyzeTimeline(data.Changes),
		},
	}

	jsonBytes, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return fmt.Sprintf("Error generating JSON: %v", err)
	}

	return string(jsonBytes)
}

func generateCSVReport(data AnalysisData) string {
	var sb strings.Builder
	w := csv.NewWriter(&sb)

	_ = w.Write([]string{"change_number", "project", "subject", "owner_name", "owner_email", "status", "created", "updated", "submitted"})

	for _, change := range data.Changes {
		_ = w.Write([]string{
			change.ChangeNumberStr(),
			change.Project,
			change.Subject,
			change.Owner.DisplayName(),
			change.Owner.Email,
			change.Status,
			change.Created,
			change.Updated,
			change.Submitted,
		})
	}

	w.Flush()
	return sb.String()
}

type Statistic struct {
	Name      string `json:"name"`
	Count     int    `json:"count"`
	RepoCount int    `json:"repo_count,omitempty"`
}

func analyzeByRepository(changes []gerrit.Change) []Statistic {
	repoCounts := make(map[string]int)

	for _, change := range changes {
		if change.Project != "" {
			repoCounts[change.Project]++
		}
	}

	var stats []Statistic
	for repo, count := range repoCounts {
		stats = append(stats, Statistic{Name: repo, Count: count})
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Count > stats[j].Count
	})

	return stats
}

func analyzeByAuthor(changes []gerrit.Change) []Statistic {
	authorCounts := make(map[string]int)
	authorRepos := make(map[string]map[string]bool)

	for _, change := range changes {
		author := change.Owner.DisplayName()
		if author == "unknown" {
			continue
		}

		authorCounts[author]++

		if change.Project != "" {
			if authorRepos[author] == nil {
				authorRepos[author] = make(map[string]bool)
			}
			authorRepos[author][change.Project] = true
		}
	}

	var stats []Statistic
	for author, count := range authorCounts {
		stats = append(stats, Statistic{Name: author, Count: count, RepoCount: len(authorRepos[author])})
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Count > stats[j].Count
	})

	return stats
}

func analyzeTimeline(changes []gerrit.Change) []Statistic {
	monthCounts := make(map[string]int)

	for _, change := range changes {
		ts := change.Submitted
		if ts == "" {
			ts = change.Updated
		}

		if ts != "" {
			parts := strings.Split(ts, "T")
			if len(parts) == 0 {
				parts = strings.Split(ts, " ")
			}
			if len(parts) > 0 {
				dateParts := strings.Split(parts[0], "-")
				if len(dateParts) >= 2 {
					monthCounts[dateParts[0]+"-"+dateParts[1]]++
				}
			}
		}
	}

	var stats []Statistic
	for month, count := range monthCounts {
		stats = append(stats, Statistic{Name: month, Count: count})
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Name < stats[j].Name
	})

	return stats
}
