package cmd

import (
	"strings"
	"testing"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/gerrittest"
)

func TestListQueriesAndJSON(t *testing.T) {
	srv := gerrittest.New(t)
	changeFixtures(srv)
	setupEnv(t, srv, nil)

	r := run(t, "", "--json", "list", "--reviewer", "-n", "5")
	wantOK(t, r)
	golden(t, "list_reviewer_json", r.stdout)
	q := srv.Last(t).Query
	if q.Get("q") != "reviewer:test.user status:open" || q.Get("n") != "5" {
		t.Errorf("query = %v", q)
	}
	var views []changeView
	r.json(t, &views)
	if views[0].Reviewable == nil || !*views[0].Reviewable || len(views[0].BlockedBy) != 0 {
		t.Errorf("default rules should not block on Verified-1: %+v", views[0])
	}

	r = run(t, "", "list")
	wantOK(t, r)
	golden(t, "list_human", r.stdout)
	if srv.Last(t).Query.Get("q") != "owner:test.user status:open" {
		t.Errorf("owner query = %v", srv.Last(t).Query)
	}

	r = run(t, "", "list", "--reviewer")
	wantOK(t, r)
	golden(t, "list_reviewer_human", r.stdout)
}

func TestTeamAndSearch(t *testing.T) {
	srv := gerrittest.New(t)
	changeFixtures(srv)
	setupEnv(t, srv, map[string]any{"reviewability": map[string]any{"blocking_labels": map[string]int{"Verified": -1}}})

	r := run(t, "", "--json", "team", "-f", "project:demo/app")
	wantOK(t, r)
	var views []changeView
	r.json(t, &views)
	if len(views) != 1 || views[0].Reviewable == nil || *views[0].Reviewable || views[0].BlockedBy[0] != "Verified=-1" {
		t.Errorf("views = %+v", views)
	}
	if q := srv.Last(t).Query.Get("q"); !strings.Contains(q, "reviewer:test.user") || !strings.HasSuffix(q, " project:demo/app") {
		t.Errorf("team query = %s", q)
	}
	r = run(t, "", "team")
	wantOK(t, r)
	golden(t, "team_human", r.stdout)

	r = run(t, "", "--json", "search", "topic:widgets", "is:open")
	wantOK(t, r)
	if srv.Last(t).Query.Get("q") != "topic:widgets is:open" {
		t.Errorf("search query = %v", srv.Last(t).Query)
	}
	views = nil
	r.json(t, &views)
	if views[0].URL != srv.URL+"/c/demo%2Fapp/+/1001" || views[0].Labels["Verified"].Value != -1 || views[0].Labels["Code-Review"].Value != 1 {
		t.Errorf("view = %+v", views[0])
	}
	r = run(t, "", "search", "--detailed", "topic:widgets")
	wantOK(t, r)
	golden(t, "search_detailed", r.stdout)
}

