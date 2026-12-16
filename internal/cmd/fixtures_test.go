package cmd

import (
	"io"
	"net/http"

	"github.com/drakeaharper/gerrit-cli/internal/gerrittest"
)

// Synthetic fixtures: invented people, projects and change numbers only.

const changeJSON = `{
  "id": "demo%2Fapp~main~I1111111111111111111111111111111111111111",
  "change_id": "I1111111111111111111111111111111111111111",
  "project": "demo/app",
  "branch": "main",
  "topic": "widgets",
  "subject": "Add widget dashboard",
  "status": "NEW",
  "created": "2026-01-05 10:00:00.000000000",
  "updated": "2026-01-06 12:30:00.000000000",
  "mergeable": true,
  "_number": 1001,
  "owner": {"_account_id": 1000001, "name": "Pat Example", "email": "pat@example.com", "username": "pat"},
  "current_revision": "aaaa000000000000000000000000000000000003",
  "revisions": {"aaaa000000000000000000000000000000000003": {"_number": 3, "commit": {"subject": "Add widget dashboard", "message": "Add widget dashboard\n\nChange-Id: I1111111111111111111111111111111111111111\n"}}},
  "labels": {
    "Code-Review": {"all": [{"_account_id": 1000002, "name": "Sam Reviewer", "value": 1}, {"_account_id": 1000003, "name": "Lee Tester", "value": 0}]},
    "Verified": {"all": [{"_account_id": 1000004, "name": "CI Bot", "value": -1}]}
  },
  "reviewers": {"REVIEWER": [{"_account_id": 1000002, "name": "Sam Reviewer"}], "CC": [{"_account_id": 1000003, "name": "Lee Tester"}]}
}`

const commentsJSON = `{
  "src/widget.ts": [
    {"id": "c1", "patch_set": 2, "line": 40, "message": "Why is this here?", "updated": "2026-01-05 11:00:00.000000000", "unresolved": true, "author": {"_account_id": 1000002, "name": "Sam Reviewer", "email": "sam@example.com"}},
    {"id": "c2", "patch_set": 2, "line": 40, "in_reply_to": "c1", "message": "Leftover, will remove", "updated": "2026-01-05 12:00:00.000000000", "unresolved": true, "author": {"_account_id": 1000001, "name": "Pat Example", "email": "pat@example.com"}}
  ],
  "src/util.ts": [
    {"id": "c3", "patch_set": 3, "line": 7, "message": "nit: rename", "updated": "2026-01-06 09:00:00.000000000", "unresolved": false, "author": {"_account_id": 1000002, "name": "Sam Reviewer", "email": "sam@example.com"}}
  ]
}`

func changeFixtures(srv *gerrittest.Server) {
	srv.On("GET", "changes/1001", 200, changeJSON)
	srv.On("GET", "changes/1001/comments", 200, commentsJSON)
	srv.On("GET", "changes/", 200, "["+changeJSON+"]")
}

func mustRead(r *http.Request) []byte {
	data, _ := io.ReadAll(r.Body)
	return data
}
