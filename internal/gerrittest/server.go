// Package gerrittest runs a fake Gerrit REST server for tests. Fixtures must
// use invented people, projects and change numbers.
package gerrittest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

const (
	User     = "test.user"
	Password = "not-a-real-secret"
)

type Recorded struct {
	Method string
	Path   string
	Query  url.Values
	Body   []byte
	User   string
	Accept string
	// Anonymous is true when the request skipped the /a/ prefix.
	Anonymous bool
}

func (r Recorded) JSON(t testing.TB, out any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, out); err != nil {
		t.Fatalf("request body for %s %s is not JSON: %v\n%s", r.Method, r.Path, err, r.Body)
	}
}

type route struct {
	method, path string
	handler      http.HandlerFunc
}

type Server struct {
	*httptest.Server
	mu       sync.Mutex
	routes   []route
	requests []Recorded
	echo     bool
}

func New(t testing.TB) *Server {
	s := &Server{}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)
	return s
}

// Echo makes every unmatched request succeed with a JSON summary of itself.
func (s *Server) Echo() *Server {
	s.echo = true
	return s
}

// On registers a fixture. path is relative to /a/ and matched against the
// escaped request path; body is written as JSON unless it is a string or
// []byte.
func (s *Server) On(method, path string, status int, body any) {
	s.OnFunc(method, path, func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, status, body)
	})
}

func (s *Server) OnFunc(method, path string, h http.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.routes = append([]route{{method: method, path: strings.TrimPrefix(path, "/")}}, s.routes...)
	s.routes[0].handler = h
}

func WriteJSON(w http.ResponseWriter, status int, body any) {
	var data []byte
	switch b := body.(type) {
	case nil:
	case string:
		data = []byte(b)
	case []byte:
		data = b
	default:
		data, _ = json.Marshal(b)
	}
	if status >= 400 {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(status)
		_, _ = w.Write(data)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		_, _ = fmt.Fprintf(w, ")]}'\n%s", data)
	}
}

func (s *Server) Requests() []Recorded {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Recorded(nil), s.requests...)
}

func (s *Server) Last(t testing.TB) Recorded {
	t.Helper()
	reqs := s.Requests()
	if len(reqs) == 0 {
		t.Fatal("no requests recorded")
	}
	return reqs[len(reqs)-1]
}

// Writes returns the recorded requests that were not GET.
func (s *Server) Writes() []Recorded {
	var out []Recorded
	for _, r := range s.Requests() {
		if r.Method != http.MethodGet {
			out = append(out, r)
		}
	}
	return out
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))
	user, _, _ := r.BasicAuth()
	escaped := r.URL.EscapedPath()
	path := strings.TrimPrefix(strings.TrimPrefix(escaped, "/a/"), "/")
	rec := Recorded{Method: r.Method, Path: path, Query: r.URL.Query(), Body: body, User: user,
		Accept: r.Header.Get("Accept"), Anonymous: !strings.HasPrefix(escaped, "/a/")}
	s.mu.Lock()
	s.requests = append(s.requests, rec)
	routes := s.routes
	s.mu.Unlock()

	if _, pw, ok := r.BasicAuth(); ok && pw != Password {
		WriteJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	for _, rt := range routes {
		if rt.method == r.Method && rt.path == path {
			rt.handler(w, r)
			return
		}
	}
	if s.echo {
		WriteJSON(w, http.StatusOK, map[string]any{"method": r.Method, "path": path, "query": r.URL.RawQuery})
		return
	}
	WriteJSON(w, http.StatusNotFound, "Not found: "+path)
}
