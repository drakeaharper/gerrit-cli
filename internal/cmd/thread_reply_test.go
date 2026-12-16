package cmd

import (
	"net/http"
	"strings"
	"testing"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
	"github.com/drakeaharper/gerrit-cli/internal/gerrittest"
)

func TestBuildThreadReplyPayload(t *testing.T) {
	thread := []Comment{{ID: "root", PatchSet: 4, File: "a/b.tsx", Line: 40}, {ID: "reply1", PatchSet: 4, File: "a/b.tsx", Line: 40}}
	file, reply, err := buildThreadReply(thread, "explanation", boolPtr(false))
	if err != nil {
		t.Fatal(err)
	}
	if file != "a/b.tsx" || reply.InReplyTo != "reply1" || reply.Line != 40 || reply.Message != "explanation" || *reply.Unresolved {
		t.Errorf("reply = %s %+v", file, reply)
	}
	if _, _, err := buildThreadReply([]Comment{{File: "a", Line: 1}}, "x", nil); err == nil {
		t.Fatal("expected error when comment ID is missing")
	}
}

// review answers Set Review per revision: accept lists which revisions take an
// inline comment with a line, and lineless lists those that take file-level.
func reviewHandler(t *testing.T, accept, lineless map[string]bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rev := strings.Split(strings.TrimPrefix(r.URL.Path, "/a/changes/1001/revisions/"), "/")[0]
		body := gerrittest.Recorded{Body: mustRead(r)}
		var in gerrit.ReviewInput
		body.JSON(t, &in)
		for _, list := range in.Comments {
			if list[0].Line == 0 && lineless[rev] || list[0].Line > 0 && accept[rev] {
				gerrittest.WriteJSON(w, 200, `{}`)
				return
			}
		}
		if in.Drafts == "PUBLISH" {
			gerrittest.WriteJSON(w, 200, `{}`)
			return
		}
		gerrittest.WriteJSON(w, 400, "file src/widget.ts not found in revision 1001,"+rev)
	}
}

func replyServer(t *testing.T, accept, lineless map[string]bool, filesByPS map[string]string) *gerrittest.Server {
	srv := gerrittest.New(t)
	changeFixtures(srv)
	for _, ps := range []string{"1", "2", "3"} {
		srv.OnFunc("POST", "changes/1001/revisions/"+ps+"/review", reviewHandler(t, accept, lineless))
		files := `{"/COMMIT_MSG":{}}`
		if f, ok := filesByPS[ps]; ok {
			files = f
		}
		srv.On("GET", "changes/1001/revisions/"+ps+"/files", 200, files)
	}
	setupEnv(t, srv, nil)
	return srv
}

func lastReview(t *testing.T, srv *gerrittest.Server) (string, gerrit.ReviewInput) {
	t.Helper()
	w := srv.Writes()
	last := w[len(w)-1]
	var in gerrit.ReviewInput
	last.JSON(t, &in)
	return last.Path, in
}

func TestReplyOnCurrentRevision(t *testing.T) {
	srv := replyServer(t, map[string]bool{"3": true}, nil, nil)
	r := run(t, "", "--json", "comments", "reply", "1001", "-t", "2", "-m", "Removed in PS3")
	wantOK(t, r)
	var res replyResult
	r.json(t, &res)
	if res.Strategy != "current" || res.Revision != "3" || res.InReplyTo != "c2" || res.Line != 40 {
		t.Errorf("result = %+v", res)
	}
	path, in := lastReview(t, srv)
	c := in.Comments["src/widget.ts"][0]
	if path != "changes/1001/revisions/3/review" || c.InReplyTo != "c2" || c.Line != 40 || c.Message != "Removed in PS3" {
		t.Errorf("posted %s %+v", path, c)
	}
}

func TestReplyFallsBackToFileLevel(t *testing.T) {
	srv := replyServer(t, nil, map[string]bool{"3": true}, nil)
	r := run(t, "", "comments", "reply", "1001", "-t", "2", "-m", "gone")
	wantOK(t, r)
	if !strings.Contains(r.stdout, "file-level") {
		t.Errorf("stdout = %s", r.stdout)
	}
	if _, in := lastReview(t, srv); in.Comments["src/widget.ts"][0].Line != 0 {
		t.Error("retry kept the line")
	}
}

// The bug report case: the file left the diff in the current patch set, so
// both current-revision attempts fail; patch set 2 still has it.
func TestReplyFallsBackToOlderPatchSet(t *testing.T) {
	srv := replyServer(t, map[string]bool{"2": true}, nil, map[string]string{"2": `{"src/widget.ts":{"status":"M"}}`})
	r := run(t, "", "--json", "comments", "resolve", "1001", "-t", "2")
	wantOK(t, r)
	var res replyResult
	r.json(t, &res)
	if res.Strategy != "patch-set" || res.Revision != "2" {
		t.Errorf("result = %+v", res)
	}
	path, in := lastReview(t, srv)
	c := in.Comments["src/widget.ts"][0]
	if path != "changes/1001/revisions/2/review" || c.Unresolved == nil || *c.Unresolved || c.Message != "Done" {
		t.Errorf("posted %s %+v", path, c)
	}
}

