package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/spf13/cobra"
)

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "Run an MCP server on stdio so AI agents can use Gerrit",
	Long: `Run a Model Context Protocol server over stdin and stdout. Each tool runs
the matching gerry command, with the same config, credentials and errors.

Tools are read-only unless --allow-writes is set. Even then, every write tool
takes dry_run, and nothing is ever submitted, abandoned or deleted: those stay
with a person at the terminal.

Register it with Claude Code:
  claude mcp add gerry -- gerry mcp
  claude mcp add gerry-rw -- gerry mcp --allow-writes`,
	Args: cobra.NoArgs,
	RunE: runMCP,
}

func init() {
	mcpCmd.Flags().Bool("allow-writes", false, "offer tools that post reviews, replies and reviewers")
	rootCmd.AddCommand(mcpCmd)
}

// maxToolOutput keeps one tool result from filling an agent's context.
var maxToolOutput = 100_000

var mcpProtocolVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type mcpTool struct {
	Name        string         `json:"name"`
	Title       string         `json:"title,omitempty"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations map[string]any `json:"annotations,omitempty"`

	write bool
	argv  func(a toolArgs) ([]string, string, error)
}

type toolArgs map[string]any

func (a toolArgs) str(key string) string {
	switch v := a[key].(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return ""
}

func (a toolArgs) need(key string) (string, error) {
	v := a.str(key)
	if v == "" {
		return "", apperr.Usage("%s is required", key)
	}
	return v, nil
}

func (a toolArgs) boolean(key string) bool {
	b, _ := a[key].(bool)
	return b
}

func (a toolArgs) strings(key string) []string {
	var out []string
	if list, ok := a[key].([]any); ok {
		for _, v := range list {
			if s, ok := v.(string); ok {
				out = append(out, s)
			}
		}
	}
	return out
}

// opt appends flag value when the argument is set.
func (a toolArgs) opt(argv []string, key, flag string) []string {
	if v := a.str(key); v != "" {
		return append(argv, flag, v)
	}
	return argv
}

func schema(required []string, props map[string]any) map[string]any {
	s := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func prop(typ, desc string) map[string]any { return map[string]any{"type": typ, "description": desc} }

var (
	changeProp   = prop("string", "Change number or Change-Id")
	patchSetProp = prop("string", "Patch set number; defaults to the current one")
	dryRunProp   = prop("boolean", "Show the request that would be sent without sending it")
)

func readOnly(title string) map[string]any {
	return map[string]any{"title": title, "readOnlyHint": true, "openWorldHint": true}
}

func writes(title string) map[string]any {
	return map[string]any{"title": title, "readOnlyHint": false, "destructiveHint": false, "idempotentHint": false, "openWorldHint": true}
}

func mcpTools() []mcpTool {
	return []mcpTool{
		{Name: "search_changes", Description: "Search changes with a Gerrit query, such as 'status:open project:demo/app' or 'is:attention'. Returns change summaries with labels.",
			InputSchema: schema([]string{"query"}, map[string]any{"query": prop("string", "Gerrit search query"), "limit": prop("integer", "Most changes to return (default 25)")}),
			Annotations: readOnly("Search changes"),
			argv: func(a toolArgs) ([]string, string, error) {
				q, err := a.need("query")
				return a.opt([]string{"--json", "search", q}, "limit", "-n"), "", err
			}},
		{Name: "review_queue", Description: "Changes waiting on my review, with whether each is reviewable and what blocks it.",
			InputSchema: schema(nil, map[string]any{"limit": prop("integer", "Most changes to return (default 25)")}),
			Annotations: readOnly("My review queue"),
			argv: func(a toolArgs) ([]string, string, error) {
				return a.opt([]string{"--json", "list", "--reviewer"}, "limit", "-n"), "", nil
			}},
		{Name: "get_change", Description: "Full details of one change: labels, submit requirements, reviewers, current revision and commit message.",
			InputSchema: schema([]string{"change"}, map[string]any{"change": changeProp}),
			Annotations: readOnly("Get change"),
			argv: func(a toolArgs) ([]string, string, error) {
				c, err := a.need("change")
				return []string{"--json", "details", c}, "", err
			}},
		{Name: "list_comments", Description: "Comment threads on a change. Unresolved only unless all is true. Each thread's index is what reply_to_thread takes.",
			InputSchema: schema([]string{"change"}, map[string]any{"change": changeProp, "all": prop("boolean", "Include resolved threads")}),
			Annotations: readOnly("List comment threads"),
			argv: func(a toolArgs) ([]string, string, error) {
				c, err := a.need("change")
				argv := []string{"--json", "comments", c}
				if a.boolean("all") {
					argv = append(argv, "--all")
				}
				return argv, "", err
			}},
		{Name: "list_files", Description: "Files a patch set changes, with line counts.",
			InputSchema: schema([]string{"change"}, map[string]any{"change": changeProp, "patchset": patchSetProp, "base": prop("string", "Compare against this patch set instead of the parent")}),
			Annotations: readOnly("List files"),
			argv: func(a toolArgs) ([]string, string, error) {
				c, err := a.need("change")
				return a.opt(a.opt([]string{"--json", "files", c}, "patchset", "-p"), "base", "--base"), "", err
			}},
		{Name: "get_diff", Description: "Unified diff of a patch set, for all files or the ones named.",
			InputSchema: schema([]string{"change"}, map[string]any{
				"change": changeProp, "files": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Only these files"},
				"patchset": patchSetProp, "base": prop("string", "Compare against this patch set instead of the parent"), "context": prop("integer", "Lines of context (default 3)"),
			}),
			Annotations: readOnly("Get diff"),
			argv: func(a toolArgs) ([]string, string, error) {
				c, err := a.need("change")
				argv := append([]string{"--no-color", "diff", c}, a.strings("files")...)
				return a.opt(a.opt(a.opt(argv, "patchset", "-p"), "base", "--base"), "context", "-U"), "", err
			}},
		{Name: "get_file", Description: "A file's full content as of a patch set.",
			InputSchema: schema([]string{"change", "file"}, map[string]any{"change": changeProp, "file": prop("string", "File path"), "patchset": patchSetProp}),
			Annotations: readOnly("Get file"),
			argv: func(a toolArgs) ([]string, string, error) {
				c, err := a.need("change")
				if err != nil {
					return nil, "", err
				}
				f, err := a.need("file")
				return a.opt([]string{"--json", "cat", c, f}, "patchset", "-p"), "", err
			}},
		{Name: "get_messages", Description: "A change's message history: votes, replies and bot reports.",
			InputSchema: schema([]string{"change"}, map[string]any{"change": changeProp, "limit": prop("integer", "Only the last N messages"), "no_auto": prop("boolean", "Hide messages Gerrit generated")}),
			Annotations: readOnly("Get messages"),
			argv: func(a toolArgs) ([]string, string, error) {
				c, err := a.need("change")
				argv := a.opt([]string{"--json", "messages", c}, "limit", "-n")
				if a.boolean("no_auto") {
					argv = append(argv, "--no-auto")
				}
				return argv, "", err
			}},
		{Name: "related_changes", Description: "Changes this one depends on or that depend on it.",
			InputSchema: schema([]string{"change"}, map[string]any{"change": changeProp}),
			Annotations: readOnly("Related changes"),
			argv: func(a toolArgs) ([]string, string, error) {
				c, err := a.need("change")
				return []string{"--json", "related", c}, "", err
			}},
		{Name: "ci_failures", Description: "The most recent CI build failure links reported on a change.",
			InputSchema: schema([]string{"change"}, map[string]any{"change": changeProp}),
			Annotations: readOnly("CI failures"),
			argv: func(a toolArgs) ([]string, string, error) {
				c, err := a.need("change")
				return []string{"--json", "failures", c}, "", err
			}},
		{Name: "list_endpoints", Description: "Search the registry of Gerrit REST endpoints that call_endpoint can reach.",
			InputSchema: schema(nil, map[string]any{"filter": prop("string", "Text to match in the ID, title or path"), "group": prop("string", "Only this group, such as change, revision, project, account")}),
			Annotations: readOnly("List endpoints"),
			argv: func(a toolArgs) ([]string, string, error) {
				argv := []string{"--json", "endpoints"}
				if f := a.str("filter"); f != "" {
					argv = append(argv, f)
				}
				return a.opt(argv, "group", "--group"), "", nil
			}},
		{Name: "call_endpoint", Description: "Call any Gerrit REST endpoint by registry ID (see list_endpoints). Read endpoints always; write endpoints only when the server runs with --allow-writes.",
			InputSchema: schema([]string{"id"}, map[string]any{
				"id":      prop("string", "Endpoint ID, such as change.get or project.list"),
				"params":  map[string]any{"type": "object", "description": "Path and query parameters by name", "additionalProperties": map[string]any{"type": "string"}},
				"body":    map[string]any{"type": "object", "description": "JSON request body for POST and PUT"},
				"dry_run": dryRunProp,
			}),
			Annotations: map[string]any{"title": "Call endpoint", "readOnlyHint": false, "destructiveHint": true, "openWorldHint": true},
		},
		{Name: "post_review", write: true, Description: "Post a review on a change: a message, label votes and inline comments, in one step. Publishes your drafts too.",
			InputSchema: schema([]string{"change"}, map[string]any{
				"change": changeProp, "patchset": patchSetProp,
				"message": prop("string", "Change-level message"),
				"labels":  map[string]any{"type": "object", "description": "Votes by label, such as {\"Code-Review\": 1}", "additionalProperties": map[string]any{"type": "integer"}},
				"comments": map[string]any{"type": "array", "description": "Inline comments", "items": schema([]string{"file", "message"}, map[string]any{
					"file": prop("string", "File path"), "line": prop("integer", "Line; omit for a file-level comment"),
					"message": prop("string", "Comment text"), "unresolved": prop("boolean", "Leave the thread open (default true)"),
				})},
				"dry_run": dryRunProp,
			}),
			Annotations: writes("Post review"),
			argv: func(a toolArgs) ([]string, string, error) {
				c, err := a.need("change")
				if err != nil {
					return nil, "", err
				}
				in, err := reviewInputFromArgs(a)
				if err != nil {
					return nil, "", err
				}
				data, _ := json.Marshal(in)
				return a.opt([]string{"--json", "review", c, "--input", "-"}, "patchset", "-p"), string(data), nil
			}},
		{Name: "reply_to_thread", write: true, Description: "Reply to a comment thread, optionally resolving it. Works even when the thread's file is gone from the latest patch set.",
			InputSchema: schema([]string{"change", "thread", "message"}, map[string]any{
				"change": changeProp, "thread": prop("integer", "Thread index from list_comments"),
				"message": prop("string", "Reply text"), "resolve": prop("boolean", "Mark the thread resolved"), "dry_run": dryRunProp,
			}),
			Annotations: writes("Reply to thread"),
			argv: func(a toolArgs) ([]string, string, error) {
				c, err := a.need("change")
				if err != nil {
					return nil, "", err
				}
				thread, err := a.need("thread")
				if err != nil {
					return nil, "", err
				}
				msg, err := a.need("message")
				verb := "reply"
				if a.boolean("resolve") {
					verb = "resolve"
				}
				return []string{"--json", "comments", verb, c, "-t", thread, "-m", msg}, "", err
			}},
		{Name: "add_reviewers", write: true, Description: "Add reviewers or CCs (people or groups) to a change.",
			InputSchema: schema([]string{"change"}, map[string]any{
				"change":    changeProp,
				"reviewers": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Accounts or groups to add as reviewers"},
				"cc":        map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Accounts or groups to add as CC"},
				"dry_run":   dryRunProp,
			}),
			Annotations: writes("Add reviewers"),
			argv: func(a toolArgs) ([]string, string, error) {
				c, err := a.need("change")
				argv := []string{"--json", "share", c}
				for _, r := range a.strings("reviewers") {
					argv = append(argv, "-r", r)
				}
				for _, r := range a.strings("cc") {
					argv = append(argv, "--cc", r)
				}
				return argv, "", err
			}},
	}
}

func reviewInputFromArgs(a toolArgs) (gerrit.ReviewInput, error) {
	in := gerrit.ReviewInput{Message: a.str("message")}
	if labels, ok := a["labels"].(map[string]any); ok {
		in.Labels = map[string]int{}
		for k, v := range labels {
			n, ok := v.(float64)
			if !ok {
				return in, apperr.Usage("label %s must be a number", k)
			}
			in.Labels[k] = int(n)
		}
	}
	if list, ok := a["comments"].([]any); ok {
		in.Comments = map[string][]gerrit.CommentInput{}
		for _, item := range list {
			c := toolArgs{}
			if m, ok := item.(map[string]any); ok {
				c = m
			}
			file, err := c.need("file")
			if err != nil {
				return in, err
			}
			msg, err := c.need("message")
			if err != nil {
				return in, err
			}
			line, _ := strconv.Atoi(c.str("line"))
			unresolved := true
			if v, ok := c["unresolved"].(bool); ok {
				unresolved = v
			}
			in.Comments[file] = append(in.Comments[file], gerrit.CommentInput{Line: line, Message: msg, Unresolved: &unresolved})
		}
	}
	return in, nil
}

func callEndpointArgv(a toolArgs, allowWrites bool) ([]string, string, error) {
	id, err := a.need("id")
	if err != nil {
		return nil, "", err
	}
	e, ok := gerrit.FindEndpoint(id)
	if !ok {
		return nil, "", apperr.Usage("unknown endpoint %q; use list_endpoints", id)
	}
	if e.Writes() && !allowWrites {
		return nil, "", apperr.New(apperr.KindForbidden, "%s changes data; this MCP server is read-only (start it with --allow-writes)", id)
	}
	argv := []string{"--json", "call", id}
	if params, ok := a["params"].(map[string]any); ok {
		keys := make([]string, 0, len(params))
		for k := range params {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			argv = append(argv, k+"="+toolArgs(params).str(k))
		}
	}
	stdinBody := ""
	if body, ok := a["body"]; ok && body != nil {
		data, _ := json.Marshal(body)
		stdinBody = string(data)
		argv = append(argv, "--body", "-")
	}
	return argv, stdinBody, nil
}

// mcpServer runs gerry commands in-process for each tool call. Calls are
// handled one at a time, so swapping the package's writers is safe.
type mcpServer struct {
	out         io.Writer
	allowWrites bool
	verbose     bool
	baseArgs    []string
	tools       map[string]mcpTool
	list        []mcpTool
	mu          sync.Mutex
}

func runMCP(cmd *cobra.Command, _ []string) error {
	allow, _ := cmd.Flags().GetBool("allow-writes")
	s := &mcpServer{out: os.Stdout, allowWrites: allow, verbose: verbose, tools: map[string]mcpTool{}}
	if cfgFile != "" {
		s.baseArgs = append(s.baseArgs, "--config", cfgFile)
	}
	if cmd.Flags().Changed("timeout") {
		s.baseArgs = append(s.baseArgs, "--timeout", timeout.String())
	}
	for _, t := range mcpTools() {
		if t.write && !allow {
			continue
		}
		s.tools[t.Name] = t
		s.list = append(s.list, t)
	}
	return s.serve(stdin)
}

func (s *mcpServer) serve(in io.Reader) error {
	dec := json.NewDecoder(in)
	for {
		var req rpcRequest
		if err := dec.Decode(&req); err != nil {
			if err == io.EOF {
				return nil
			}
			s.send(rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{Code: -32700, Message: "parse error: " + err.Error()}})
			return nil
		}
		if len(req.ID) == 0 {
			continue
		}
		result, rerr := s.handle(req)
		s.send(rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: result, Error: rerr})
	}
}

func (s *mcpServer) send(resp rpcResponse) {
	data, _ := json.Marshal(resp)
	data = append(data, '\n')
	_, _ = s.out.Write(data)
}

func (s *mcpServer) handle(req rpcRequest) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &p)
		v := mcpProtocolVersions[0]
		for _, known := range mcpProtocolVersions {
			if p.ProtocolVersion == known {
				v = known
			}
		}
		mode := "read-only"
		if s.allowWrites {
			mode = "read and write (reviews, replies, reviewers; never submit or delete)"
		}
		return map[string]any{
			"protocolVersion": v,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "gerry", "version": version},
			"instructions": "Gerrit code review through gerry (" + mode + "). Start with search_changes or review_queue, " +
				"then get_change, list_comments and get_diff. call_endpoint reaches any REST endpoint; find IDs with list_endpoints.",
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": s.list}, nil
	case "tools/call":
		var p struct {
			Name      string   `json:"name"`
			Arguments toolArgs `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, &rpcError{Code: -32602, Message: "invalid params: " + err.Error()}
		}
		t, ok := s.tools[p.Name]
		if !ok {
			return nil, &rpcError{Code: -32602, Message: fmt.Sprintf("unknown tool %q", p.Name)}
		}
		return s.callTool(t, p.Arguments), nil
	}
	return nil, &rpcError{Code: -32601, Message: "method not found: " + req.Method}
}

