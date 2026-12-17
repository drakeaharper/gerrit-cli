package gerrit

import (
	"bytes"
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrittest"
)

func newTestClient(t *testing.T, srv *gerrittest.Server) *Client {
	t.Helper()
	c, err := NewClient(srv.URL, gerrittest.User, gerrittest.Password)
	if err != nil {
		t.Fatal(err)
	}
	c.sleep = func(context.Context, time.Duration) error { return nil }
	return c
}

func TestStripXSSI(t *testing.T) {
	tests := []struct{ in, want string }{
		{")]}'\n{\"a\":1}", `{"a":1}`},
		{")]}'\r\n[]", `[]`},
		{")]}'[]", `[]`},
		{`{"a":1}`, `{"a":1}`},
		{"", ""},
	}
	for _, tt := range tests {
		if got := string(StripXSSI([]byte(tt.in))); got != tt.want {
			t.Errorf("StripXSSI(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestNewClientRejectsBadURL(t *testing.T) {
	for _, raw := range []string{"", "gerrit.example.com", "://x"} {
		if _, err := NewClient(raw, "u", "p"); apperr.KindOf(err) != apperr.KindConfig {
			t.Errorf("NewClient(%q) error kind = %v, want config", raw, apperr.KindOf(err))
		}
	}
}

func TestURLKeepsEscapedSegmentsAndPrefix(t *testing.T) {
	c, _ := NewClient("https://review.example.org/gerrit/", "u", "p")
	got := c.URL(Request{Path: "projects/" + url.PathEscape("demo/app") + "/branches", Query: url.Values{"n": {"5"}}})
	want := "https://review.example.org/gerrit/a/projects/demo%2Fapp/branches?n=5"
	if got != want {
		t.Errorf("URL = %s, want %s", got, want)
	}
	if got := c.URL(Request{Path: "/Documentation/", Anonymous: true}); got != "https://review.example.org/gerrit/Documentation/" {
		t.Errorf("anonymous URL = %s", got)
	}
}

func TestDoSendsAuthAndDecodes(t *testing.T) {
	srv := gerrittest.New(t)
	srv.On("GET", "changes/1001", 200, map[string]any{"_number": 1001, "subject": "Add widget"})
	c := newTestClient(t, srv)
	var ch Change
	if err := c.Get(context.Background(), "changes/1001", nil, &ch); err != nil {
		t.Fatal(err)
	}
	if ch.Number != 1001 || ch.Subject != "Add widget" {
		t.Errorf("decoded %+v", ch)
	}
	if got := srv.Last(t).User; got != gerrittest.User {
		t.Errorf("basic auth user = %q", got)
	}
}

func TestDoErrorKinds(t *testing.T) {
	tests := []struct {
		status int
		body   string
		kind   apperr.Kind
		text   string
	}{
		{400, "file src/a.go not found in revision 1001,3", apperr.KindBadRequest, "not found in revision"},
		{401, "Unauthorized", apperr.KindAuth, "gerry auth status"},
		{403, "restricted to administrators", apperr.KindForbidden, "restricted to administrators"},
		{404, "Not found: 99999", apperr.KindNotFound, "Not found: 99999"},
		{409, "change is new but not mergeable", apperr.KindConflict, "not mergeable"},
		{412, "precondition failed", apperr.KindConflict, "412"},
		{422, "unprocessable", apperr.KindBadRequest, "unprocessable"},
		{500, "<html>boom</html>", apperr.KindNetwork, "500 Internal Server Error on POST /changes/1001/submit"},
		{418, "teapot", apperr.KindOther, "teapot"},
	}
	for _, tt := range tests {
		srv := gerrittest.New(t)
		srv.On("POST", "changes/1001/submit", tt.status, tt.body)
		c := newTestClient(t, srv)
		err := c.Post(context.Background(), "changes/1001/submit", map[string]any{}, nil)
		if apperr.KindOf(err) != tt.kind {
			t.Errorf("status %d: kind = %v, want %v (%v)", tt.status, apperr.KindOf(err), tt.kind, err)
		}
		if err == nil || !strings.Contains(err.Error(), tt.text) {
			t.Errorf("status %d: error %q does not contain %q", tt.status, err, tt.text)
		}
		if strings.Contains(err.Error(), "<html>") {
			t.Errorf("status %d: HTML body leaked into error", tt.status)
		}
		if len(srv.Requests()) != 1 {
			t.Errorf("status %d: POST sent %d times, want exactly once", tt.status, len(srv.Requests()))
		}
	}
}

func TestDoRetriesIdempotentRequests(t *testing.T) {
	srv := gerrittest.New(t)
	calls := 0
	srv.OnFunc("GET", "config/server/version", func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			w.Header().Set("Retry-After", "1")
			gerrittest.WriteJSON(w, http.StatusServiceUnavailable, "busy")
			return
		}
		gerrittest.WriteJSON(w, 200, `"3.6.8"`)
	})
	c := newTestClient(t, srv)
	var slept []time.Duration
	c.sleep = func(_ context.Context, d time.Duration) error { slept = append(slept, d); return nil }
	var v string
	if err := c.Get(context.Background(), "config/server/version", nil, &v); err != nil {
		t.Fatal(err)
	}
	if v != "3.6.8" || calls != 3 {
		t.Errorf("version %q after %d calls", v, calls)
	}
	if len(slept) != 2 || slept[0] != time.Second {
		t.Errorf("slept %v, want two waits honoring Retry-After", slept)
	}
}

func TestDoGivesUpAfterRetries(t *testing.T) {
	srv := gerrittest.New(t)
	srv.On("GET", "changes/", http.StatusBadGateway, "bad gateway")
	c := newTestClient(t, srv)
	err := c.Get(context.Background(), "changes/", nil, nil)
	if apperr.KindOf(err) != apperr.KindNetwork {
		t.Errorf("kind = %v", apperr.KindOf(err))
	}
	if n := len(srv.Requests()); n != 1+defaultRetries {
		t.Errorf("sent %d requests, want %d", n, 1+defaultRetries)
	}
}

func TestDoNetworkError(t *testing.T) {
	c, _ := NewClient("http://127.0.0.1:1", "u", "p")
	c.sleep = func(context.Context, time.Duration) error { return nil }
	err := c.Get(context.Background(), "changes/", nil, nil)
	if apperr.KindOf(err) != apperr.KindNetwork || apperr.ExitCode(err) != 9 {
		t.Errorf("err = %v kind %v", err, apperr.KindOf(err))
	}
}

func TestDoTimeout(t *testing.T) {
	srv := gerrittest.New(t)
	srv.OnFunc("GET", "changes/", func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})
	c := newTestClient(t, srv)
	c.Timeout = 50 * time.Millisecond
	err := c.Get(context.Background(), "changes/", nil, nil)
	if apperr.KindOf(err) != apperr.KindNetwork {
		t.Errorf("err = %v", err)
	}
}

