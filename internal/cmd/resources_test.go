package cmd

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrittest"
)

const sha = "dddd000000000000000000000000000000000004"

func TestResourceReadsHitTheRightEndpoints(t *testing.T) {
	srv := gerrittest.New(t).Echo()
	setupEnv(t, srv, nil)

	tests := []struct {
		args  []string
		path  string
		query string
	}{
		{[]string{"project", "show", "demo/app"}, "projects/demo%2Fapp", ""},
		{[]string{"project", "config", "demo/app"}, "projects/demo%2Fapp/config", ""},
		{[]string{"project", "access", "demo/app"}, "projects/demo%2Fapp/access", ""},
		{[]string{"project", "check-access", "demo/app", "--ref", "refs/heads/main", "--permission", "push"}, "projects/demo%2Fapp/check.access", "account=self&perm=push&ref=refs%2Fheads%2Fmain"},
		{[]string{"project", "children", "demo/app"}, "projects/demo%2Fapp/children/", ""},
		{[]string{"project", "labels", "demo/app", "--inherited"}, "projects/demo%2Fapp/labels/", "inherited=true"},
		{[]string{"project", "dashboards", "demo/app"}, "projects/demo%2Fapp/dashboards/", ""},
		{[]string{"project", "commit", "demo/app", sha}, "projects/demo%2Fapp/commits/" + sha, ""},
		{[]string{"branch", "show", "demo/app", "release/1"}, "projects/demo%2Fapp/branches/release%2F1", ""},
		{[]string{"tag", "show", "demo/app", "v1.0"}, "projects/demo%2Fapp/tags/v1.0", ""},
		{[]string{"account", "show"}, "accounts/self/detail", ""},
		{[]string{"account", "show", "alex"}, "accounts/alex/detail", ""},
		{[]string{"account", "capabilities"}, "accounts/self/capabilities", ""},
		{[]string{"account", "prefs"}, "accounts/self/preferences", ""},
		{[]string{"account", "watched"}, "accounts/self/watched.projects", ""},
		{[]string{"account", "emails"}, "accounts/self/emails", ""},
		{[]string{"account", "ssh-keys"}, "accounts/self/sshkeys", ""},
		{[]string{"group", "show", "demo-team"}, "groups/demo-team/detail", ""},
		{[]string{"server", "info"}, "config/server/info", ""},
		{[]string{"server", "capabilities"}, "config/server/capabilities", ""},
	}
	for _, tt := range tests {
		r := run(t, "", tt.args...)
		wantOK(t, r)
		last := srv.Last(t)
		if last.Path != tt.path || last.Query.Encode() != tt.query {
			t.Errorf("%v: requested %s?%s, want %s?%s", tt.args, last.Path, last.Query.Encode(), tt.path, tt.query)
		}
		if !strings.Contains(r.stdout, `"method": "GET"`) {
			t.Errorf("%v: should print the JSON body: %q", tt.args, r.stdout)
		}
	}
}

