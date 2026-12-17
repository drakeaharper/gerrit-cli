package cmd

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/gerrittest"
)

func TestSavedSearches(t *testing.T) {
	srv := gerrittest.New(t)
	changeFixtures(srv)
	setupEnv(t, srv, nil)

	r := run(t, "", "saved")
	wantOK(t, r)
	if !strings.Contains(r.stdout, "No saved searches") {
		t.Errorf("empty list = %q", r.stdout)
	}
	wantOK(t, run(t, "", "saved", "add", "mine-ui", "owner:self", "project:demo/app"))
	r = run(t, "", "--json", "saved")
	wantOK(t, r)
	var saved map[string]string
	r.json(t, &saved)
	if saved["mine-ui"] != "owner:self project:demo/app" {
		t.Errorf("saved = %v", saved)
	}

	wantOK(t, run(t, "", "--json", "search", "--saved", "mine-ui", "is:wip"))
	if q := srv.Last(t).Query.Get("q"); q != "owner:self project:demo/app is:wip" {
		t.Errorf("saved query = %q", q)
	}
	r = run(t, "", "search", "--saved", "nope")
	wantCode(t, r, apperr.KindUsage)
	if !strings.Contains(r.stderr, "have: mine-ui") {
		t.Errorf("unknown saved search: %s", r.stderr)
	}
	wantCode(t, run(t, "", "search"), apperr.KindUsage)

	wantOK(t, run(t, "", "saved", "rm", "mine-ui"))
	wantCode(t, run(t, "", "saved", "rm", "mine-ui"), apperr.KindNotFound)
	cfg, err := config.Load()
	if err != nil || len(cfg.SavedSearches) != 0 {
		t.Errorf("after rm: %v %v", cfg.SavedSearches, err)
	}
}

func fakeWatchSleep(t *testing.T, fail bool) *int32 {
	var calls int32
	old := watchSleep
	watchSleep = func(ctx context.Context, d time.Duration) error {
		atomic.AddInt32(&calls, 1)
		if fail {
			return context.DeadlineExceeded
		}
		return nil
	}
	t.Cleanup(func() { watchSleep = old })
	return &calls
}

func pollSequence(srv *gerrittest.Server, path string, bodies ...string) {
	var n int32
	srv.OnFunc("GET", path, func(w http.ResponseWriter, r *http.Request) {
		i := int(atomic.AddInt32(&n, 1)) - 1
		if i >= len(bodies) {
			i = len(bodies) - 1
		}
		gerrittest.WriteJSON(w, 200, bodies[i])
	})
}

func TestWatch(t *testing.T) {
	srv := gerrittest.New(t)
	pending := `{"_number": 1001, "status": "NEW", "updated": "2026-01-06 12:00:00.000000000", "current_revision": "r3", "revisions": {"r3": {"_number": 3}}, "labels": {"Verified": {"all": [{"value": 0}]}}}`
	verified := `{"_number": 1001, "status": "NEW", "updated": "2026-01-06 12:05:00.000000000", "current_revision": "r3", "revisions": {"r3": {"_number": 3}}, "labels": {"Verified": {"all": [{"value": -1}]}}}`
	pollSequence(srv, "changes/1001", pending, pending, verified)
	pollSequence(srv, "changes/1002", strings.Replace(pending, `"NEW"`, `"ABANDONED"`, 1))
	setupEnv(t, srv, nil)

	calls := fakeWatchSleep(t, false)
	r := run(t, "", "watch", "1001", "--interval", "1s")
	wantOK(t, r)
	if *calls != 2 || strings.Count(r.stdout, "\n") != 2 || !strings.Contains(r.stdout, "1001 NEW PS3 Verified-1") {
		t.Errorf("watch: %d sleeps, output %q", *calls, r.stdout)
	}
	if o := srv.Last(t).Query["o"]; len(o) != 3 {
		t.Errorf("options = %v", o)
	}

	r = run(t, "", "watch", "1002", "--until", "merged")
	wantCode(t, r, apperr.KindConflict)
	if !strings.Contains(r.stderr, "is abandoned") {
		t.Errorf("abandoned = %s", r.stderr)
	}
	wantCode(t, run(t, "", "watch", "1001", "--until", "soon"), apperr.KindUsage)
	wantCode(t, run(t, "", "watch", "1001", "--interval", "10ms"), apperr.KindUsage)

	pollSequence(srv, "changes/1003", strings.Replace(pending, "1001", "1003", 1))
	fakeWatchSleep(t, true)
	r = run(t, "", "watch", "1003", "--until", "submittable", "--max-wait", "1m")
	wantCode(t, r, apperr.KindNetwork)
	if !strings.Contains(r.stderr, "timed out after 1m0s") {
		t.Errorf("timeout = %s", r.stderr)
	}
}

func writeScript(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateSafetyChecks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses shell scripts as stand-in binaries")
	}
	dir := t.TempDir()
	if err := checkGerryCheckout(dir); err == nil {
		t.Error("a directory without go.mod is not a gerry checkout")
	}
	_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/other\n"), 0o644)
	if err := checkGerryCheckout(dir); err == nil || !strings.Contains(err.Error(), "not gerry") {
		t.Errorf("other module: %v", err)
	}
	_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("// comment\nmodule "+modulePath+"\n\ngo 1.21\n"), 0o644)
	if err := checkGerryCheckout(dir); err == nil || !strings.Contains(err.Error(), "not a git checkout") {
		t.Errorf("no .git: %v", err)
	}
	_ = os.Mkdir(filepath.Join(dir, ".git"), 0o755)
	if err := checkGerryCheckout(dir); err != nil {
		t.Errorf("gerry checkout: %v", err)
	}

	gerry := filepath.Join(dir, "gerry")
	other := filepath.Join(dir, "other")
	writeScript(t, gerry, `echo "gerry version v0.20.0 (built now)"`)
	writeScript(t, other, `echo "something else"`)
	if err := checkReplaceable(filepath.Join(dir, "missing")); err != nil {
		t.Errorf("missing target is fine: %v", err)
	}
	if err := checkReplaceable(gerry); err != nil {
		t.Errorf("gerry target: %v", err)
	}
	var e *apperr.Error
	if err := checkReplaceable(other); !errors.As(err, &e) || e.Kind != apperr.KindConflict {
		t.Errorf("non-gerry target must be refused: %v", err)
	}
	if v := binaryVersion(gerry); v != "v0.20.0 (built now)" {
		t.Errorf("version = %q", v)
	}

	built := filepath.Join(dir, "built")
	writeScript(t, built, `echo "gerry version v0.21.0 (built later)"`)
	if err := installAtomic(built, gerry); err != nil {
		t.Fatal(err)
	}
	if v := binaryVersion(gerry); v != "v0.21.0 (built later)" {
		t.Errorf("after install = %q", v)
	}
	if _, err := os.Stat(gerry + ".new"); !os.IsNotExist(err) {
		t.Error("temporary file left behind")
	}
}
