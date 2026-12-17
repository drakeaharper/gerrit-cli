package cmd

import (
	"fmt"
	"strconv"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
)

type replyResult struct {
	File      string `json:"file"`
	Line      int    `json:"line,omitempty"`
	InReplyTo string `json:"in_reply_to"`
	Revision  string `json:"revision"`
	Strategy  string `json:"strategy"`
}

// buildThreadReply anchors the reply at the thread root's file and line and
// points in_reply_to at the newest comment so it lands in the same thread.
func buildThreadReply(thread []Comment, message string, unresolved *bool) (string, gerrit.CommentInput, error) {
	root := thread[0]
	last := thread[len(thread)-1]
	if last.ID == "" {
		return "", gerrit.CommentInput{}, apperr.Usage("comment ID not available")
	}
	return root.File, gerrit.CommentInput{InReplyTo: last.ID, Line: root.Line, Message: message, Unresolved: unresolved}, nil
}

func postInline(s *session, changeID, revision, file string, c gerrit.CommentInput) error {
	path := gerrit.Path("changes", changeID, "revisions", revision, "review")
	return s.client.Post(s.ctx, path, gerrit.ReviewInput{Comments: map[string][]gerrit.CommentInput{file: {c}}}, nil)
}

// postThreadReply replies to a thread even when a later patch set removed the
// commented line or file. Set Review rejects a comment whose file is not in
// that revision's diff ("file ... not found in revision"), so it tries, in
// order: the current revision at the line, the current revision at file
// level, the newest older patch set whose diff has the file, and last a draft
// on the thread's own patch set that is then published.
func postThreadReply(s *session, changeID string, thread []Comment, message string, unresolved *bool) (replyResult, error) {
	file, reply, err := buildThreadReply(thread, message, unresolved)
	if err != nil {
		return replyResult{}, err
	}
	res := replyResult{File: file, Line: reply.Line, InReplyTo: reply.InReplyTo}

	change, err := s.rest.GetChange(changeID)
	if err != nil {
		return res, err
	}
	current := change.CurrentPatchSetNumber()
	if current == 0 {
		return res, apperr.New(apperr.KindOther, "could not determine the current patch set of %s", changeID)
	}

	try := func(revision string, line int, strategy string) (bool, error) {
		c := reply
		c.Line = line
		err := postInline(s, changeID, revision, file, c)
		if err == nil {
			res.Revision, res.Line, res.Strategy = revision, line, strategy
			return true, nil
		}
		if apperr.KindOf(err) != apperr.KindBadRequest {
			return false, err
		}
		return false, nil
	}

	cur := strconv.Itoa(current)
	firstErr := postInline(s, changeID, cur, file, reply)
	if firstErr == nil {
		res.Revision, res.Strategy = cur, "current"
		return res, nil
	}
	if apperr.KindOf(firstErr) != apperr.KindBadRequest {
		return res, firstErr
	}
	if reply.Line > 0 {
		if ok, err := try(cur, 0, "current-file-level"); ok || err != nil {
			return res, err
		}
	}

	for ps := current - 1; ps >= 1; ps-- {
		files, err := s.rest.GetChangeFiles(changeID, strconv.Itoa(ps))
		if err != nil {
			return res, err
		}
		if _, ok := files[file]; !ok {
			continue
		}
		rev := strconv.Itoa(ps)
		if ok, err := try(rev, reply.Line, "patch-set"); ok || err != nil {
			return res, err
		}
		if reply.Line > 0 {
			if ok, err := try(rev, 0, "patch-set-file-level"); ok || err != nil {
				return res, err
			}
		}
		break
	}

	if ok, err := publishAsDraft(s, changeID, thread[0].PatchSet, file, reply, &res); ok || err != nil {
		return res, err
	}
	return res, apperr.Wrap(apperr.KindBadRequest, firstErr,
		"could not anchor the reply on any patch set; post a change-level message with 'gerry comment %s -m ...'", changeID)
}

// publishAsDraft creates the reply as a draft on the thread's patch set and
// publishes only that revision's drafts. It refuses when the user already has
// drafts there, so it never publishes something the user did not write here.
func publishAsDraft(s *session, changeID string, patchSet int, file string, reply gerrit.CommentInput, res *replyResult) (bool, error) {
	if patchSet <= 0 {
		return false, nil
	}
	rev := strconv.Itoa(patchSet)
	base := gerrit.Path("changes", changeID, "revisions", rev)
	var existing map[string][]gerrit.CommentInfo
	if err := s.client.Get(s.ctx, base+"/drafts", nil, &existing); err != nil {
		return false, err
	}
	if n := countComments(existing); n > 0 {
		return false, apperr.New(apperr.KindConflict,
			"you have %d unpublished draft(s) on patch set %d; publish or delete them first (gerry drafts %s)", n, patchSet, changeID)
	}
	draft := reply
	draft.Path = file
	if err := s.client.Put(s.ctx, base+"/drafts", draft, nil); err != nil {
		if apperr.KindOf(err) == apperr.KindBadRequest {
			return false, nil
		}
		return false, err
	}
	if err := s.client.Post(s.ctx, base+"/review", gerrit.ReviewInput{Drafts: "PUBLISH"}, nil); err != nil {
		return false, fmt.Errorf("draft created on patch set %d but publishing failed: %w", patchSet, err)
	}
	res.Revision, res.Strategy = rev, "draft"
	return true, nil
}

func countComments(m map[string][]gerrit.CommentInfo) int {
	n := 0
	for _, list := range m {
		n += len(list)
	}
	return n
}
