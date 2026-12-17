package cmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/gerrittest"
)

type mcpReply struct {
	ID     int             `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
}

type toolResult struct {
	IsError bool `json:"isError"`
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

func mcpSession(t *testing.T, flags []string, msgs ...string) map[int]mcpReply {
	t.Helper()
	r := run(t, strings.Join(msgs, "\n")+"\n", append([]string{"mcp"}, flags...)...)
	wantOK(t, r)
	out := map[int]mcpReply{}
	for _, line := range strings.Split(strings.TrimSpace(r.stdout), "\n") {
		var m mcpReply
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("stdout line is not JSON-RPC: %q", line)
		}
		out[m.ID] = m
	}
	return out
}

func call(id int, tool string, args map[string]any) string {
	data, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": "tools/call", "params": map[string]any{"name": tool, "arguments": args}})
	return string(data)
}

func (m mcpReply) tool(t *testing.T) toolResult {
	t.Helper()
	var r toolResult
	if err := json.Unmarshal(m.Result, &r); err != nil || len(r.Content) == 0 {
		t.Fatalf("not a tool result: %s (%v)", m.Result, m.Error)
	}
	return r
}

func toolNames(t *testing.T, m mcpReply) []string {
	var list struct {
		Tools []struct {
			Name        string         `json:"name"`
			Annotations map[string]any `json:"annotations"`
		} `json:"tools"`
	}
	_ = json.Unmarshal(m.Result, &list)
	var names []string
	for _, tl := range list.Tools {
		names = append(names, tl.Name)
		if tl.Annotations["readOnlyHint"] == nil {
			t.Errorf("%s has no readOnlyHint", tl.Name)
		}
	}
	return names
}

func TestMCPReadOnlyServer(t *testing.T) {
	srv := gerrittest.New(t)
	changeFixtures(srv)
	readFixtures(srv)
	setupEnv(t, srv, nil)

	replies := mcpSession(t, nil,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		call(3, "search_changes", map[string]any{"query": "topic:widgets", "limit": 5}),
		call(4, "list_comments", map[string]any{"change": "1001", "all": true}),
		call(5, "get_diff", map[string]any{"change": "1001", "files": []string{"src/widget.ts"}, "context": 0}),
		call(6, "call_endpoint", map[string]any{"id": "change.abandon", "params": map[string]any{"change-id": "1001"}}),
		call(7, "post_review", map[string]any{"change": "1001"}),
		call(8, "get_change", map[string]any{}),
		call(9, "get_change", map[string]any{"change": "4242"}),
		`{"jsonrpc":"2.0","id":10,"method":"nope"}`,
		`{"jsonrpc":"2.0","id":11,"method":"ping"}`,
		call(12, "call_endpoint", map[string]any{"id": "change.get", "params": map[string]any{"change-id": "1001", "o": "LABELS"}}),
	)

	var init struct {
		ProtocolVersion string         `json:"protocolVersion"`
		ServerInfo      map[string]any `json:"serverInfo"`
		Instructions    string         `json:"instructions"`
	}
	_ = json.Unmarshal(replies[1].Result, &init)
	if init.ProtocolVersion != "2025-03-26" || init.ServerInfo["name"] != "gerry" || !strings.Contains(init.Instructions, "read-only") {
		t.Errorf("initialize = %+v", init)
	}
	names := toolNames(t, replies[2])
	for _, n := range names {
		if n == "post_review" || n == "reply_to_thread" || n == "add_reviewers" {
			t.Errorf("read-only server lists write tool %s", n)
		}
	}
	if len(names) != 12 {
		t.Errorf("tools = %v", names)
	}

	var views []changeView
	if err := json.Unmarshal([]byte(replies[3].tool(t).Content[0].Text), &views); err != nil || views[0].Number != 1001 {
		t.Errorf("search_changes = %s", replies[3].Result)
	}
	if q := findRequest(srv, "changes/").Query; q.Get("q") != "topic:widgets" || q.Get("n") != "5" {
		t.Errorf("search query = %v", q)
	}
	if text := replies[4].tool(t).Content[0].Text; !strings.Contains(text, `"index": 2`) {
		t.Errorf("list_comments = %s", text)
	}
	if text := replies[5].tool(t).Content[0].Text; !strings.Contains(text, "@@ -7,1 +7,2 @@\n-old 7\n+new 7\n+new 7b\n") || strings.Contains(text, "\x1b[") {
		t.Errorf("get_diff = %q", text)
	}
	if r := replies[6].tool(t); !r.IsError || !strings.Contains(r.Content[0].Text, "read-only") {
		t.Errorf("write endpoint on a read-only server = %+v", r)
	}
	if replies[7].Error == nil || !strings.Contains(replies[7].Error.Message, "unknown tool") {
		t.Errorf("hidden write tool = %+v", replies[7])
	}
	if r := replies[8].tool(t); !r.IsError || r.Content[0].Text != "change is required" {
		t.Errorf("missing argument = %+v", r)
	}
	if r := replies[9].tool(t); !r.IsError || !strings.Contains(r.Content[0].Text, `"kind": "not_found"`) {
		t.Errorf("Gerrit error = %+v", r)
	}
	if replies[10].Error == nil || replies[10].Error.Code != -32601 {
		t.Errorf("unknown method = %+v", replies[10])
	}
	if string(replies[11].Result) != "{}" {
		t.Errorf("ping = %s", replies[11].Result)
	}
	if text := replies[12].tool(t).Content[0].Text; !strings.Contains(text, `"_number": 1001`) {
		t.Errorf("call_endpoint read = %s", text)
	}
	if len(srv.Writes()) != 0 {
		t.Errorf("read-only server wrote: %+v", srv.Writes())
	}
	if _, ok := replies[0]; ok {
		t.Error("notifications must not get a reply")
	}
}

func findRequest(srv *gerrittest.Server, path string) gerrittest.Recorded {
	for _, r := range srv.Requests() {
		if r.Path == path {
			return r
		}
	}
	return gerrittest.Recorded{}
}

func TestMCPWriteTools(t *testing.T) {
	srv := gerrittest.New(t)
	changeFixtures(srv)
	srv.On("POST", "changes/1001/revisions/current/review", 200, `{"labels": {"Code-Review": 1}}`)
	srv.On("POST", "changes/1001/revisions/aaaa000000000000000000000000000000000003/review", 200, `{}`)
	srv.On("POST", "changes/1001/reviewers", 200, `{}`)
	srv.On("POST", "changes/1001/abandon", 200, changeJSON)
	setupEnv(t, srv, nil)

	replies := mcpSession(t, []string{"--allow-writes"},
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`,
		call(2, "post_review", map[string]any{"change": "1001", "dry_run": true, "message": "x"}),
		call(3, "post_review", map[string]any{
			"change": "1001", "message": "Two notes", "labels": map[string]any{"Code-Review": 1},
			"comments": []any{map[string]any{"file": "src/widget.ts", "line": 4, "message": "nit"}, map[string]any{"file": "src/widget.ts", "message": "file note", "unresolved": false}},
		}),
		call(4, "reply_to_thread", map[string]any{"change": "1001", "thread": 2, "message": "Fixed", "resolve": true}),
		call(5, "add_reviewers", map[string]any{"change": "1001", "reviewers": []string{"alex"}, "cc": []string{"demo-team"}}),
		call(6, "call_endpoint", map[string]any{"id": "change.abandon", "params": map[string]any{"change-id": "1001"}, "body": map[string]any{"message": "dup"}}),
		call(7, "post_review", map[string]any{"change": "1001", "labels": map[string]any{"Code-Review": "high"}}),
	)

	if names := toolNames(t, replies[1]); len(names) != 15 {
		t.Errorf("tools with --allow-writes = %v", names)
	}
	if r := replies[2].tool(t); r.IsError || !strings.Contains(r.Content[0].Text, `"dry_run": true`) || !strings.Contains(r.Content[0].Text, "[stderr]") {
		t.Errorf("dry run = %+v", r)
	}
	writes := srv.Writes()
	if len(writes) != 5 {
		t.Fatalf("writes = %d, want 5 (dry run sends nothing)", len(writes))
	}

	var in gerrit.ReviewInput
	writes[0].JSON(t, &in)
	cs := in.Comments["src/widget.ts"]
	if in.Message != "Two notes" || in.Labels["Code-Review"] != 1 || len(cs) != 2 || cs[0].Line != 4 || !*cs[0].Unresolved || *cs[1].Unresolved || in.Drafts != "PUBLISH_ALL_REVISIONS" {
		t.Errorf("post_review = %+v", in)
	}
	var reply gerrit.ReviewInput
	writes[1].JSON(t, &reply)
	if c := reply.Comments["src/widget.ts"]; len(c) != 1 || c[0].InReplyTo != "c2" || *c[0].Unresolved {
		t.Errorf("reply_to_thread = %s", writes[1].Body)
	}
	if string(writes[2].Body) != `{"reviewer":"alex","state":"REVIEWER"}` || string(writes[3].Body) != `{"reviewer":"demo-team","state":"CC"}` {
		t.Errorf("add_reviewers = %s %s", writes[2].Body, writes[3].Body)
	}
	if writes[4].Path != "changes/1001/abandon" || string(writes[4].Body) != `{"message":"dup"}` {
		t.Errorf("call_endpoint write = %s %s", writes[4].Path, writes[4].Body)
	}
	if r := replies[7].tool(t); !r.IsError || !strings.Contains(r.Content[0].Text, "must be a number") {
		t.Errorf("bad label = %+v", r)
	}
}

func TestMCPLimitsAndParseErrors(t *testing.T) {
	srv := gerrittest.New(t)
	readFixtures(srv)
	setupEnv(t, srv, nil)
	old := maxToolOutput
	maxToolOutput = 40
	t.Cleanup(func() { maxToolOutput = old })

	replies := mcpSession(t, nil, call(1, "get_diff", map[string]any{"change": "1001"}), `{"jsonrpc":"2.0","id":`)
	if text := replies[1].tool(t).Content[0].Text; !strings.HasPrefix(text, "--- a/img/logo.png") || !strings.Contains(text, "[output cut at 40 of") {
		t.Errorf("truncated = %q", text)
	}
	if replies[0].Error == nil || replies[0].Error.Code != -32700 {
		t.Errorf("parse error = %+v", replies[0])
	}
}