func toolError(err error) map[string]any {
	return map[string]any{"isError": true, "content": []map[string]any{{"type": "text", "text": err.Error()}}}
}

func (s *mcpServer) callTool(t mcpTool, a toolArgs) map[string]any {
	if a == nil {
		a = toolArgs{}
	}
	var argv []string
	var input string
	var err error
	if t.Name == "call_endpoint" {
		argv, input, err = callEndpointArgv(a, s.allowWrites)
	} else {
		argv, input, err = t.argv(a)
	}
	if err != nil {
		return toolError(err)
	}
	if a.boolean("dry_run") {
		argv = append([]string{"--dry-run"}, argv...)
	}
	out, errText, code := s.invoke(append(append([]string{"--no-input"}, s.baseArgs...), argv...), input)
	if code != 0 {
		text := strings.TrimSpace(errText)
		if text == "" {
			text = strings.TrimSpace(out)
		}
		return map[string]any{"isError": true, "content": []map[string]any{{"type": "text", "text": text}}}
	}
	if errText = strings.TrimSpace(errText); errText != "" {
		out += "\n\n[stderr]\n" + errText
	}
	if len(out) > maxToolOutput {
		out = out[:maxToolOutput] + fmt.Sprintf("\n\n[output cut at %d of %d bytes; narrow the request, for example with files, limit or patchset]", maxToolOutput, len(out))
	}
	return map[string]any{"content": []map[string]any{{"type": "text", "text": out}}}
}

