package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

// getter describes a read command: how to build its request from args and
// flags, and an optional human view. Without one, JSON is the human view too.
type getter struct {
	use, short, example string
	args                cobra.PositionalArgs
	path                func(args []string) string
	query               func(cmd *cobra.Command, args []string) url.Values
	accept              string
	anonymous           bool
	// resolve rewrites args before the request, using the server.
	resolve func(s *session, args []string) ([]string, error)
	human   func(body []byte) error
	flags   func(c *cobra.Command)
}

func (g getter) command() *cobra.Command {
	c := &cobra.Command{
		Use:     g.use,
		Short:   g.short,
		Example: g.example,
		Args:    g.args,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(cmd)
			if err != nil {
				return err
			}
			if g.resolve != nil {
				if args, err = g.resolve(s, args); err != nil {
					return err
				}
			}
			req := gerrit.Request{Path: g.path(args), Accept: g.accept, Anonymous: g.anonymous}
			if g.query != nil {
				req.Query = g.query(cmd, args)
			}
			body, err := get(s, req)
			if err != nil {
				return err
			}
			if g.human != nil && !jsonOutput {
				return g.human(body)
			}
			if len(body) == 0 {
				return printJSON(map[string]any{})
			}
			if !json.Valid(body) {
				_, err := stdout.Write(body)
				return err
			}
			return printRawJSON(body)
		},
	}
	if g.flags != nil {
		g.flags(c)
	}
	return c
}

func listQuery(extra ...string) func(cmd *cobra.Command, args []string) url.Values {
	return func(cmd *cobra.Command, args []string) url.Values {
		q := url.Values{}
		if n, _ := cmd.Flags().GetInt("limit"); n > 0 {
			q.Set("n", strconv.Itoa(n))
		}
		if m, _ := cmd.Flags().GetString("match"); m != "" {
			q.Set("m", m)
		}
		for i := 0; i+1 < len(extra); i += 2 {
			q.Set(extra[i], extra[i+1])
		}
		return q
	}
}

func listFlags(c *cobra.Command) {
	c.Flags().IntP("limit", "n", 0, "most results to return")
	c.Flags().StringP("match", "m", "", "only names containing this text")
}

// printNamed prints Gerrit's name-keyed maps (projects, groups, plugins).
func printNamed(field string) func(body []byte) error {
	return func(body []byte) error {
		var m map[string]map[string]any
		if err := decodeInto(body, &m, "list"); err != nil {
			return err
		}
		names := make([]string, 0, len(m))
		for name := range m {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			desc, _ := m[name][field].(string)
			desc, _, _ = strings.Cut(desc, "\n")
			row("%-40s %s", name, utils.Dim(desc))
		}
		return nil
	}
}

// row prints one table line without trailing padding.
func row(format string, args ...any) {
	fmt.Fprintln(stdout, strings.TrimRight(fmt.Sprintf(format, args...), " "))
}

func printRefs(body []byte) error {
	var refs []struct {
		Ref      string `json:"ref"`
		Revision string `json:"revision"`
	}
	if err := decodeInto(body, &refs, "refs"); err != nil {
		return err
	}
	for _, r := range refs {
		name := strings.TrimPrefix(strings.TrimPrefix(r.Ref, "refs/heads/"), "refs/tags/")
		fmt.Fprintf(stdout, "%-40s %s\n", name, utils.Dim(shortSHA(r.Revision)))
	}
	return nil
}

func printAccounts(body []byte) error {
	var list []gerrit.Account
	if err := decodeInto(body, &list, "accounts"); err != nil {
		return err
	}
	for _, a := range list {
		row("%-10d %-28s %s", a.AccountID, a.DisplayName(), utils.Dim(a.Email))
	}
	return nil
}

func accountArg(args []string) string {
	if len(args) == 0 {
		return "self"
	}
	return args[0]
}

var (
	projectCmd = &cobra.Command{Use: "project", Short: "Read projects: list, config, access, labels, files"}
	branchCmd  = &cobra.Command{Use: "branch", Short: "List, show, create and delete branches"}
	tagCmd     = &cobra.Command{Use: "tag", Short: "List, show, create and delete tags"}
	accountCmd = &cobra.Command{Use: "account", Short: "Read accounts: yours by default"}
	groupCmd   = &cobra.Command{Use: "group", Short: "Read groups and their members"}
	serverCmd  = &cobra.Command{Use: "server", Short: "Read the server's version, config and capabilities"}
	pluginCmd  = &cobra.Command{Use: "plugin", Short: "List installed plugins (needs admin on most servers)"}
	docsCmd    = &cobra.Command{Use: "docs", Short: "Search the server's documentation"}
)