func TestResourceHumanViews(t *testing.T) {
	srv := gerrittest.New(t)
	srv.On("GET", "projects/", 200, `{"demo/app": {"id": "demo%2Fapp", "description": "The demo app\nSecond line"}, "demo/lib": {"id": "demo%2Flib"}}`)
	srv.On("GET", "projects/demo%2Fapp/branches/", 200, `[{"ref": "HEAD", "revision": "main"}, {"ref": "refs/heads/main", "revision": "`+sha+`"}]`)
	srv.On("GET", "projects/demo%2Fapp/tags/", 200, `[{"ref": "refs/tags/v1.0", "revision": "`+sha+`"}]`)
	srv.On("GET", "accounts/", 200, `[{"_account_id": 1000005, "name": "Alex Sample", "email": "alex@example.com"}]`)
	srv.On("GET", "accounts/self/groups/", 200, `[{"name": "demo-team", "group_id": 7, "description": "Demo reviewers"}]`)
	srv.On("GET", "groups/", 200, `{"demo-team": {"description": "Demo reviewers"}}`)
	srv.On("GET", "groups/demo-team/members/", 200, `[{"_account_id": 1000001, "name": "Pat Example", "email": "pat@example.com"}]`)
	srv.On("GET", "groups/demo-team/groups/", 200, `[]`)
	srv.On("GET", "config/server/version", 200, `"3.6.8"`)
	srv.On("GET", "plugins/", 200, `{"replication": {"version": "v3.6.8"}}`)
	srv.On("GET", "Documentation/", 200, `[{"title": "Submit Requirements", "url": "Documentation/config-submit-requirements.html"}]`)
	srv.On("GET", "projects/demo%2Fapp/branches/HEAD", 200, `{"ref": "HEAD", "revision": "main"}`)
	srv.On("GET", "projects/demo%2Fapp/branches/main", 200, `{"ref": "refs/heads/main", "revision": "`+sha+`"}`)
	srv.On("GET", "projects/demo%2Fapp/commits/"+sha+"/files/README.md/content", 200, base64.StdEncoding.EncodeToString([]byte("# Demo\n")))
	setupEnv(t, srv, nil)

	r := run(t, "", "project", "list", "-p", "demo/", "-n", "5", "--type", "code")
	wantOK(t, r)
	golden(t, "project_list", r.stdout)
	if q := srv.Last(t).Query; q.Get("p") != "demo/" || q.Get("n") != "5" || q.Get("type") != "CODE" || !q.Has("d") {
		t.Errorf("project list query = %v", q)
	}

	views := []struct {
		args []string
		want string
	}{
		{[]string{"branch", "list", "demo/app", "-m", "ma"}, "main                                     dddd0000\n"},
		{[]string{"tag", "list", "demo/app"}, "v1.0 "},
		{[]string{"account", "query", "name:alex"}, "1000005    Alex Sample                  alex@example.com\n"},
		{[]string{"account", "groups"}, "demo-team                                Demo reviewers\n"},
		{[]string{"group", "list", "--owned"}, "demo-team"},
		{[]string{"group", "members", "demo-team", "--recursive"}, "Pat Example"},
		{[]string{"group", "subgroups", "demo-team"}, ""},
		{[]string{"server", "version"}, "3.6.8\n"},
		{[]string{"plugin", "list", "--all"}, "replication                              v3.6.8\n"},
		{[]string{"docs", "search", "submit requirements"}, "Submit Requirements\n  Documentation/config-submit-requirements.html\n"},
		{[]string{"project", "cat", "demo/app", "HEAD", "README.md"}, "# Demo\n"},
	}
	for _, tt := range views {
		r := run(t, "", tt.args...)
		wantOK(t, r)
		if !strings.Contains(r.stdout, tt.want) {
			t.Errorf("%v = %q, want %q", tt.args, r.stdout, tt.want)
		}
	}
	reqs := srv.Requests()
	for _, req := range reqs {
		if req.Path == "Documentation/" && (!req.Anonymous || req.User != "") {
			t.Errorf("docs search must go out anonymously: %+v", req)
		}
		if req.Path == "groups/" && !req.Query.Has("owned") {
			t.Errorf("group list --owned query = %v", req.Query)
		}
		if req.Path == "groups/demo-team/members/" && !req.Query.Has("recursive") {
			t.Errorf("members --recursive query = %v", req.Query)
		}
	}

	r = run(t, "", "--json", "server", "version")
	wantOK(t, r)
	if strings.TrimSpace(r.stdout) != `"3.6.8"` {
		t.Errorf("version json = %q", r.stdout)
	}
	wantCode(t, run(t, "", "project", "commit", "demo/app", "nope"), apperr.KindNotFound)
}

func TestBranchAndTagWrites(t *testing.T) {
	srv := gerrittest.New(t)
	srv.On("PUT", "projects/demo%2Fapp/branches/release-1", 201, `{"ref": "refs/heads/release-1", "revision": "`+sha+`"}`)
	srv.On("PUT", "projects/demo%2Fapp/tags/v1.0", 201, `{"ref": "refs/tags/v1.0", "revision": "`+sha+`"}`)
	srv.On("DELETE", "projects/demo%2Fapp/branches/release-1", 204, nil)
	srv.On("DELETE", "projects/demo%2Fapp/tags/v1.0", 204, nil)
	setupEnv(t, srv, nil)

	r := run(t, "", "branch", "create", "demo/app", "release-1", "--revision", "main")
	wantOK(t, r)
	if string(srv.Last(t).Body) != `{"revision":"main"}` || !strings.Contains(r.stdout, "Created branch release-1 in demo/app") {
		t.Errorf("branch create sent %s printed %q", srv.Last(t).Body, r.stdout)
	}
	wantOK(t, run(t, "", "tag", "create", "demo/app", "v1.0", "-m", "First release"))
	if string(srv.Last(t).Body) != `{"message":"First release"}` {
		t.Errorf("tag create body = %s", srv.Last(t).Body)
	}

	before := len(srv.Writes())
	wantCode(t, run(t, "", "branch", "delete", "demo/app", "release-1"), apperr.KindUsage)
	if len(srv.Writes()) != before {
		t.Error("delete without --yes must not send")
	}
	wantOK(t, run(t, "", "branch", "delete", "demo/app", "release-1", "-y"))
	r = run(t, "", "--json", "tag", "delete", "demo/app", "v1.0", "--yes")
	wantOK(t, r)
	if srv.Last(t).Method != "DELETE" || !strings.Contains(r.stdout, `"tag": "v1.0"`) {
		t.Errorf("tag delete sent %s printed %s", srv.Last(t).Method, r.stdout)
	}
}
