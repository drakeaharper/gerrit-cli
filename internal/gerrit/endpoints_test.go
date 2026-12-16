package gerrit

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/drakeaharper/gerrit-cli/internal/gerrittest"
)

var sampleParams = map[string]string{
	"change-id":                        "demo~main~I0123456789abcdef0123456789abcdef01234567",
	"revision-id":                      "current",
	"account-id":                       "self",
	"project-name":                     "demo/app",
	"child-project-name":               "demo/app-child",
	"branch-id":                        "refs/heads/main",
	"tag-id":                           "v1.0.0",
	"commit-id":                        "0123456789abcdef0123456789abcdef01234567",
	"file-id":                          "src/main.go",
	"comment-id":                       "c0ffee00_11111111",
	"draft-id":                         "d00d0000_22222222",
	"robot-comment-id":                 "r0b0t000_33333333",
	"change-message-id":                "m3554ge0_44444444",
	"label-id":                         "Code-Review",
	"label-name":                       "Code-Review",
	"group-id":                         "demo-reviewers",
	"subgroup-id":                      "demo-qa",
	"group-name":                       "demo-reviewers",
	"username":                         "pat.example",
	"email-id":                         "pat@example.com",
	"ssh-key-id":                       "1",
	"gpg-key-id":                       "AFC8A49B",
	"capability-id":                    "createProject",
	"dashboard-id":                     "main:review",
	"submit-requirement-name":          "Code-Review",
	"submit-requirement-template-name": "default",
	"plugin-id":                        "delete-project",
	"cache-name":                       "accounts",
	"task-id":                          "1e688bea",
	"metric-id":                        "caches/memory_cached",
	"index-name":                       "changes",
	"index-version":                    "85",
	"experiment-name":                  "UiFeature__example",
	"fix-id":                           "f1x00000_55555555",
	"flow-id":                          "flow-1",
	"token-id":                         "laptop",
}

func TestEndpointRegistryShape(t *testing.T) {
	idPattern := regexp.MustCompile(`^[a-z-]+\.[a-z0-9-]+$`)
	seen := map[string]bool{}
	for _, e := range Endpoints {
		if !idPattern.MatchString(e.ID) {
			t.Errorf("bad id %q", e.ID)
		}
		if seen[e.ID] {
			t.Errorf("duplicate id %q", e.ID)
		}
		seen[e.ID] = true
		switch e.Method {
		case "GET", "POST", "PUT", "DELETE":
		default:
			t.Errorf("%s: bad method %q", e.ID, e.Method)
		}
		if !strings.HasPrefix(e.Path, "/") || strings.ContainsAny(e.Path, "? \n#") {
			t.Errorf("%s: bad path %q", e.ID, e.Path)
		}
		if e.Title == "" || !strings.HasPrefix(e.Doc, "rest-api-") {
			t.Errorf("%s: missing title or doc", e.ID)
		}
		switch e.Requires {
		case "", "admin", "permission":
		default:
			t.Errorf("%s: bad requires %q", e.ID, e.Requires)
		}
		for _, p := range e.Params() {
			if _, ok := sampleParams[p]; !ok {
				t.Errorf("%s: no sample value for param %q", e.ID, p)
			}
		}
	}
	if len(Endpoints) < 335 {
		t.Errorf("registry has %d endpoints, want at least 335", len(Endpoints))
	}
}

// TestEveryEndpointRoundTrips sends one request per registry row through the
// real client and checks Gerrit would see the right method and escaped path.
func TestEveryEndpointRoundTrips(t *testing.T) {
	srv := gerrittest.New(t).Echo()
	c := newTestClient(t, srv)
	for _, e := range Endpoints {
		t.Run(e.ID, func(t *testing.T) {
			path, err := e.Expand(sampleParams)
			if err != nil {
				t.Fatal(err)
			}
			req := Request{Method: e.Method, Path: path}
			if e.Method == http.MethodPost || e.Method == http.MethodPut {
				req.Body = map[string]any{}
			}
			if len(e.Query) > 0 {
				req.Query = url.Values{e.Query[0]: {"1"}}
			}
			var got struct{ Method, Path, Query string }
			if err := c.JSON(context.Background(), req, &got); err != nil {
				t.Fatal(err)
			}
			if got.Method != e.Method {
				t.Errorf("method %s, want %s", got.Method, e.Method)
			}
			want := e.Path
			for name, v := range sampleParams {
				want = strings.ReplaceAll(want, "{"+name+"}", url.PathEscape(v))
			}
			if got.Path != strings.TrimPrefix(want, "/") {
				t.Errorf("path %s, want %s", got.Path, want)
			}
			if len(e.Query) > 0 && got.Query != e.Query[0]+"=1" {
				t.Errorf("query %q", got.Query)
			}
		})
	}
}

func TestExpandEscapesAndReportsMissing(t *testing.T) {
	e, ok := FindEndpoint("revision.get-content")
	if !ok {
		t.Fatal("revision.get-content missing")
	}
	got, err := e.Expand(map[string]string{"change-id": "1001", "revision-id": "2", "file-id": "src/a b.go"})
	if err != nil || got != "changes/1001/revisions/2/files/src%2Fa%20b.go/content" {
		t.Errorf("Expand = %q, %v", got, err)
	}
	_, err = e.Expand(map[string]string{"change-id": "1001"})
	if err == nil || !strings.Contains(err.Error(), "revision-id, file-id") {
		t.Errorf("missing params error = %v", err)
	}
	if e.Group() != "revision" || !strings.HasPrefix(e.DocURL(), DocsBaseURL) || e.Writes() || e.String() != "GET "+e.Path {
		t.Errorf("accessors wrong for %+v", e)
	}
}

func TestFindAndSuggestEndpoints(t *testing.T) {
	if _, ok := FindEndpoint("nope.nope"); ok {
		t.Error("found a missing endpoint")
	}
	got := SuggestEndpoints("branch list")
	if len(got) == 0 || got[0] != "branch.list" {
		t.Errorf("SuggestEndpoints = %v", got)
	}
	if SuggestEndpoints("") != nil {
		t.Error("empty query should suggest nothing")
	}
	groups := EndpointGroups()
	if groups[0] != "change" || len(groups) < 20 {
		t.Errorf("groups = %v", groups)
	}
}

func TestMatchEndpoint(t *testing.T) {
	tests := []struct{ method, path, want string }{
		{"GET", "/changes/1001", "change.get"},
		{"GET", "changes/1001/detail", "change.get-detail"},
		{"GET", "/changes/1001/revisions/current/files/src%2Fmain.go/content", "revision.get-content"},
		{"GET", "/changes/?q=is:open", "change.query"},
		{"PUT", "/accounts/self/password.http", "account.set-generate-http-password"},
		{"POST", "/changes/1001/reviewers/pat/delete", "reviewer.delete-post"},
		{"GET", "/plugins/example/custom-endpoint", ""},
	}
	for _, tt := range tests {
		e, ok := MatchEndpoint(tt.method, tt.path)
		if (tt.want == "") == ok || e.ID != tt.want {
			t.Errorf("MatchEndpoint(%s %s) = %q, %v; want %q", tt.method, tt.path, e.ID, ok, tt.want)
		}
	}
}
