package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"sort"
	"strings"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
)

var (
	apiQuery      []string
	apiBody       string
	apiRawBody    string
	apiRawOut     bool
	apiDecode     bool
	apiShowSecret bool
	apiAnonymous  bool

	endpointsGroup  string
	endpointsWrites bool
	endpointsReads  bool
)

var apiCmd = &cobra.Command{
	Use:   "api <METHOD> <path>",
	Short: "Send any REST request to Gerrit (raw escape hatch)",
	Long: `Send a request to any Gerrit REST path with gerry's credentials, retries,
dry-run and XSSI handling. The path is relative to the authenticated /a/ root;
a leading /a/ is accepted and dropped. Query strings may be part of the path or
passed with -q. JSON responses are printed indented; others are printed as-is.

Examples:
  gerry api GET /config/server/version
  gerry api GET '/changes/?q=status:open+owner:self&n=5'
  gerry api GET /changes/12345/comments -q enable-context=true
  gerry api POST /changes/12345/revisions/current/review --body '{"message":"LGTM"}' --dry-run
  gerry api PUT /changes/12345/edit/src%2Fmain.go --raw-body main.go
  gerry api GET /Documentation/ -q q=rebase --anonymous`,
	Args: cobra.ExactArgs(2),
	RunE: runAPI,
}

var callCmd = &cobra.Command{
	Use:   "call <endpoint-id> [param=value ...]",
	Short: "Call a documented Gerrit endpoint by registry ID",
	Long: `Call any endpoint from the registry (see 'gerry endpoints') by ID. Path
parameters are given as name=value and escaped for you, so project names and
file paths with slashes work. revision-id defaults to "current", and on read
endpoints account-id defaults to "self".

Examples:
  gerry call change.get-topic change-id=12345
  gerry call revision.list-files change-id=12345
  gerry call branch.list project-name=demo/app -q n=10
  gerry call revision.get-content change-id=12345 file-id=src/main.go --decode
  gerry call change.set-topic change-id=12345 --body '{"topic":"widgets"}' --dry-run`,
	Args:              cobra.MinimumNArgs(1),
	RunE:              runCall,
	ValidArgsFunction: completeEndpointIDs,
}

var endpointsCmd = &cobra.Command{
	Use:   "endpoints [filter]",
	Short: "List every Gerrit REST endpoint gerry can call",
	Long: `List the endpoint registry: one row per endpoint in the Gerrit REST API
documentation. Use the ID with 'gerry call'. Flags in the last column:
admin (needs a global capability), perm (needs owner or ref permission),
3.7+ (not in Gerrit 3.6), dep (deprecated upstream), secret (response is
redacted unless --show-secret).

Examples:
  gerry endpoints
  gerry endpoints attention
  gerry endpoints --group branch --json`,
	Args:              cobra.MaximumNArgs(1),
	RunE:              runEndpoints,
	ValidArgsFunction: cobra.NoFileCompletions,
}

func init() {
	for _, c := range []*cobra.Command{apiCmd, callCmd} {
		c.Flags().StringArrayVarP(&apiQuery, "query", "q", nil, "query parameter key=value (repeatable)")
		c.Flags().StringVar(&apiBody, "body", "", "JSON body: inline JSON, a file path, or - for stdin")
		c.Flags().StringVar(&apiRawBody, "raw-body", "", "send a file (or - for stdin) as the body, unmodified")
		c.Flags().BoolVar(&apiRawOut, "raw", false, "print the response body exactly as received")
		c.Flags().BoolVar(&apiDecode, "decode", false, "base64-decode the response (file content endpoints)")
		c.Flags().BoolVar(&apiShowSecret, "show-secret", false, "print secrets that would otherwise be redacted")
	}
	apiCmd.Flags().BoolVar(&apiAnonymous, "anonymous", false, "send without credentials and without the /a/ prefix")
	endpointsCmd.Flags().StringVar(&endpointsGroup, "group", "", "only this group, such as change, revision, project")
	endpointsCmd.Flags().BoolVar(&endpointsWrites, "writes", false, "only endpoints that change data")
	endpointsCmd.Flags().BoolVar(&endpointsReads, "reads", false, "only read endpoints")
	_ = endpointsCmd.RegisterFlagCompletionFunc("group", func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
		return gerrit.EndpointGroups(), cobra.ShellCompDirectiveNoFileComp
	})
	rootCmd.AddCommand(apiCmd, callCmd, endpointsCmd)
}

