// Package docgen writes the command reference (Markdown) and man pages from
// the cobra command tree, so both stay in step with the binary.
package docgen

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
)

// manDate is fixed so regenerating the pages does not change them.
var manDate = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// Write regenerates mdDir and manDir from root, removing stale files.
func Write(root *cobra.Command, mdDir, manDir string) error {
	// cobra adds these lazily on Execute; add them now so the output is the
	// same whether or not the tree has run.
	root.InitDefaultHelpCmd()
	root.InitDefaultCompletionCmd()
	disableAutoGenTag(root)
	for _, dir := range []string{mdDir, manDir} {
		if err := os.RemoveAll(dir); err != nil {
			return err
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	if err := doc.GenMarkdownTree(root, mdDir); err != nil {
		return err
	}
	header := &doc.GenManHeader{Title: "GERRY", Section: "1", Source: "gerry", Manual: "User Commands", Date: &manDate}
	if err := doc.GenManTree(root, header, manDir); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(mdDir, "README.md"), []byte(index(root)), 0o644)
}

func disableAutoGenTag(c *cobra.Command) {
	c.DisableAutoGenTag = true
	for _, sub := range c.Commands() {
		disableAutoGenTag(sub)
	}
}

// index lists every command on one page.
func index(root *cobra.Command) string {
	type row struct{ path, line string }
	var rows []row
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		for _, sub := range c.Commands() {
			if !sub.IsAvailableCommand() || sub.IsAdditionalHelpTopicCommand() {
				continue
			}
			file := strings.ReplaceAll(sub.CommandPath(), " ", "_") + ".md"
			rows = append(rows, row{sub.CommandPath(), fmt.Sprintf("| [`%s`](%s) | %s |", sub.CommandPath(), file, sub.Short)})
			walk(sub)
		}
	}
	walk(root)
	sort.Slice(rows, func(i, j int) bool { return rows[i].path < rows[j].path })
	var sb strings.Builder
	sb.WriteString("# gerry command reference\n\n")
	sb.WriteString("Generated from the binary by `go run ./cmd/gendocs`; do not edit by hand.\n")
	sb.WriteString("`go test ./internal/cmd` fails when these pages are out of date.\n\n")
	sb.WriteString("| Command | What it does |\n|---|---|\n")
	for _, r := range rows {
		sb.WriteString(r.line + "\n")
	}
	return sb.String()
}