func TestReplyFallsBackToDraft(t *testing.T) {
	srv := replyServer(t, nil, nil, nil)
	srv.On("GET", "changes/1001/revisions/2/drafts", 200, `{}`)
	srv.On("PUT", "changes/1001/revisions/2/drafts", 201, `{"id":"d1"}`)
	r := run(t, "", "comments", "reply", "1001", "-t", "2", "-m", "answered")
	wantOK(t, r)
	if !strings.Contains(r.stdout, "published draft on patch set 2") {
		t.Errorf("stdout = %s", r.stdout)
	}
	w := srv.Writes()
	put, publish := w[len(w)-2], w[len(w)-1]
	var draft gerrit.CommentInput
	put.JSON(t, &draft)
	if put.Method != "PUT" || draft.Path != "src/widget.ts" || draft.InReplyTo != "c2" || draft.Line != 40 {
		t.Errorf("draft = %s %+v", put.Path, draft)
	}
	var in gerrit.ReviewInput
	publish.JSON(t, &in)
	if publish.Path != "changes/1001/revisions/2/review" || in.Drafts != "PUBLISH" || len(in.Comments) != 0 {
		t.Errorf("publish = %s %+v", publish.Path, in)
	}
}

func TestReplyDraftFallbackRefusesWithOtherDrafts(t *testing.T) {
	srv := replyServer(t, nil, nil, nil)
	srv.On("GET", "changes/1001/revisions/2/drafts", 200, `{"src/other.ts":[{"id":"mine","message":"half-written"}]}`)
	r := run(t, "", "comments", "reply", "1001", "-t", "2", "-m", "answered")
	wantCode(t, r, apperr.KindConflict)
	if !strings.Contains(r.stderr, "1 unpublished draft") {
		t.Errorf("stderr = %s", r.stderr)
	}
	for _, w := range srv.Writes() {
		if w.Method == "PUT" {
			t.Fatal("created a draft despite existing drafts")
		}
	}
}

func TestReplyGivesUpWithGuidance(t *testing.T) {
	srv := replyServer(t, nil, nil, nil)
	srv.On("GET", "changes/1001/revisions/2/drafts", 200, `{}`)
	srv.On("PUT", "changes/1001/revisions/2/drafts", 400, "invalid path")
	r := run(t, "", "comments", "reply", "1001", "-t", "2", "-m", "x")
	wantCode(t, r, apperr.KindBadRequest)
	if !strings.Contains(r.stderr, "gerry comment 1001 -m") || !strings.Contains(r.stderr, "not found in revision") {
		t.Errorf("stderr = %s", r.stderr)
	}
}

func TestReplyStopsOnNonInputErrors(t *testing.T) {
	srv := gerrittest.New(t)
	changeFixtures(srv)
	srv.On("POST", "changes/1001/revisions/3/review", 403, "restricted")
	setupEnv(t, srv, nil)
	wantCode(t, run(t, "", "comments", "reply", "1001", "-t", "2", "-m", "x"), apperr.KindForbidden)
	if n := len(srv.Writes()); n != 1 {
		t.Errorf("retried after a 403: %d writes", n)
	}
}

func TestReplyDryRunSendsNothing(t *testing.T) {
	srv := replyServer(t, nil, nil, nil)
	r := run(t, "", "--dry-run", "comments", "reply", "1001", "-t", "2", "-m", "x")
	wantOK(t, r)
	if len(srv.Writes()) != 0 || !strings.Contains(r.stderr, "dry run: POST") {
		t.Errorf("writes %d stderr %s", len(srv.Writes()), r.stderr)
	}
}

func TestReplyNeedsFlagsWithoutTerminal(t *testing.T) {
	replyServer(t, nil, nil, nil)
	r := run(t, "", "comments", "reply", "1001", "-m", "x")
	wantCode(t, r, apperr.KindUsage)
	if !strings.Contains(r.stderr, "--thread is required") {
		t.Errorf("stderr = %s", r.stderr)
	}
	wantCode(t, run(t, "", "comments", "reply", "1001", "-t", "2"), apperr.KindUsage)
	wantCode(t, run(t, "", "comments", "reply", "1001", "-t", "9", "-m", "x"), apperr.KindUsage)
}

func TestThreadIndexesAreStableAcrossViews(t *testing.T) {
	srv := gerrittest.New(t)
	changeFixtures(srv)
	setupEnv(t, srv, nil)

	var all, open []threadView
	r := run(t, "", "--json", "comments", "1001", "--all")
	wantOK(t, r)
	r.json(t, &all)
	r = run(t, "", "--json", "comments", "1001")
	wantOK(t, r)
	r.json(t, &open)
	if len(all) != 2 || len(open) != 1 || open[0].Index != 2 || all[1].Index != 2 || all[1].File != open[0].File {
		t.Fatalf("indexes differ between views: all=%+v open=%+v", all, open)
	}

	r = run(t, "", "comments", "resolve", "1001", "-t", "1")
	wantCode(t, r, apperr.KindUsage)
	if !strings.Contains(r.stderr, "no thread 1 to act on here (choose from 2") {
		t.Errorf("resolving an already-resolved thread: %s", r.stderr)
	}
	if len(srv.Writes()) != 0 {
		t.Error("a bad thread index must not send anything")
	}
}