func TestDryRunSkipsWritesButNotReads(t *testing.T) {
	srv := gerrittest.New(t)
	srv.On("GET", "changes/1001", 200, map[string]any{"_number": 1001})
	c := newTestClient(t, srv)
	var out bytes.Buffer
	c.DryRun, c.DryRunOut = true, &out
	if err := c.Get(context.Background(), "changes/1001", nil, &Change{}); err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	if err := c.Post(context.Background(), "changes/1001/revisions/current/review", map[string]any{"message": "LGTM"}, &result); err != nil {
		t.Fatal(err)
	}
	if len(srv.Writes()) != 0 {
		t.Fatalf("dry run sent %d writes", len(srv.Writes()))
	}
	if result != nil {
		t.Errorf("dry run decoded a result: %v", result)
	}
	got := out.String()
	if !strings.Contains(got, "dry run: POST "+srv.URL+"/a/changes/1001/revisions/current/review") || !strings.Contains(got, `"message": "LGTM"`) {
		t.Errorf("dry run output:\n%s", got)
	}
	if strings.Contains(got, gerrittest.Password) {
		t.Error("dry run output contains the password")
	}
}

func TestRawBodyAndContentType(t *testing.T) {
	srv := gerrittest.New(t)
	var gotType string
	srv.OnFunc("PUT", "changes/1001/edit/src%2Fmain.go", func(w http.ResponseWriter, r *http.Request) {
		gotType = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusNoContent)
	})
	c := newTestClient(t, srv)
	_, err := c.Do(context.Background(), Request{Method: "put", Path: "changes/1001/edit/" + url.PathEscape("src/main.go"), RawBody: []byte("package main\n"), ContentType: "application/octet-stream"})
	if err != nil {
		t.Fatal(err)
	}
	if gotType != "application/octet-stream" || string(srv.Last(t).Body) != "package main\n" {
		t.Errorf("content type %q body %q", gotType, srv.Last(t).Body)
	}
}

