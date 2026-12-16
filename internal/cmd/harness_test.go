package cmd

import (
	"bytes"
	"encoding/json"
	"flag"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrittest"
	"github.com/drakeaharper/gerrit-cli/internal/utils"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var update = flag.Bool("update", false, "rewrite golden files")

type result struct {
	stdout string
	stderr string
	code   int
}

func (r result) json(t *testing.T, out any) {
	t.Helper()
	if err := json.Unmarshal([]byte(r.stdout), out); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, r.stdout)
	}
}

var runMu sync.Mutex

// setupEnv points gerry at srv with a synthetic config in a temp HOME.
func setupEnv(t *testing.T, srv *gerrittest.Server, extra map[string]any) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	utils.Now = func() time.Time { return time.Date(2026, 1, 7, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { utils.Now = time.Now })
	for _, v := range []string{"GERRIT_SERVER", "GERRIT_URL", "GERRIT_PORT", "GERRIT_USER", "GERRIT_HTTP_PASSWORD", "GERRIT_TOKEN", "GERRIT_PROJECT", "NETRC", "NO_COLOR"} {
		t.Setenv(v, "")
	}
	cfg := map[string]any{"server": "review.example.org", "port": 29418, "user": gerrittest.User, "http_password": gerrittest.Password}
	if srv != nil {
		cfg["url"] = srv.URL
	}
	for k, v := range extra {
		cfg[k] = v
	}
	data, _ := json.Marshal(cfg)
	path := filepath.Join(home, ".gerry", "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GERRY_CONFIG", path)
	return home
}

func resetFlags(c *cobra.Command) {
	reset := func(f *pflag.Flag) {
		if sv, ok := f.Value.(pflag.SliceValue); ok {
			_ = sv.Replace(nil)
		} else {
			_ = f.Value.Set(f.DefValue)
		}
		f.Changed = false
	}
	c.Flags().VisitAll(reset)
	c.PersistentFlags().VisitAll(reset)
	for _, sub := range c.Commands() {
		resetFlags(sub)
	}
}

// run executes gerry with args against the current env and captures output,
// including anything written straight to os.Stdout by older commands.
func run(t *testing.T, stdinText string, args ...string) result {
	t.Helper()
	runMu.Lock()
	defer runMu.Unlock()
	resetFlags(rootCmd)

	outR, outW, _ := os.Pipe()
	errR, errW, _ := os.Pipe()
	oldOut, oldErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = outW, errW
	stdout, stderr, stdin = outW, errW, strings.NewReader(stdinText)
	oldInteractive := interactive
	interactive = func() bool { return false }

	var outBuf, errBuf bytes.Buffer
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); _, _ = io.Copy(&outBuf, outR) }()
	go func() { defer wg.Done(); _, _ = io.Copy(&errBuf, errR) }()

	code := Execute("test", "now", args)

	outW.Close()
	errW.Close()
	wg.Wait()
	os.Stdout, os.Stderr = oldOut, oldErr
	stdout, stderr, stdin = os.Stdout, os.Stderr, os.Stdin
	interactive = oldInteractive
	return result{stdout: outBuf.String(), stderr: errBuf.String(), code: code}
}

var serverURL = regexp.MustCompile(`http://127\.0\.0\.1:\d+`)

func golden(t *testing.T, name, got string) {
	t.Helper()
	got = serverURL.ReplaceAllString(got, "http://gerrit.test")
	path := filepath.Join("testdata", "golden", name+".golden")
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("missing golden file %s (run go test -update): %v", path, err)
	}
	if string(want) != got {
		t.Errorf("output differs from %s (run go test ./internal/cmd -update to accept)\n--- want\n%s\n--- got\n%s", path, want, got)
	}
}

func wantCode(t *testing.T, r result, kind apperr.Kind) {
	t.Helper()
	if r.code != kind.ExitCode() {
		t.Fatalf("exit code %d, want %d (%s)\nstdout:\n%s\nstderr:\n%s", r.code, kind.ExitCode(), kind, r.stdout, r.stderr)
	}
}

func wantOK(t *testing.T, r result) {
	t.Helper()
	if r.code != 0 {
		t.Fatalf("exit code %d\nstdout:\n%s\nstderr:\n%s", r.code, r.stdout, r.stderr)
	}
}

func noSecrets(t *testing.T, r result) {
	t.Helper()
	if strings.Contains(r.stdout+r.stderr, gerrittest.Password) {
		t.Fatal("output contains the test password")
	}
}