// invoke runs one gerry command with its own stdin, capturing everything it
// writes, including output that still goes straight to os.Stdout.
func (s *mcpServer) invoke(args []string, input string) (string, string, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	resetFlags(rootCmd)

	outR, outW, err := os.Pipe()
	if err != nil {
		return "", err.Error(), 1
	}
	var errBuf bytes.Buffer
	oldOut, oldStdout, oldStderr, oldStdin, oldInteractive := os.Stdout, stdout, stderr, stdin, interactive
	os.Stdout = outW
	stdout, stderr, stdin = outW, &errBuf, strings.NewReader(input)
	interactive = func() bool { return false }

	var outBuf bytes.Buffer
	copied := make(chan struct{})
	go func() { _, _ = io.Copy(&outBuf, outR); close(copied) }()

	start := time.Now()
	code := Execute(version, buildTime, args)
	_ = outW.Close()
	<-copied
	os.Stdout, stdout, stderr, stdin, interactive = oldOut, oldStdout, oldStderr, oldStdin, oldInteractive
	if s.verbose {
		fmt.Fprintf(os.Stderr, "mcp: gerry %s -> %d in %s\n", strings.Join(args, " "), code, time.Since(start).Round(time.Millisecond))
	}
	return outBuf.String(), errBuf.String(), code
}