func TestDetailsHumanAndJSON(t *testing.T) {
	srv := gerrittest.New(t)
	changeFixtures(srv)
	srv.On("GET", "changes/1001/revisions/aaaa000000000000000000000000000000000003/files", 200, `{"/COMMIT_MSG":{},"src/widget.ts":{"status":"M","lines_inserted":10,"lines_deleted":2},"src/new.ts":{"status":"A","lines_inserted":5}}`)
	setupEnv(t, srv, nil)

	r := run(t, "", "details", "1001", "--files")
	wantOK(t, r)
	golden(t, "details_files", r.stdout)

	r = run(t, "", "--json", "show", "1001", "--files")
	wantOK(t, r)
	var raw map[string]any
	r.json(t, &raw)
	if raw["_number"].(float64) != 1001 {
		t.Errorf("raw = %v", raw)
	}
	if o := srv.Last(t).Query["o"]; !contains(o, "CURRENT_FILES") || !contains(o, "SUBMIT_REQUIREMENTS") {
		t.Errorf("options = %v", o)
	}
	wantCode(t, run(t, "", "details", "not a change"), apperr.KindUsage)
	wantCode(t, run(t, "", "details", "4242"), apperr.KindNotFound)
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func TestCommentsHumanAndJSON(t *testing.T) {
	srv := gerrittest.New(t)
	changeFixtures(srv)
	setupEnv(t, srv, nil)

	r := run(t, "", "comments", "1001", "--all")
	wantOK(t, r)
	golden(t, "comments_all", r.stdout)

	r = run(t, "", "--json", "comments", "1001")
	wantOK(t, r)
	golden(t, "comments_json", r.stdout)
	var threads []threadView
	r.json(t, &threads)
	if len(threads) != 1 || threads[0].Resolved || len(threads[0].Comments) != 2 || threads[0].Comments[1].InReplyTo != "c1" {
		t.Errorf("threads = %+v", threads)
	}
}

func TestWriteCommandsSendTheRightRequests(t *testing.T) {
	srv := gerrittest.New(t)
	changeFixtures(srv)
	rev := "changes/1001/revisions/aaaa000000000000000000000000000000000003/review"
	srv.On("POST", rev, 200, `{}`)
	srv.On("POST", "changes/1001/revisions/current/review", 200, `{}`)
	srv.On("POST", "changes/1001/reviewers", 200, `{}`)
	srv.On("POST", "changes/1001/reviewers/self/delete", 204, nil)
	srv.On("POST", "changes/1002/reviewers/self/delete", 404, "Not found: 1002")
	srv.On("POST", "changes/1001/rebase", 200, changeJSON)
	setupEnv(t, srv, nil)

	tests := []struct {
		args  []string
		path  string
		check func(t *testing.T, body gerrittest.Recorded)
	}{
		{[]string{"vote", "1001", "--cr", "+2", "-l", "Verified=1", "-m", "LGTM"}, rev, func(t *testing.T, b gerrittest.Recorded) {
			var in gerrit.ReviewInput
			b.JSON(t, &in)
			if in.Labels["Code-Review"] != 2 || in.Labels["Verified"] != 1 || in.Message != "LGTM" {
				t.Errorf("vote = %+v", in)
			}
		}},
		{[]string{"vote", "1001", "-m", "just a note"}, rev, func(t *testing.T, b gerrittest.Recorded) {
			if strings.Contains(string(b.Body), "labels") {
				t.Errorf("message-only vote sent labels: %s", b.Body)
			}
		}},
		{[]string{"comment", "1001", "-m", "change-level"}, rev, nil},
		{[]string{"comments", "add", "1001", "-f", "src/widget.ts", "-l", "3", "-m", "nit"}, rev, func(t *testing.T, b gerrittest.Recorded) {
			if !strings.Contains(string(b.Body), `"src/widget.ts":[{"line":3,"message":"nit","unresolved":true}]`) {
				t.Errorf("body = %s", b.Body)
			}
		}},
		{[]string{"share", "1001", "-r", "sam", "--cc", "demo-team"}, "changes/1001/reviewers", func(t *testing.T, b gerrittest.Recorded) {
			if string(b.Body) != `{"reviewer":"demo-team","state":"CC"}` {
				t.Errorf("body = %s", b.Body)
			}
		}},
		{[]string{"unshare", "1001"}, "changes/1001/reviewers/self/delete", nil},
		{[]string{"rebase", "1001", "--base", "main", "--allow-conflicts"}, "changes/1001/rebase", func(t *testing.T, b gerrittest.Recorded) {
			if string(b.Body) != `{"allow_conflicts":true,"base":"main"}` {
				t.Errorf("body = %s", b.Body)
			}
		}},
		{[]string{"retrigger", "1001"}, "changes/1001/revisions/current/review", func(t *testing.T, b gerrittest.Recorded) {
			if string(b.Body) != `{"message":"__TRIGGER_CANVAS_LMS__"}` {
				t.Errorf("body = %s", b.Body)
			}
		}},
	}
	for _, tt := range tests {
		r := run(t, "", tt.args...)
		wantOK(t, r)
		if !strings.Contains(r.stdout, "✓") {
			t.Errorf("%v: no success line: %q", tt.args, r.stdout)
		}
		last := srv.Writes()[len(srv.Writes())-1]
		if last.Path != tt.path {
			t.Errorf("%v: wrote %s, want %s", tt.args, last.Path, tt.path)
		}
		if tt.check != nil {
			tt.check(t, last)
		}
	}

	r := run(t, "", "--json", "unshare", "1001", "1002")
	wantCode(t, r, apperr.KindNotFound)
	if !strings.Contains(r.stdout, `"error": "gerrit: 404`) {
		t.Errorf("stdout = %s", r.stdout)
	}
	wantCode(t, run(t, "", "share", "1001"), apperr.KindUsage)
	wantCode(t, run(t, "", "vote", "1001"), apperr.KindUsage)
	wantCode(t, run(t, "", "vote", "1001", "-l", "Verified"), apperr.KindUsage)

	before := len(srv.Writes())
	r = run(t, "", "--dry-run", "--json", "vote", "1001", "--cr", "-1")
	wantOK(t, r)
	if len(srv.Writes()) != before || strings.TrimSpace(r.stdout) != "{\n  \"dry_run\": true\n}" {
		t.Errorf("dry run: writes %d->%d stdout %q", before, len(srv.Writes()), r.stdout)
	}
}

func TestFailuresJSON(t *testing.T) {
	srv := gerrittest.New(t)
	srv.On("GET", "changes/1001/messages", 200, `[{"id":"m1","author":{"name":"Service Cloud Jenkins"},"message":"Patch Set 3: Verified-1\n\n[Build summary report](https://jenkins.inst-ci.net/job/Canvas/job/demo/12/build-summary-report/)\n\nTest failures:\n[Widget spec](https://jenkins.inst-ci.net/job/Canvas/job/demo/12/test?L=1)"}]`)
	srv.On("GET", "changes/1002/messages", 200, `[]`)
	setupEnv(t, srv, nil)
	r := run(t, "", "--json", "failures", "1001")
	wantOK(t, r)
	golden(t, "failures_json", r.stdout)
	r = run(t, "", "failures", "1001")
	wantOK(t, r)
	golden(t, "failures_human", r.stdout)
	r = run(t, "", "--json", "failures", "1002")
	if strings.TrimSpace(r.stdout) != "{\n  \"found\": false\n}" {
		t.Errorf("stdout = %q", r.stdout)
	}
}

func TestVersionJSONAndErrors(t *testing.T) {
	setupEnv(t, nil, nil)
	r := run(t, "", "--json", "version")
	if strings.TrimSpace(r.stdout) != "{\n  \"build_time\": \"now\",\n  \"version\": \"test\"\n}" {
		t.Errorf("version = %q", r.stdout)
	}
	r = run(t, "", "--json", "nosuchcommand")
	wantCode(t, r, apperr.KindUsage)
	if !strings.Contains(r.stderr, `"kind": "usage"`) {
		t.Errorf("stderr = %s", r.stderr)
	}
	r = run(t, "", "version")
	if r.stdout != "gerry version test (built now)\n" {
		t.Errorf("stdout = %q", r.stdout)
	}
}
