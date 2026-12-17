package cmd

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

func changeArg(id string) (string, error) {
	if err := utils.ValidateChangeID(id); err != nil {
		return "", apperr.Usage("invalid change ID: %v", err)
	}
	return id, nil
}

func addPatchSetFlag(c *cobra.Command) {
	c.Flags().StringP("patchset", "p", "current", "patch set number, or current")
}

func revisionPath(cmd *cobra.Command, change string, rest ...string) (string, error) {
	ps, _ := cmd.Flags().GetString("patchset")
	if ps != "current" {
		if n, err := strconv.Atoi(ps); err != nil || n < 1 {
			return "", apperr.Usage("--patchset must be a positive number or current, got %q", ps)
		}
	}
	return gerrit.Path(append([]string{"changes", change, "revisions", ps}, rest...)...), nil
}

func getRaw(s *session, path string, query url.Values) ([]byte, error) {
	return get(s, gerrit.Request{Method: "GET", Path: path, Query: query})
}

func get(s *session, req gerrit.Request) ([]byte, error) {
	resp, err := s.client.Do(s.ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

// decodeContent reads a file or patch body: base64 normally, or a JSON string
// from servers that answer in JSON anyway.
func decodeContent(body []byte, what string) ([]byte, error) {
	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, `"`) {
		var text string
		if err := json.Unmarshal([]byte(trimmed), &text); err == nil {
			return []byte(text), nil
		}
	}
	out, err := base64.StdEncoding.DecodeString(trimmed)
	if err != nil {
		return nil, apperr.Wrap(apperr.KindOther, err, "%s is not base64", what)
	}
	return out, nil
}

// fileInfo is Gerrit's FileInfo, limited to what the human view shows.
type fileInfo struct {
	Status        string `json:"status"`
	LinesInserted int    `json:"lines_inserted"`
	LinesDeleted  int    `json:"lines_deleted"`
	OldPath       string `json:"old_path"`
	Binary        bool   `json:"binary"`
	SizeDelta     int64  `json:"size_delta"`
}

func baseQuery(cmd *cobra.Command) url.Values {
	q := url.Values{}
	if base, _ := cmd.Flags().GetString("base"); base != "" {
		q.Set("base", base)
	}
	return q
}

var filesCmd = &cobra.Command{
	Use:   "files <change>",
	Short: "List the files a patch set changes",
	Example: `  gerry files 12345
  gerry files 12345 -p 2 --base 1
  gerry files 12345 --json | jq -r 'keys[]'`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		path, err := revisionPath(cmd, change, "files")
		if err != nil {
			return err
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		body, err := getRaw(s, path, baseQuery(cmd))
		if err != nil {
			return err
		}
		if jsonOutput {
			return printRawJSON(body)
		}
		var files map[string]fileInfo
		if err := json.Unmarshal(body, &files); err != nil {
			return apperr.Wrap(apperr.KindOther, err, "decode file list")
		}
		names := sortedFiles(files, true)
		for _, name := range names {
			f := files[name]
			label := name
			if f.OldPath != "" {
				label = f.OldPath + " → " + name
			}
			counts := fmt.Sprintf("+%d -%d", f.LinesInserted, f.LinesDeleted)
			if f.Binary {
				counts = "binary"
			}
			fmt.Fprintf(stdout, "%s %-10s %s\n", fileStatus(f.Status), counts, label)
		}
		return nil
	},
}

func sortedFiles(files map[string]fileInfo, withMagic bool) []string {
	names := make([]string, 0, len(files))
	for name := range files {
		if !withMagic && strings.HasPrefix(name, "/") {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func fileStatus(s string) string {
	switch s {
	case "A":
		return utils.Green("A")
	case "D":
		return utils.Red("D")
	case "R":
		return utils.Yellow("R")
	case "C":
		return utils.Yellow("C")
	case "W":
		return utils.Yellow("W")
	}
	return "M"
}

type diffContent struct {
	AB   []string `json:"ab"`
	A    []string `json:"a"`
	B    []string `json:"b"`
	Skip int      `json:"skip"`
}

type diffMeta struct {
	Name string `json:"name"`
}

type diffInfo struct {
	MetaA      *diffMeta     `json:"meta_a"`
	MetaB      *diffMeta     `json:"meta_b"`
	ChangeType string        `json:"change_type"`
	Binary     bool          `json:"binary"`
	Content    []diffContent `json:"content"`
}

type diffLine struct {
	kind byte
	text string
	a, b int
}

// renderUnified turns Gerrit's DiffInfo into unified diff text with context
// lines of surrounding context.
func renderUnified(file string, d diffInfo, context int) string {
	var sb strings.Builder
	oldName, newName := "a/"+file, "b/"+file
	if d.MetaA == nil || d.ChangeType == "ADDED" {
		oldName = "/dev/null"
	} else if d.MetaA.Name != "" {
		oldName = "a/" + d.MetaA.Name
	}
	if d.MetaB == nil || d.ChangeType == "DELETED" {
		newName = "/dev/null"
	}
	fmt.Fprintf(&sb, "%s\n%s\n", utils.BoldWhite("--- "+oldName), utils.BoldWhite("+++ "+newName))
	if d.Binary {
		sb.WriteString("Binary files differ\n")
		return sb.String()
	}

	var lines []diffLine
	a, b := 1, 1
	for _, c := range d.Content {
		for _, t := range c.AB {
			lines = append(lines, diffLine{' ', t, a, b})
			a++
			b++
		}
		for _, t := range c.A {
			lines = append(lines, diffLine{'-', t, a, b})
			a++
		}
		for _, t := range c.B {
			lines = append(lines, diffLine{'+', t, a, b})
			b++
		}
		if c.Skip > 0 {
			lines = append(lines, diffLine{kind: 's'})
			a += c.Skip
			b += c.Skip
		}
	}

	keep := make([]bool, len(lines))
	for i, l := range lines {
		if l.kind != '-' && l.kind != '+' {
			continue
		}
		keep[i] = true
		for j := i - 1; j >= 0 && j >= i-context && lines[j].kind != 's'; j-- {
			keep[j] = true
		}
		for j := i + 1; j < len(lines) && j <= i+context && lines[j].kind != 's'; j++ {
			keep[j] = true
		}
	}
	for i := 0; i < len(lines); {
		if !keep[i] || lines[i].kind == 's' {
			i++
			continue
		}
		end := i
		for end < len(lines) && keep[end] && lines[end].kind != 's' {
			end++
		}
		hunk := lines[i:end]
		aCount, bCount := 0, 0
		for _, l := range hunk {
			if l.kind != '+' {
				aCount++
			}
			if l.kind != '-' {
				bCount++
			}
		}
		aStart, bStart := hunk[0].a, hunk[0].b
		if aCount == 0 {
			aStart--
		}
		if bCount == 0 {
			bStart--
		}
		fmt.Fprintf(&sb, "%s\n", utils.Cyan(fmt.Sprintf("@@ -%d,%d +%d,%d @@", aStart, aCount, bStart, bCount)))
		for _, l := range hunk {
			text := string(l.kind) + l.text
			switch l.kind {
			case '-':
				text = utils.Red(text)
			case '+':
				text = utils.Green(text)
			}
			sb.WriteString(text + "\n")
		}
		i = end
	}
	return sb.String()
}

var diffCmd = &cobra.Command{
	Use:   "diff <change> [file...]",
	Short: "Show a patch set's diff",
	Long: `Show a patch set's diff as unified text. With no files, shows every file
the patch set changes. --base compares against an earlier patch set.`,
	Example: `  gerry diff 12345
  gerry diff 12345 src/app.ts -U 10
  gerry diff 12345 -p 3 --base 2
  gerry diff 12345 src/app.ts --json`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		if _, err := revisionPath(cmd, change); err != nil {
			return err
		}
		context, _ := cmd.Flags().GetInt("context")
		if context < 0 {
			return apperr.Usage("--context must be 0 or more")
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		files := args[1:]
		if len(files) == 0 {
			path, _ := revisionPath(cmd, change, "files")
			var list map[string]fileInfo
			if err := s.client.Get(s.ctx, path, baseQuery(cmd), &list); err != nil {
				return err
			}
			files = sortedFiles(list, false)
		}

		raw := map[string]json.RawMessage{}
		var out strings.Builder
		for _, file := range files {
			path, _ := revisionPath(cmd, change, "files", file, "diff")
			body, err := getRaw(s, path, baseQuery(cmd))
			if err != nil {
				return err
			}
			if jsonOutput {
				raw[file] = body
				continue
			}
			var d diffInfo
			if err := json.Unmarshal(body, &d); err != nil {
				return apperr.Wrap(apperr.KindOther, err, "decode diff for %s", file)
			}
			out.WriteString(renderUnified(file, d, context))
		}
		if jsonOutput {
			if len(args) == 2 {
				return printRawJSON(raw[files[0]])
			}
			return printJSON(raw)
		}
		_, err = fmt.Fprint(stdout, out.String())
		return err
	},
}

var catCmd = &cobra.Command{
	Use:   "cat <change> <file>",
	Short: "Print a file as it is in a patch set",
	Example: `  gerry cat 12345 src/app.ts
  gerry cat 12345 src/app.ts -p 2
  gerry cat 12345 src/app.ts --parent 1   # the file before the change`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		path, err := revisionPath(cmd, change, "files", args[1], "content")
		if err != nil {
			return err
		}
		q := url.Values{}
		if parent, _ := cmd.Flags().GetInt("parent"); parent > 0 {
			q.Set("parent", strconv.Itoa(parent))
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		body, err := get(s, gerrit.Request{Path: path, Query: q, Accept: "text/plain"})
		if err != nil {
			return err
		}
		content, err := decodeContent(body, "file content")
		if err != nil {
			return err
		}
		if jsonOutput {
			out := map[string]any{"file": args[1]}
			if utf8.Valid(content) {
				out["content"] = string(content)
			} else {
				out["content_base64"] = base64.StdEncoding.EncodeToString(content)
			}
			return printJSON(out)
		}
		_, err = stdout.Write(content)
		return err
	},
}

var patchCmd = &cobra.Command{
	Use:   "patch <change>",
	Short: "Print a patch set as a git-format patch",
	Example: `  gerry patch 12345 > change.patch
  gerry patch 12345 | git apply`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		path, err := revisionPath(cmd, change, "patch")
		if err != nil {
			return err
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		body, err := get(s, gerrit.Request{Path: path, Accept: "text/plain"})
		if err != nil {
			return err
		}
		patch, err := decodeContent(body, "patch")
		if err != nil {
			return err
		}
		if jsonOutput {
			return printJSON(map[string]string{"patch": string(patch)})
		}
		_, err = stdout.Write(patch)
		return err
	},
}

type relatedChange struct {
	Number        int    `json:"_change_number"`
	PatchSet      int    `json:"_revision_number"`
	CurrentPatch  int    `json:"_current_revision_number"`
	Status        string `json:"status"`
	ChangeID      string `json:"change_id"`
	CommitSubject struct {
		Subject string `json:"subject"`
	} `json:"commit"`
}

var relatedCmd = &cobra.Command{
	Use:     "related <change>",
	Short:   "List the changes this one depends on or that depend on it",
	Example: `  gerry related 12345`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		path, err := revisionPath(cmd, change, "related")
		if err != nil {
			return err
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		body, err := getRaw(s, path, nil)
		if err != nil {
			return err
		}
		if jsonOutput {
			return printRawJSON(body)
		}
		var rel struct {
			Changes []relatedChange `json:"changes"`
		}
		if err := json.Unmarshal(body, &rel); err != nil {
			return apperr.Wrap(apperr.KindOther, err, "decode related changes")
		}
		if len(rel.Changes) == 0 {
			fmt.Fprintln(stdout, "No related changes")
			return nil
		}
		for _, c := range rel.Changes {
			marker := " "
			if strconv.Itoa(c.Number) == change {
				marker = "*"
			}
			ps := fmt.Sprintf("ps%d", c.PatchSet)
			if c.CurrentPatch != 0 && c.PatchSet != c.CurrentPatch {
				ps = utils.Yellow(fmt.Sprintf("ps%d/%d", c.PatchSet, c.CurrentPatch))
			}
			fmt.Fprintf(stdout, "%s %-7d %-8s %-8s %s\n", marker, c.Number, ps, c.Status, c.CommitSubject.Subject)
		}
		return nil
	},
}

type changeMessage struct {
	ID       string          `json:"id"`
	Author   *gerrit.Account `json:"author"`
	Date     string          `json:"date"`
	Message  string          `json:"message"`
	Tag      string          `json:"tag"`
	PatchSet int             `json:"_revision_number"`
}

var messagesCmd = &cobra.Command{
	Use:   "messages <change>",
	Short: "Show a change's message history",
	Example: `  gerry messages 12345
  gerry messages 12345 --no-auto -n 5`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		body, err := getRaw(s, gerrit.Path("changes", change, "messages"), nil)
		if err != nil {
			return err
		}
		var raw []json.RawMessage
		var msgs []changeMessage
		if err := json.Unmarshal(body, &raw); err != nil {
			return apperr.Wrap(apperr.KindOther, err, "decode messages")
		}
		if err := json.Unmarshal(body, &msgs); err != nil {
			return apperr.Wrap(apperr.KindOther, err, "decode messages")
		}
		noAuto, _ := cmd.Flags().GetBool("no-auto")
		var keptRaw []json.RawMessage
		var kept []changeMessage
		for i, m := range msgs {
			if noAuto && strings.HasPrefix(m.Tag, "autogenerated:") {
				continue
			}
			kept, keptRaw = append(kept, m), append(keptRaw, raw[i])
		}
		msgs, raw = kept, keptRaw
		if n, _ := cmd.Flags().GetInt("limit"); n > 0 && len(msgs) > n {
			msgs, raw = msgs[len(msgs)-n:], raw[len(raw)-n:]
		}
		if jsonOutput {
			if raw == nil {
				raw = []json.RawMessage{}
			}
			return printJSON(raw)
		}
		for i, m := range msgs {
			if i > 0 {
				fmt.Fprintln(stdout)
			}
			author := "Gerrit"
			if m.Author != nil && m.Author.Name != "" {
				author = m.Author.Name
			}
			fmt.Fprintf(stdout, "%s %s %s\n", utils.BoldWhite(fmt.Sprintf("PS%d", m.PatchSet)), author, utils.Dim(utils.FormatTimeAgo(m.Date)))
			for _, line := range strings.Split(strings.TrimRight(m.Message, "\n"), "\n") {
				fmt.Fprintf(stdout, "  %s\n", line)
			}
		}
		return nil
	},
}

func init() {
	for _, c := range []*cobra.Command{filesCmd, diffCmd, catCmd, patchCmd, relatedCmd} {
		addPatchSetFlag(c)
	}
	filesCmd.Flags().String("base", "", "compare against this patch set instead of the parent")
	diffCmd.Flags().String("base", "", "compare against this patch set instead of the parent")
	diffCmd.Flags().IntP("context", "U", 3, "lines of context around each change")
	catCmd.Flags().Int("parent", 0, "print the file from this parent of the commit instead (1 for the first)")
	messagesCmd.Flags().Bool("no-auto", false, "hide messages Gerrit or bots generated (tag autogenerated:*)")
	messagesCmd.Flags().IntP("limit", "n", 0, "show only the last N messages")
	rootCmd.AddCommand(filesCmd, diffCmd, catCmd, patchCmd, relatedCmd, messagesCmd)
}