func projectPath(name string, rest ...string) string {
	return gerrit.Path(append([]string{"projects", name}, rest...)...)
}

var resourceGetters = map[*cobra.Command][]getter{
	projectCmd: {
		{use: "list", short: "List projects you can see", example: "  gerry project list -p demo/ -n 20",
			args: cobra.NoArgs, path: func([]string) string { return "projects/" },
			query: func(cmd *cobra.Command, args []string) url.Values {
				q := listQuery("d", "")(cmd, args)
				if p, _ := cmd.Flags().GetString("prefix"); p != "" {
					q.Set("p", p)
				}
				if t, _ := cmd.Flags().GetString("type"); t != "" {
					q.Set("type", strings.ToUpper(t))
				}
				return q
			},
			human: printNamed("description"),
			flags: func(c *cobra.Command) {
				listFlags(c)
				c.Flags().StringP("prefix", "p", "", "only projects starting with this")
				c.Flags().String("type", "", "CODE, PERMISSIONS or ALL")
			}},
		{use: "show <project>", short: "Show a project", args: cobra.ExactArgs(1), path: func(a []string) string { return projectPath(a[0]) }},
		{use: "config <project>", short: "Show a project's configuration", args: cobra.ExactArgs(1), path: func(a []string) string { return projectPath(a[0], "config") }},
		{use: "access <project>", short: "Show a project's access rights", args: cobra.ExactArgs(1), path: func(a []string) string { return projectPath(a[0], "access") }},
		{use: "check-access <project>", short: "Check whether an account can use a ref or permission",
			example: "  gerry project check-access demo/app --account alex --ref refs/heads/main --permission push",
			args:    cobra.ExactArgs(1), path: func(a []string) string { return projectPath(a[0], "check.access") },
			query: func(cmd *cobra.Command, _ []string) url.Values {
				q := url.Values{}
				for flag, param := range map[string]string{"account": "account", "ref": "ref", "permission": "perm"} {
					if v, _ := cmd.Flags().GetString(flag); v != "" {
						q.Set(param, v)
					}
				}
				return q
			},
			flags: func(c *cobra.Command) {
				c.Flags().String("account", "self", "account to check")
				c.Flags().String("ref", "", "ref to check, such as refs/heads/main")
				c.Flags().String("permission", "", "permission to check, such as push or submit")
			}},
		{use: "children <project>", short: "List a project's child projects", args: cobra.ExactArgs(1), path: func(a []string) string { return projectPath(a[0], "children") + "/" }},
		{use: "labels <project>", short: "List the review labels a project defines", args: cobra.ExactArgs(1),
			path: func(a []string) string { return projectPath(a[0], "labels") + "/" },
			query: func(cmd *cobra.Command, _ []string) url.Values {
				if inh, _ := cmd.Flags().GetBool("inherited"); inh {
					return url.Values{"inherited": {"true"}}
				}
				return nil
			},
			flags: func(c *cobra.Command) { c.Flags().Bool("inherited", false, "include labels from parent projects") }},
		{use: "dashboards <project>", short: "List a project's dashboards", args: cobra.ExactArgs(1), path: func(a []string) string { return projectPath(a[0], "dashboards") + "/" }},
		{use: "commit <project> <commit-or-branch>", short: "Show a commit in a project", args: cobra.ExactArgs(2),
			resolve: resolveCommit, path: func(a []string) string { return projectPath(a[0], "commits", a[1]) }},
		{use: "cat <project> <commit-or-branch> <file>", short: "Print a file from a commit in a project",
			example: "  gerry project cat demo/app main README.md",
			args:    cobra.ExactArgs(3), accept: "text/plain", resolve: resolveCommit,
			path: func(a []string) string { return projectPath(a[0], "commits", a[1], "files", a[2], "content") },
			human: func(body []byte) error {
				content, err := decodeContent(body, "file content")
				if err != nil {
					return err
				}
				_, err = stdout.Write(content)
				return err
			}},
	},
	branchCmd: {
		{use: "list <project>", short: "List branches", example: "  gerry branch list demo/app -m release",
			args: cobra.ExactArgs(1), path: func(a []string) string { return projectPath(a[0], "branches") + "/" },
			query: listQuery(), human: printRefs, flags: listFlags},
		{use: "show <project> <branch>", short: "Show a branch", args: cobra.ExactArgs(2), path: func(a []string) string { return projectPath(a[0], "branches", a[1]) }},
	},
	tagCmd: {
		{use: "list <project>", short: "List tags", args: cobra.ExactArgs(1), path: func(a []string) string { return projectPath(a[0], "tags") + "/" },
			query: listQuery(), human: printRefs, flags: listFlags},
		{use: "show <project> <tag>", short: "Show a tag", args: cobra.ExactArgs(2), path: func(a []string) string { return projectPath(a[0], "tags", a[1]) }},
	},
	accountCmd: {
		{use: "show [account]", short: "Show an account (yours by default)", args: cobra.MaximumNArgs(1),
			path: func(a []string) string { return gerrit.Path("accounts", accountArg(a), "detail") }},
		{use: "query <query>", short: "Search accounts", example: `  gerry account query "name:alex" -n 5`, args: cobra.ExactArgs(1),
			path: func([]string) string { return "accounts/" },
			query: func(cmd *cobra.Command, a []string) url.Values {
				q := url.Values{"q": {a[0]}, "o": {"DETAILS"}}
				if n, _ := cmd.Flags().GetInt("limit"); n > 0 {
					q.Set("n", strconv.Itoa(n))
				}
				return q
			},
			human: printAccounts,
			flags: func(c *cobra.Command) { c.Flags().IntP("limit", "n", 25, "most results to return") }},
		{use: "groups [account]", short: "List the groups an account is in", args: cobra.MaximumNArgs(1),
			path:  func(a []string) string { return gerrit.Path("accounts", accountArg(a), "groups") + "/" },
			human: printGroupArray},
		{use: "capabilities [account]", short: "List an account's global capabilities", args: cobra.MaximumNArgs(1),
			path: func(a []string) string { return gerrit.Path("accounts", accountArg(a), "capabilities") }},
		{use: "prefs [account]", short: "Show an account's preferences", args: cobra.MaximumNArgs(1),
			path: func(a []string) string { return gerrit.Path("accounts", accountArg(a), "preferences") }},
		{use: "watched [account]", short: "List the projects an account watches", args: cobra.MaximumNArgs(1),
			path: func(a []string) string { return gerrit.Path("accounts", accountArg(a), "watched.projects") }},
		{use: "emails [account]", short: "List an account's email addresses", args: cobra.MaximumNArgs(1),
			path: func(a []string) string { return gerrit.Path("accounts", accountArg(a), "emails") }},
		{use: "ssh-keys [account]", short: "List an account's SSH public keys", args: cobra.MaximumNArgs(1),
			path: func(a []string) string { return gerrit.Path("accounts", accountArg(a), "sshkeys") }},
	},
	groupCmd: {
		{use: "list", short: "List groups you can see", args: cobra.NoArgs, path: func([]string) string { return "groups/" },
			query: func(cmd *cobra.Command, args []string) url.Values {
				q := listQuery()(cmd, args)
				if o, _ := cmd.Flags().GetBool("owned"); o {
					q.Set("owned", "")
				}
				return q
			},
			human: printNamed("description"),
			flags: func(c *cobra.Command) {
				listFlags(c)
				c.Flags().Bool("owned", false, "only groups you own")
			}},
		{use: "show <group>", short: "Show a group with its members and subgroups", args: cobra.ExactArgs(1),
			path: func(a []string) string { return gerrit.Path("groups", a[0], "detail") }},
		{use: "members <group>", short: "List a group's members", args: cobra.ExactArgs(1),
			path: func(a []string) string { return gerrit.Path("groups", a[0], "members") + "/" },
			query: func(cmd *cobra.Command, _ []string) url.Values {
				if r, _ := cmd.Flags().GetBool("recursive"); r {
					return url.Values{"recursive": {""}}
				}
				return nil
			},
			human: printAccounts,
			flags: func(c *cobra.Command) { c.Flags().Bool("recursive", false, "include members of subgroups") }},
		{use: "subgroups <group>", short: "List a group's subgroups", args: cobra.ExactArgs(1),
			path: func(a []string) string { return gerrit.Path("groups", a[0], "groups") + "/" }, human: printGroupArray},
	},
	serverCmd: {
		{use: "version", short: "Show the Gerrit version", args: cobra.NoArgs, path: func([]string) string { return "config/server/version" },
			human: func(body []byte) error {
				var v string
				if err := decodeInto(body, &v, "version"); err != nil {
					return err
				}
				fmt.Fprintln(stdout, v)
				return nil
			}},
		{use: "info", short: "Show the server's public configuration", args: cobra.NoArgs, path: func([]string) string { return "config/server/info" }},
		{use: "capabilities", short: "List the global capabilities the server defines", args: cobra.NoArgs, path: func([]string) string { return "config/server/capabilities" }},
	},
	pluginCmd: {
		{use: "list", short: "List installed plugins", args: cobra.NoArgs, path: func([]string) string { return "plugins/" },
			query: func(cmd *cobra.Command, _ []string) url.Values {
				if all, _ := cmd.Flags().GetBool("all"); all {
					return url.Values{"all": {""}}
				}
				return nil
			},
			human: printNamed("version"),
			flags: func(c *cobra.Command) { c.Flags().Bool("all", false, "include disabled plugins") }},
	},
	docsCmd: {
		{use: "search <query>", short: "Search the server's documentation", example: `  gerry docs search "submit requirements"`,
			args: cobra.ExactArgs(1), path: func([]string) string { return "Documentation/" }, anonymous: true,
			query: func(_ *cobra.Command, a []string) url.Values { return url.Values{"q": {a[0]}} },
			human: func(body []byte) error {
				var hits []struct {
					Title string `json:"title"`
					URL   string `json:"url"`
				}
				if err := decodeInto(body, &hits, "search results"); err != nil {
					return err
				}
				for _, h := range hits {
					fmt.Fprintf(stdout, "%s\n  %s\n", h.Title, utils.Dim(h.URL))
				}
				return nil
			}},
	},
}

var shaPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

// resolveCommit turns a branch name in args[1] into its commit, since the
// commits endpoints accept only a full SHA.
func resolveCommit(s *session, args []string) ([]string, error) {
	out := append([]string(nil), args...)
	// HEAD points at a branch name, so allow a hop or two.
	for hop := 0; hop < 3 && !shaPattern.MatchString(out[1]); hop++ {
		var b struct {
			Revision string `json:"revision"`
		}
		if err := s.client.Get(s.ctx, projectPath(out[0], "branches", out[1]), nil, &b); err != nil {
			return nil, err
		}
		out[1] = b.Revision
	}
	return out, nil
}

func printGroupArray(body []byte) error {
	var groups []struct {
		Name    string `json:"name"`
		GroupID int    `json:"group_id"`
		Desc    string `json:"description"`
	}
	if err := decodeInto(body, &groups, "groups"); err != nil {
		return err
	}
	for _, g := range groups {
		row("%-40s %s", g.Name, utils.Dim(g.Desc))
	}
	return nil
}

func refWrite(kind, prefix string) []*cobra.Command {
	create := &cobra.Command{
		Use:   "create <project> <name>",
		Short: "Create a " + kind,
		Example: fmt.Sprintf("  gerry %s create demo/app release-1 --revision main", kind) +
			map[string]string{"tag": "\n  gerry tag create demo/app v1.0 --revision main -m \"First release\""}[kind],
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			in := map[string]string{}
			if r, _ := cmd.Flags().GetString("revision"); r != "" {
				in["revision"] = r
			}
			if f := cmd.Flags().Lookup("message"); f != nil && f.Value.String() != "" {
				in["message"] = f.Value.String()
			}
			s, err := newSession(cmd)
			if err != nil {
				return err
			}
			var out json.RawMessage
			if err := s.client.Put(s.ctx, projectPath(args[0], prefix, args[1]), in, &out); err != nil {
				return err
			}
			return done(out, "Created %s %s in %s", kind, args[1], args[0])
		},
	}
	create.Flags().String("revision", "", "commit or ref to start from (default the project's HEAD)")
	if kind == "tag" {
		create.Flags().StringP("message", "m", "", "annotation message (makes an annotated tag)")
	}
	del := &cobra.Command{
		Use:   "delete <project> <name>",
		Short: "Delete a " + kind,
		Long:  fmt.Sprintf("Delete a %s. It cannot be undone from gerry. Without a terminal, --yes is required.", kind),
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := confirm(cmd, fmt.Sprintf("Delete %s %s in %s?", kind, args[1], args[0])); err != nil {
				return err
			}
			s, err := newSession(cmd)
			if err != nil {
				return err
			}
			if err := s.client.Delete(s.ctx, projectPath(args[0], prefix, args[1])); err != nil {
				return err
			}
			return done(map[string]any{"project": args[0], kind: args[1], "deleted": true}, "Deleted %s %s in %s", kind, args[1], args[0])
		},
	}
	del.Flags().BoolP("yes", "y", false, "do not ask for confirmation")
	return []*cobra.Command{create, del}
}

func init() {
	for parent, getters := range resourceGetters {
		for _, g := range getters {
			parent.AddCommand(g.command())
		}
	}
	branchCmd.AddCommand(refWrite("branch", "branches")...)
	tagCmd.AddCommand(refWrite("tag", "tags")...)
	rootCmd.AddCommand(projectCmd, branchCmd, tagCmd, accountCmd, groupCmd, serverCmd, pluginCmd, docsCmd)
}
