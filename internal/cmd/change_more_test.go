package cmd

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrittest"
)

func TestEditCommands(t *testing.T) {
	srv := gerrittest.New(t)
	srv.On("GET", "changes/1001/edit", 200, `{"base_revision": "aaaa000000000000000000000000000000000003", "files": {"src/widget.ts": {}, "NOTES.md": {"status": "A"}, "/COMMIT_MSG": {}}}`)
	srv.On("GET", "changes/1002/edit", 204, nil)
	srv.On("GET", "changes/1001/edit/NOTES.md", 200, base64.StdEncoding.EncodeToString([]byte("draft notes\n")))
	for _, w := range []struct{ method, path string }{
		{"PUT", "changes/1001/edit/NOTES.md"}, {"DELETE", "changes/1001/edit/old.txt"}, {"POST", "changes/1001/edit"},
		{"PUT", "changes/1001/edit:message"}, {"POST", "changes/1001/edit:publish"}, {"POST", "changes/1001/edit:rebase"}, {"DELETE", "changes/1001/edit"},
	} {
		srv.On(w.method, w.path, 204, nil)
	}
	setupEnv(t, srv, nil)

	r := run(t, "", "edit", "show", "1001")
	wantOK(t, r)
	if !strings.Contains(r.stdout, "A NOTES.md\nM src/widget.ts\n") || strings.Contains(r.stdout, "COMMIT_MSG") {
		t.Errorf("show = %q", r.stdout)
	}
	if srv.Last(t).Query.Get("list") != "true" {
		t.Errorf("show query = %v", srv.Last(t).Query)
	}
	r = run(t, "", "edit", "show", "1002")
	wantOK(t, r)
	if r.stdout != "No pending edit on 1002\n" {
		t.Errorf("no edit = %q", r.stdout)
	}
	r = run(t, "", "--json", "edit", "show", "1002")
	if strings.TrimSpace(r.stdout) != "{}" {
		t.Errorf("no edit json = %q", r.stdout)
	}
	r = run(t, "", "edit", "cat", "1001", "NOTES.md")
	wantOK(t, r)
	if r.stdout != "draft notes\n" {
		t.Errorf("cat = %q", r.stdout)
	}

	r = run(t, "line one\nline two\n", "edit", "put", "1001", "NOTES.md")
	wantOK(t, r)
	if string(srv.Last(t).Body) != "line one\nline two\n" || !strings.Contains(r.stdout, "(18 bytes)") {
		t.Errorf("put body %q stdout %q", srv.Last(t).Body, r.stdout)
	}

	tests := []struct {
		args       []string
		method     string
		path, body string
	}{
		{[]string{"edit", "rm", "1001", "old.txt"}, "DELETE", "changes/1001/edit/old.txt", ""},
		{[]string{"edit", "mv", "1001", "a.ts", "b.ts"}, "POST", "changes/1001/edit", `{"new_path":"b.ts","old_path":"a.ts"}`},
		{[]string{"edit", "restore", "1001", "a.ts"}, "POST", "changes/1001/edit", `{"restore_path":"a.ts"}`},
		{[]string{"edit", "message", "1001", "-m", "New subject"}, "PUT", "changes/1001/edit:message", `{"message":"New subject"}`},
		{[]string{"edit", "publish", "1001", "--notify", "owner"}, "POST", "changes/1001/edit:publish", `{"notify":"OWNER"}`},
		{[]string{"edit", "publish", "1001"}, "POST", "changes/1001/edit:publish", `{}`},
		{[]string{"edit", "rebase", "1001"}, "POST", "changes/1001/edit:rebase", `{}`},
		{[]string{"edit", "discard", "1001"}, "DELETE", "changes/1001/edit", ""},
	}
	for _, tt := range tests {
		wantOK(t, run(t, "", tt.args...))
		last := srv.Last(t)
		if last.Method != tt.method || last.Path != tt.path || string(last.Body) != tt.body {
			t.Errorf("%v: sent %s %s %s", tt.args, last.Method, last.Path, last.Body)
		}
	}
	wantCode(t, run(t, "", "edit", "message", "1001"), apperr.KindUsage)
	wantCode(t, run(t, "", "edit", "publish", "1001", "--notify", "x"), apperr.KindUsage)
}