func completeEndpointIDs(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		e, ok := gerrit.FindEndpoint(args[0])
		if !ok {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		var out []string
		for _, p := range e.Params() {
			out = append(out, p+"=")
		}
		return out, cobra.ShellCompDirectiveNoSpace | cobra.ShellCompDirectiveNoFileComp
	}
	var ids []string
	for _, e := range gerrit.Endpoints {
		if strings.HasPrefix(e.ID, toComplete) {
			ids = append(ids, e.ID+"\t"+e.Title)
		}
	}
	return ids, cobra.ShellCompDirectiveNoFileComp
}

func parseKeyValues(pairs []string, what string) (map[string][]string, error) {
	out := map[string][]string{}
	for _, p := range pairs {
		k, v, ok := strings.Cut(p, "=")
		if !ok || k == "" {
			return nil, apperr.Usage("%s %q must look like key=value", what, p)
		}
		out[k] = append(out[k], v)
	}
	return out, nil
}

func readInput(src string) ([]byte, error) {
	if src == "-" {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return nil, apperr.Wrap(apperr.KindUsage, err, "read stdin")
		}
		return data, nil
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return nil, apperr.Wrap(apperr.KindUsage, err, "read %s", src)
	}
	return data, nil
}

func buildBody(req *gerrit.Request) error {
	if apiBody != "" && apiRawBody != "" {
		return apperr.Usage("use either --body or --raw-body, not both")
	}
	if apiRawBody != "" {
		data, err := readInput(apiRawBody)
		if err != nil {
			return err
		}
		req.RawBody, req.ContentType = data, "application/octet-stream"
		return nil
	}
	if apiBody == "" {
		return nil
	}
	data := []byte(apiBody)
	trimmed := strings.TrimSpace(apiBody)
	if !strings.HasPrefix(trimmed, "{") && !strings.HasPrefix(trimmed, "[") && !strings.HasPrefix(trimmed, `"`) {
		var err error
		if data, err = readInput(apiBody); err != nil {
			return err
		}
	}
	if !json.Valid(data) {
		return apperr.Usage("--body is not valid JSON")
	}
	req.RawBody, req.ContentType = data, "application/json"
	return nil
}

func runAPI(cmd *cobra.Command, args []string) error {
	method := strings.ToUpper(args[0])
	switch method {
	case "GET", "POST", "PUT", "DELETE", "HEAD":
	default:
		return apperr.Usage("method must be GET, POST, PUT, DELETE or HEAD, not %q", args[0])
	}
	path := strings.TrimPrefix(strings.TrimPrefix(args[1], "/"), "a/")
	query := url.Values{}
	if p, raw, ok := strings.Cut(path, "?"); ok {
		parsed, err := url.ParseQuery(raw)
		if err != nil {
			return apperr.Usage("bad query string: %v", err)
		}
		path, query = p, parsed
	}
	extra, err := parseKeyValues(apiQuery, "query")
	if err != nil {
		return err
	}
	for k, v := range extra {
		query[k] = append(query[k], v...)
	}
	req := gerrit.Request{Method: method, Path: path, Query: query, Anonymous: apiAnonymous}
	if err := buildBody(&req); err != nil {
		return err
	}
	e, known := gerrit.MatchEndpoint(method, path)
	return send(cmd, req, known && e.Sensitive)
}

func runCall(cmd *cobra.Command, args []string) error {
	e, ok := gerrit.FindEndpoint(args[0])
	if !ok {
		msg := fmt.Sprintf("unknown endpoint %q; run 'gerry endpoints' to list them", args[0])
		if s := gerrit.SuggestEndpoints(args[0]); len(s) > 0 {
			if len(s) > 5 {
				s = s[:5]
			}
			msg += "; did you mean " + strings.Join(s, ", ")
		}
		return apperr.Usage("%s", msg)
	}
	kv, err := parseKeyValues(args[1:], "parameter")
	if err != nil {
		return err
	}
	params := map[string]string{}
	allowed := map[string]bool{}
	for _, p := range e.Params() {
		allowed[p] = true
	}
	inQuery := map[string]bool{}
	for _, q := range e.Query {
		inQuery[q] = true
	}
	query, err := parseKeyValues(apiQuery, "query")
	if err != nil {
		return err
	}
	for k, v := range kv {
		switch {
		case allowed[k]:
			params[k] = v[len(v)-1]
		case inQuery[k]:
			query[k] = append(query[k], v...)
		default:
			return apperr.Usage("%s has no parameter %q; path parameters: %s; query parameters: %s",
				e.ID, k, orNone(e.Params()), orNone(e.Query))
		}
	}
	if allowed["revision-id"] && params["revision-id"] == "" {
		params["revision-id"] = "current"
	}
	if allowed["account-id"] && params["account-id"] == "" && !e.Writes() {
		params["account-id"] = "self"
	}
	path, err := e.Expand(params)
	if err != nil {
		return err
	}
	req := gerrit.Request{Method: e.Method, Path: path, Query: url.Values(query), Anonymous: e.Anonymous}
	if err := buildBody(&req); err != nil {
		return err
	}
	if req.RawBody == nil && (e.Method == "POST" || e.Method == "PUT") {
		req.Body = map[string]any{}
	}
	if e.Deprecated != "" {
		fmt.Fprintf(stderr, "warning: %s is deprecated: %s\n", e.ID, e.Deprecated)
	}
	return send(cmd, req, e.Sensitive)
}

