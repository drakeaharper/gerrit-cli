package cmd

import (
	"fmt"
	"net/url"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

func editPath(change string, rest ...string) string {
	return gerrit.Path(append([]string{"changes", change, "edit"}, rest...)...)
}

var editCmd = &cobra.Command{
	Use:   "edit",
	Short: "Change files on a change from the server, without a local checkout",
	Long: `A change edit is a pending patch set you build up on the server: put,
remove, move or restore files and change the commit message, then publish it
as a new patch set or discard it. Only you can see an edit until it is
published.`,
	Example: `  gerry edit put 12345 src/app.ts --from ./app.ts
  echo "fixed" | gerry edit put 12345 NOTES.md
  gerry edit message 12345 -m "Better subject"
  gerry edit show 12345
  gerry edit publish 12345`,
}

var editShowCmd = &cobra.Command{
	Use:   "show <change>",
	Short: "Show the pending edit and the files it changes",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		body, err := getRaw(s, editPath(change), url.Values{"list": {"true"}})
		if err != nil {
			return err
		}
		if jsonOutput {
			if len(body) == 0 {
				return printJSON(map[string]any{})
			}
			return printRawJSON(body)
		}
		if len(body) == 0 {
			fmt.Fprintf(stdout, "No pending edit on %s\n", change)
			return nil
		}
		var edit struct {
			BaseRevision string              `json:"base_revision"`
			Files        map[string]fileInfo `json:"files"`
		}
		if err := decodeInto(body, &edit, "change edit"); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "Edit on %s, based on %s\n", change, utils.Dim(edit.BaseRevision))
		for _, name := range sortedFiles(edit.Files, false) {
			f := edit.Files[name]
			fmt.Fprintf(stdout, "%s %s\n", fileStatus(f.Status), name)
		}
		return nil
	},
}

var editCatCmd = &cobra.Command{
	Use:   "cat <change> <file>",
	Short: "Print a file as it is in the pending edit",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		body, err := get(s, gerrit.Request{Path: editPath(change, args[1]), Accept: "text/plain"})
		if err != nil {
			return err
		}
		content, err := decodeContent(body, "file content")
		if err != nil {
			return err
		}
		_, err = stdout.Write(content)
		return err
	},
}

var editPutCmd = &cobra.Command{
	Use:   "put <change> <file>",
	Short: "Replace or add a file in the pending edit",
	Long:  `Reads the new content from --from, or from stdin when --from is not given.`,
	Example: `  gerry edit put 12345 src/app.ts --from ./app.ts
  printf 'v2\n' | gerry edit put 12345 VERSION`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		change, err := changeArg(args[0])
		if err != nil {
			return err
		}
		from, _ := cmd.Flags().GetString("from")
		if from == "" {
			from = "-"
		}
		data, err := readInput(from)
		if err != nil {
			return err
		}
		s, err := newSession(cmd)
		if err != nil {
			return err
		}
		req := gerrit.Request{Method: "PUT", Path: editPath(change, args[1]), RawBody: data, ContentType: "application/octet-stream"}
		if _, err := s.client.Do(s.ctx, req); err != nil {
			return err
		}
		return done(map[string]any{"change": change, "file": args[1], "bytes": len(data)}, "Put %s in the edit on %s (%d bytes)", args[1], change, len(data))
	},
}

func editWrite(use, short string, nargs int, build func(change string, args []string) (gerrit.Request, string, error)) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.ExactArgs(nargs),
		RunE: func(cmd *cobra.Command, args []string) error {
			change, err := changeArg(args[0])
			if err != nil {
				return err
			}
			req, msg, err := build(change, args[1:])
			if err != nil {
				return err
			}
			if req.Body == nil && req.Method != "DELETE" {
				req.Body = map[string]any{}
			}
			if f := cmd.Flags().Lookup("message"); f != nil {
				m := f.Value.String()
				if m == "" {
					return apperr.Usage("--message is required")
				}
				req.Body = map[string]string{"message": m}
			}
			if f := cmd.Flags().Lookup("notify"); f != nil {
				n, err := notifyFlag(cmd)
				if err != nil {
					return err
				}
				if n != "" {
					req.Body = map[string]string{"notify": n}
				}
			}
			s, err := newSession(cmd)
			if err != nil {
				return err
			}
			if _, err := s.client.Do(s.ctx, req); err != nil {
				return err
			}
			return done(map[string]any{"change": change}, "%s", msg)
		},
	}
}

var (
	editRmCmd = editWrite("rm <change> <file>", "Delete a file in the pending edit", 2, func(change string, a []string) (gerrit.Request, string, error) {
		return gerrit.Request{Method: "DELETE", Path: editPath(change, a[0])}, fmt.Sprintf("Deleted %s in the edit on %s", a[0], change), nil
	})
	editMvCmd = editWrite("mv <change> <old-path> <new-path>", "Rename a file in the pending edit", 3, func(change string, a []string) (gerrit.Request, string, error) {
		return gerrit.Request{Method: "POST", Path: editPath(change), Body: map[string]string{"old_path": a[0], "new_path": a[1]}},
			fmt.Sprintf("Moved %s to %s in the edit on %s", a[0], a[1], change), nil
	})
	editRestoreCmd = editWrite("restore <change> <file>", "Undo the edit's changes to a file", 2, func(change string, a []string) (gerrit.Request, string, error) {
		return gerrit.Request{Method: "POST", Path: editPath(change), Body: map[string]string{"restore_path": a[0]}},
			fmt.Sprintf("Restored %s in the edit on %s", a[0], change), nil
	})
	editMessageCmd = editWrite("message <change>", "Change the commit message in the pending edit", 1, func(change string, _ []string) (gerrit.Request, string, error) {
		return gerrit.Request{Method: "PUT", Path: gerrit.Path("changes", change, "edit:message")}, fmt.Sprintf("Updated the commit message in the edit on %s", change), nil
	})
	editPublishCmd = editWrite("publish <change>", "Publish the pending edit as a new patch set", 1, func(change string, _ []string) (gerrit.Request, string, error) {
		return gerrit.Request{Method: "POST", Path: gerrit.Path("changes", change, "edit:publish")}, fmt.Sprintf("Published the edit on %s as a new patch set", change), nil
	})
	editRebaseCmd = editWrite("rebase <change>", "Rebase the pending edit onto the latest patch set", 1, func(change string, _ []string) (gerrit.Request, string, error) {
		return gerrit.Request{Method: "POST", Path: gerrit.Path("changes", change, "edit:rebase")}, fmt.Sprintf("Rebased the edit on %s", change), nil
	})
	editDiscardCmd = editWrite("discard <change>", "Throw away the pending edit", 1, func(change string, _ []string) (gerrit.Request, string, error) {
		return gerrit.Request{Method: "DELETE", Path: editPath(change)}, fmt.Sprintf("Discarded the edit on %s", change), nil
	})
)

func init() {
	editPutCmd.Flags().String("from", "", "local file to upload (default stdin)")
	editMessageCmd.Flags().StringP("message", "m", "", "the full new commit message")
	editPublishCmd.Flags().String("notify", "", "who to email: NONE, OWNER, OWNER_REVIEWERS or ALL")
	editCmd.AddCommand(editShowCmd, editCatCmd, editPutCmd, editRmCmd, editMvCmd, editRestoreCmd, editMessageCmd, editPublishCmd, editRebaseCmd, editDiscardCmd)
	rootCmd.AddCommand(editCmd)
}