func TestChangeSubcommands(t *testing.T) {
	srv := gerrittest.New(t)
	changeFixtures(srv)
	srv.On("POST", "changes/", 201, `{"_number": 1020, "project": "demo/app", "subject": "Spike", "status": "NEW"}`)
	srv.On("POST", "changes/1001/move", 200, changeJSON)
	srv.On("DELETE", "changes/1001", 204, nil)
	srv.On("POST", "changes/1001/private", 201, `true`)
	srv.On("POST", "changes/1001/private.delete", 204, nil)
	srv.On("PUT", "changes/1001/message", 204, nil)
	srv.On("GET", "changes/1001/revisions/current/description", 200, `"Addresses review"`)
	srv.On("PUT", "changes/1001/revisions/2/description", 200, `"New text"`)
	srv.On("GET", "changes/1001/in", 200, `{"branches": ["main", "release-1"], "tags": []}`)
	srv.On("GET", "changes/1001/submitted_together", 200, `[{"_number": 1001, "status": "NEW", "subject": "Add widget dashboard"}, {"_number": 1002, "status": "NEW", "subject": "Use the widget"}]`)
	srv.On("GET", "changes/1001/revisions/current/mergeable", 200, `{"submit_type": "REBASE_ALWAYS", "mergeable": false, "conflicts": ["src/widget.ts"]}`)
	srv.On("GET", "changes/1001/revisions/current/actions", 200, `{"submit": {"title": "Submit patch set 3", "enabled": false}, "rebase": {"title": "Rebase onto tip", "enabled": true}}`)
	srv.On("GET", "changes/1001/check", 200, changeJSON)
	srv.On("GET", "changes/1001/pure_revert", 200, `{"is_pure_revert": true}`)
	srv.On("POST", "changes/1001/revisions/current/cherrypick", 200, `{"_number": 1030, "project": "demo/app", "subject": "Add widget dashboard", "status": "NEW"}`)
	setupEnv(t, srv, nil)

	r := run(t, "", "change", "create", "--project", "demo/app", "--branch", "main", "--subject", "Spike", "--wip")
	wantOK(t, r)
	if string(srv.Last(t).Body) != `{"branch":"main","project":"demo/app","subject":"Spike","work_in_progress":true}` ||
		!strings.Contains(r.stdout, "Created change 1020: Spike") || !strings.Contains(r.stdout, "/c/demo%2Fapp/+/1020") {
		t.Errorf("create sent %s, printed %q", srv.Last(t).Body, r.stdout)
	}
	wantCode(t, run(t, "", "change", "create", "--project", "demo/app"), apperr.KindUsage)

	wantOK(t, run(t, "", "change", "move", "1001", "release-1", "-m", "Backport"))
	if string(srv.Last(t).Body) != `{"destination_branch":"release-1","message":"Backport"}` {
		t.Errorf("move body = %s", srv.Last(t).Body)
	}

	before := len(srv.Writes())
	wantCode(t, run(t, "", "change", "delete", "1001"), apperr.KindUsage)
	if len(srv.Writes()) != before {
		t.Error("delete without --yes and without a terminal must not send")
	}
	wantOK(t, run(t, "", "change", "delete", "1001", "--yes"))
	if srv.Last(t).Method != "DELETE" {
		t.Errorf("delete sent %s", srv.Last(t).Method)
	}
	wantOK(t, run(t, "", "--dry-run", "change", "delete", "1001"))

	wantOK(t, run(t, "", "change", "private", "1001"))
	if srv.Last(t).Path != "changes/1001/private" {
		t.Errorf("private path = %s", srv.Last(t).Path)
	}
	wantOK(t, run(t, "", "change", "private", "1001", "--off"))
	if srv.Last(t).Path != "changes/1001/private.delete" {
		t.Errorf("public path = %s", srv.Last(t).Path)
	}

	wantOK(t, run(t, "", "change", "message", "1001", "-m", "Better subject"))
	if !strings.Contains(string(srv.Last(t).Body), `Better subject\n\nChange-Id: I1111111111111111111111111111111111111111\n`) {
		t.Errorf("message body = %s", srv.Last(t).Body)
	}
	wantOK(t, run(t, "Kept\n\nChange-Id: I2222222222222222222222222222222222222222\n", "change", "message", "1001", "--from", "-"))
	if strings.Count(string(srv.Last(t).Body), "Change-Id") != 1 {
		t.Errorf("message from stdin = %s", srv.Last(t).Body)
	}
	wantCode(t, run(t, "", "change", "message", "1001"), apperr.KindUsage)

	r = run(t, "", "change", "description", "1001")
	wantOK(t, r)
	if r.stdout != "Addresses review\n" {
		t.Errorf("description = %q", r.stdout)
	}
	wantOK(t, run(t, "", "change", "description", "1001", "New text", "-p", "2"))
	if string(srv.Last(t).Body) != `{"description":"New text"}` {
		t.Errorf("description body = %s", srv.Last(t).Body)
	}

	reads := []struct {
		args []string
		want string
	}{
		{[]string{"change", "included-in", "1001"}, "Branches: main, release-1\nTags: none\n"},
		{[]string{"change", "submitted-together", "1001"}, "1002    NEW      Use the widget\n"},
		{[]string{"change", "mergeable", "1001"}, "has conflicts (rebase_always)\n  src/widget.ts\n"},
		{[]string{"change", "actions", "1001"}, "disabled submit       Submit patch set 3\n"},
		{[]string{"change", "pure-revert", "1001"}, "pure revert: true\n"},
		{[]string{"change", "check", "1001"}, `"_number": 1001`},
	}
	for _, tt := range reads {
		r := run(t, "", tt.args...)
		wantOK(t, r)
		if !strings.Contains(r.stdout, tt.want) {
			t.Errorf("%v = %q, want %q", tt.args, r.stdout, tt.want)
		}
	}
	r = run(t, "", "--json", "change", "mergeable", "1001")
	wantOK(t, r)
	if !strings.Contains(r.stdout, `"submit_type": "REBASE_ALWAYS"`) {
		t.Errorf("mergeable json = %s", r.stdout)
	}

	r = run(t, "", "change", "cherry-pick", "1001", "release-1", "--allow-conflicts", "--topic", "backports")
	wantOK(t, r)
	if string(srv.Last(t).Body) != `{"allow_conflicts":true,"destination":"release-1","topic":"backports"}` || !strings.Contains(r.stdout, "as 1030") {
		t.Errorf("cherry-pick sent %s printed %q", srv.Last(t).Body, r.stdout)
	}
}