func TestBadJSONResponse(t *testing.T) {
	srv := gerrittest.New(t)
	srv.On("GET", "changes/1001", 200, "{not json")
	c := newTestClient(t, srv)
	if err := c.Get(context.Background(), "changes/1001", nil, &Change{}); err == nil || !strings.Contains(err.Error(), "decode response") {
		t.Errorf("err = %v", err)
	}
}

func TestEncodeBodyError(t *testing.T) {
	c, _ := NewClient("https://review.example.org", "u", "p")
	_, err := c.Do(context.Background(), Request{Method: "POST", Path: "x", Body: map[string]any{"bad": make(chan int)}})
	if apperr.KindOf(err) != apperr.KindUsage {
		t.Errorf("err = %v", err)
	}
}

func TestGuardRedirectDropsAuthAcrossHosts(t *testing.T) {
	first, _ := http.NewRequest("GET", "https://review.example.org/a/x", nil)
	next, _ := http.NewRequest("GET", "https://cdn.example.net/x", nil)
	next.Header.Set("Authorization", "Basic abc")
	if err := guardRedirect(next, []*http.Request{first}); err != nil {
		t.Fatal(err)
	}
	if next.Header.Get("Authorization") != "" {
		t.Error("Authorization kept across hosts")
	}
	down, _ := http.NewRequest("GET", "http://review.example.org/a/x", nil)
	if err := guardRedirect(down, []*http.Request{first}); err == nil {
		t.Error("https to http downgrade allowed")
	}
	many := make([]*http.Request, 10)
	for i := range many {
		many[i] = first
	}
	if err := guardRedirect(next, many); err == nil {
		t.Error("redirect loop allowed")
	}
}

func TestRetryAfterParsing(t *testing.T) {
	h := http.Header{}
	if retryAfter(h) != 0 {
		t.Error("empty header")
	}
	h.Set("Retry-After", "3")
	if retryAfter(h) != 3*time.Second {
		t.Error("seconds")
	}
	h.Set("Retry-After", "9999")
	if retryAfter(h) != maxRetryDelay {
		t.Error("cap")
	}
	h.Set("Retry-After", time.Now().Add(-time.Hour).UTC().Format(http.TimeFormat))
	if retryAfter(h) != 0 {
		t.Error("past date")
	}
	h.Set("Retry-After", "soon")
	if retryAfter(h) != 0 {
		t.Error("garbage")
	}
}

func TestRetryableError(t *testing.T) {
	if retryableError(context.Canceled) || retryableError(errors.New("x")) {
		t.Error("non-network errors must not retry")
	}
	if !retryableError(&url.Error{Op: "Get", Err: &net.OpError{Op: "read", Err: errors.New("reset")}}) {
		t.Error("op error should retry")
	}
}

func TestPaginate(t *testing.T) {
	data := []int{1, 2, 3, 4, 5, 6, 7}
	fetch := func(start, n int) ([]int, bool, error) {
		end := min(start+n, len(data))
		return data[start:end], end < len(data), nil
	}
	tests := []struct {
		page, limit int
		want        int
	}{
		{3, 0, 7}, {3, 5, 5}, {10, 0, 7}, {2, 1, 1},
	}
	for _, tt := range tests {
		got, err := Paginate(tt.page, tt.limit, fetch)
		if err != nil || len(got) != tt.want {
			t.Errorf("Paginate(%d,%d) = %v, %v", tt.page, tt.limit, got, err)
		}
	}
	_, err := Paginate(2, 0, func(int, int) ([]int, bool, error) { return nil, false, errors.New("boom") })
	if err == nil {
		t.Error("error not returned")
	}
}

func TestPathEscapesSegments(t *testing.T) {
	if got := Path("projects", "demo/app", "branches", "refs/heads/main"); got != "projects/demo%2Fapp/branches/refs%2Fheads%2Fmain" {
		t.Errorf("Path = %s", got)
	}
}
