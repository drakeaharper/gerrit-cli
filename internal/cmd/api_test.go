package cmd

import (
	"strings"
	"testing"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/gerrittest"
)

func TestAPIGetPrettyPrints(t *testing.T) {
	srv := gerrittest.New(t)
	srv.On("GET", "changes/", 200, `[{"_number":1001,"subject":"Add widget"}]`)
	setupEnv(t, srv, nil)
	r := run(t, "", "api", "GET", "/a/changes/?q=status:open", "-q", "n=2")
	wantOK(t, r)
	golden(t, "api_get", r.stdout)
	last := srv.Last(t)
	if last.Query.Get("q") != "status:open" || last.Query.Get("n") != "2" {
		t.Errorf("query = %v", last.Query)
	}
}

func TestAPIBodiesAndErrors(t *testing.T) {
	srv := gerrittest.New(t)
	srv.On("POST", "changes/1001/revisions/current/review", 200, `{"labels":{"Code-Review":1}}`)
	srv.On("PUT", "changes/1001/edit/src%2Fmain.go", 204, nil)
	srv.On("POST", "changes/1001/submit", 409, "change is new but not mergeable")
	setupEnv(t, srv, nil)

	r := run(t, `{"message":"LGTM"}`, "api", "POST", "changes/1001/revisions/current/review", "--body", "-")
	wantOK(t, r)
	if got := string(srv.Last(t).Body); got != `{"message":"LGTM"}` {
		t.Errorf("body = %s", got)
	}

	r = run(t, "package main\n", "api", "PUT", "changes/1001/edit/src%2Fmain.go", "--raw-body", "-")
	wantOK(t, r)
	if got := string(srv.Last(t).Body); got != "package main\n" {
		t.Errorf("raw body = %q", got)
	}

	r = run(t, "", "--json", "api", "POST", "changes/1001/submit")
	wantCode(t, r, apperr.KindConflict)
	if !strings.Contains(r.stderr, `"gerrit_message": "change is new but not mergeable"`) {
		t.Errorf("stderr = %s", r.stderr)
	}

	for _, args := range [][]string{
		{"api", "PATCH", "x"},
		{"api", "GET", "x", "-q", "novalue"},
		{"api", "POST", "x", "--body", "{bad"},
		{"api", "POST", "x", "--body", "{}", "--raw-body", "-"},
		{"api", "POST", "x", "--body", "missing-file.json"},
		{"api", "GET", "x?%zz"},
	} {
		wantCode(t, run(t, "", args...), apperr.KindUsage)
	}
}

func TestAPIDryRunSendsNothing(t *testing.T) {
	srv := gerrittest.New(t)
	setupEnv(t, srv, nil)
	r := run(t, "", "--dry-run", "api", "DELETE", "/changes/1001/topic")
	wantOK(t, r)
	if len(srv.Writes()) != 0 {
		t.Fatal("dry run sent a write")
	}
	if !strings.Contains(r.stderr, "dry run: DELETE "+srv.URL+"/a/changes/1001/topic") || !strings.Contains(r.stdout, "nothing sent") {
		t.Errorf("stdout %q stderr %q", r.stdout, r.stderr)
	}
	noSecrets(t, r)
}

func TestAPIRedactsSecrets(t *testing.T) {
	srv := gerrittest.New(t)
	srv.On("PUT", "accounts/self/password.http", 200, `"generated-secret-value"`)
	srv.On("GET", "accounts/self/oauthtoken", 200, `{"username":"pat","access_token":"tok-123","expires_at":"1"}`)
	setupEnv(t, srv, nil)
	r := run(t, "", "api", "PUT", "accounts/self/password.http", "--body", `{"generate":true}`)
	wantOK(t, r)
	if strings.Contains(r.stdout, "generated-secret-value") || !strings.Contains(r.stdout, "[redacted]") {
		t.Errorf("secret printed: %s", r.stdout)
	}
	r = run(t, "", "call", "account.get-oauth-access-token")
	wantOK(t, r)
	if strings.Contains(r.stdout, "tok-123") || !strings.Contains(r.stdout, `"username": "pat"`) {
		t.Errorf("redaction wrong: %s", r.stdout)
	}
	r = run(t, "", "call", "account.get-oauth-access-token", "--show-secret")
	if !strings.Contains(r.stdout, "tok-123") {
		t.Errorf("--show-secret did not show: %s", r.stdout)
	}
}

func TestAPIRawAndDecode(t *testing.T) {
	srv := gerrittest.New(t)
	srv.On("GET", "changes/1001/revisions/current/files/src%2Fmain.go/content", 200, "cGFja2FnZSBtYWluCg==")
	srv.On("GET", "changes/1001/revisions/current/patch", 200, "not json at all")
	setupEnv(t, srv, nil)
	r := run(t, "", "call", "revision.get-content", "change-id=1001", "file-id=src/main.go", "--decode")
	wantOK(t, r)
	if r.stdout != "package main\n" {
		t.Errorf("decoded = %q", r.stdout)
	}
	r = run(t, "", "api", "GET", "changes/1001/revisions/current/patch")
	if r.stdout != "not json at all" {
		t.Errorf("raw = %q", r.stdout)
	}
	r = run(t, "", "api", "GET", "changes/1001/revisions/current/patch", "--decode")
	wantCode(t, r, apperr.KindOther)
}