func TestBlameAndStar(t *testing.T) {
	srv := gerrittest.New(t)
	srv.On("GET", "changes/1001/revisions/current/files/src%2Fwidget.ts/blame", 200, `[
	  {"author": "Pat Example", "id": "bbbb111122223333", "time": 1767000000, "commit_msg": "Add widget dashboard\n\nBody", "ranges": [{"start": 10, "end": 12}]},
	  {"author": "Sam Reviewer", "id": "cccc", "time": 1766000000, "commit_msg": "Initial import", "ranges": [{"start": 1, "end": 9}, {"start": 13, "end": 20}]}
	]`)
	srv.On("PUT", "accounts/self/starred.changes/1001", 204, nil)
	srv.On("DELETE", "accounts/self/starred.changes/1001", 204, nil)
	setupEnv(t, srv, nil)

	r := run(t, "", "blame", "1001", "src/widget.ts", "--base")
	wantOK(t, r)
	golden(t, "blame_human", r.stdout)
	if srv.Last(t).Query.Get("base") != "t" {
		t.Errorf("blame query = %v", srv.Last(t).Query)
	}

	wantOK(t, run(t, "", "star", "1001"))
	if srv.Last(t).Method != "PUT" {
		t.Errorf("star sent %s", srv.Last(t).Method)
	}
	r = run(t, "", "--json", "star", "1001", "--off")
	wantOK(t, r)
	if srv.Last(t).Method != "DELETE" || !strings.Contains(r.stdout, `"starred": false`) {
		t.Errorf("unstar sent %s printed %s", srv.Last(t).Method, r.stdout)
	}
}