func send(cmd *cobra.Command, req gerrit.Request, sensitive bool) error {
	s, err := newSession(cmd)
	if err != nil {
		return err
	}
	if apiDecode {
		req.Accept = "text/plain"
	}
	resp, err := s.client.Do(s.ctx, req)
	if err != nil {
		return err
	}
	if resp.DryRun {
		return done(nil, "%s %s", req.Method, req.Path)
	}
	body := resp.Body
	if apiDecode {
		decoded, err := decodeContent(body, "response")
		if err != nil {
			return err
		}
		_, err = stdout.Write(decoded)
		return err
	}
	if sensitive && !apiShowSecret {
		body = redactSecrets(body)
		fmt.Fprintln(stderr, "note: secret values redacted; pass --show-secret to print them")
	}
	if apiRawOut || !json.Valid(body) {
		_, err = stdout.Write(body)
		return err
	}
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		return nil
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, body, "", "  "); err != nil {
		_, err = stdout.Write(body)
		return err
	}
	pretty.WriteByte('\n')
	_, err = stdout.Write(pretty.Bytes())
	return err
}

var secretKeys = map[string]bool{"password": true, "http_password": true, "token": true, "access_token": true, "value": true}

// redactSecrets hides a bare string response and any secret-looking field.
func redactSecrets(body []byte) []byte {
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		return []byte("[redacted]")
	}
	if _, isString := v.(string); isString {
		return []byte(`"[redacted]"`)
	}
	out, _ := json.Marshal(redactKeys(v))
	return out
}

func redactKeys(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if secretKeys[k] {
				t[k] = "[redacted]"
			} else {
				t[k] = redactKeys(val)
			}
		}
	case []any:
		for i := range t {
			t[i] = redactKeys(t[i])
		}
	}
	return v
}

type endpointView struct {
	gerrit.Endpoint
	Group  string   `json:"group"`
	Params []string `json:"params,omitempty"`
	DocURL string   `json:"doc_url"`
}

func runEndpoints(cmd *cobra.Command, args []string) error {
	filter := ""
	if len(args) == 1 {
		filter = strings.ToLower(args[0])
	}
	var rows []gerrit.Endpoint
	for _, e := range gerrit.Endpoints {
		if endpointsGroup != "" && e.Group() != endpointsGroup {
			continue
		}
		if endpointsWrites && !e.Writes() || endpointsReads && e.Writes() {
			continue
		}
		if filter != "" && !strings.Contains(strings.ToLower(e.ID+" "+e.Title+" "+e.Path), filter) {
			continue
		}
		rows = append(rows, e)
	}
	if jsonOutput {
		views := make([]endpointView, 0, len(rows))
		for _, e := range rows {
			views = append(views, endpointView{Endpoint: e, Group: e.Group(), Params: e.Params(), DocURL: e.DocURL()})
		}
		return printJSON(views)
	}
	if len(rows) == 0 {
		return apperr.New(apperr.KindNotFound, "no endpoints match")
	}
	table := make([][]string, 0, len(rows))
	for _, e := range rows {
		table = append(table, []string{e.ID, e.Method, e.Path, endpointFlags(e)})
	}
	fmt.Fprint(stdout, utils.FormatTable([]string{"ID", "Method", "Path", "Notes"}, table, 2))
	fmt.Fprintf(stderr, "%d endpoints\n", len(rows))
	return nil
}

func endpointFlags(e gerrit.Endpoint) string {
	var f []string
	switch e.Requires {
	case "admin":
		f = append(f, "admin")
	case "permission":
		f = append(f, "perm")
	}
	if e.Since != "" {
		f = append(f, e.Since)
	}
	if e.Deprecated != "" {
		f = append(f, "dep")
	}
	if e.Sensitive {
		f = append(f, "secret")
	}
	sort.Strings(f)
	return strings.Join(f, ",")
}

func orNone(list []string) string {
	if len(list) == 0 {
		return "none"
	}
	return strings.Join(list, ", ")
}