func TestCallFillsDefaultsAndEscapes(t *testing.T) {
	srv := gerrittest.New(t).Echo()
	setupEnv(t, srv, nil)
	tests := []struct {
		args []string
		path string
	}{
		{[]string{"call", "revision.list-files", "change-id=1001"}, "changes/1001/revisions/current/files/"},
		{[]string{"call", "branch.get", "project-name=demo/app", "branch-id=refs/heads/main"}, "projects/demo%2Fapp/branches/refs%2Fheads%2Fmain"},
		{[]string{"call", "account.list-groups"}, "accounts/self/groups/"},
		{[]string{"call", "change.set-topic", "change-id=1001", "--body", `{"topic":"widgets"}`}, "changes/1001/topic"},
	}
	for _, tt := range tests {
		r := run(t, "", tt.args...)
		wantOK(t, r)
		if got := srv.Last(t).Path; got != tt.path {
			t.Errorf("%v: path %s, want %s", tt.args, got, tt.path)
		}
	}
	if body := string(srv.Last(t).Body); body != `{"topic":"widgets"}` {
		t.Errorf("body %s", body)
	}
	r := run(t, "", "call", "change.abandon", "change-id=1001")
	wantOK(t, r)
	if body := string(srv.Last(t).Body); body != `{}` {
		t.Errorf("default POST body %s", body)
	}
}

func TestCallUsageErrors(t *testing.T) {
	srv := gerrittest.New(t).Echo()
	setupEnv(t, srv, nil)
	tests := []struct {
		args []string
		text string
	}{
		{[]string{"call", "nope.nope"}, "unknown endpoint"},
		{[]string{"call", "branch"}, "did you mean"},
		{[]string{"call", "change.get"}, "needs change-id"},
		{[]string{"call", "change.get", "change=1"}, "path parameters: change-id; query parameters: o, meta"},
		{[]string{"call", "change.get", "1001"}, "key=value"},
		{[]string{"call", "reviewer.delete", "change-id=1"}, "needs account-id"},
	}
	for _, tt := range tests {
		r := run(t, "", tt.args...)
		wantCode(t, r, apperr.KindUsage)
		if !strings.Contains(r.stderr, tt.text) {
			t.Errorf("%v: stderr %q missing %q", tt.args, r.stderr, tt.text)
		}
	}
	r := run(t, "", "call", "revision.list-robot-comments", "change-id=1")
	if !strings.Contains(r.stderr, "deprecated") {
		t.Errorf("no deprecation warning: %s", r.stderr)
	}
}

func TestEndpointsListing(t *testing.T) {
	setupEnv(t, nil, nil)
	r := run(t, "", "endpoints", "--group", "attention")
	wantOK(t, r)
	golden(t, "endpoints_attention", r.stdout)

	r = run(t, "", "--json", "endpoints", "--writes", "topic")
	wantOK(t, r)
	var views []endpointView
	r.json(t, &views)
	if len(views) != 2 || views[0].ID != "change.set-topic" || views[0].DocURL == "" || views[0].Params[0] != "change-id" {
		t.Errorf("views = %+v", views)
	}
	r = run(t, "", "endpoints", "--reads", "password")
	if strings.Contains(r.stdout, "PUT") {
		t.Errorf("--reads showed writes: %s", r.stdout)
	}
	wantCode(t, run(t, "", "endpoints", "zzzz-nothing"), apperr.KindNotFound)
	r = run(t, "", "endpoints", "http-password")
	if !strings.Contains(r.stdout, "dep") || !strings.Contains(r.stdout, "secret") {
		t.Errorf("flags missing: %s", r.stdout)
	}
	if endpointFlags(mustEndpoint(t, "plugin.list")) != "admin" || endpointFlags(mustEndpoint(t, "branch.create")) != "perm" || endpointFlags(mustEndpoint(t, "flow.list")) != "3.7+" {
		t.Error("endpointFlags wrong")
	}
}

func TestEndpointCompletion(t *testing.T) {
	ids, _ := completeEndpointIDs(callCmd, nil, "attention.")
	if len(ids) != 4 {
		t.Errorf("completions = %v", ids)
	}
	params, _ := completeEndpointIDs(callCmd, []string{"branch.get"}, "")
	if strings.Join(params, " ") != "project-name= branch-id=" {
		t.Errorf("param completions = %v", params)
	}
	if none, _ := completeEndpointIDs(callCmd, []string{"x.y"}, ""); none != nil {
		t.Error("unknown endpoint completed")
	}
}

func mustEndpoint(t *testing.T, id string) gerrit.Endpoint {
	t.Helper()
	e, ok := gerrit.FindEndpoint(id)
	if !ok {
		t.Fatalf("no endpoint %s", id)
	}
	return e
}
