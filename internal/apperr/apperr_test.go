package apperr

import (
	"errors"
	"fmt"
	"testing"
)

func TestKindForStatus(t *testing.T) {
	tests := map[int]Kind{
		401: KindAuth, 403: KindForbidden, 404: KindNotFound,
		409: KindConflict, 412: KindConflict,
		400: KindBadRequest, 405: KindBadRequest, 422: KindBadRequest,
		408: KindNetwork, 429: KindNetwork, 500: KindNetwork, 503: KindNetwork,
		302: KindOther, 418: KindOther,
	}
	for status, want := range tests {
		if got := KindForStatus(status); got != want {
			t.Errorf("KindForStatus(%d) = %s, want %s", status, got, want)
		}
	}
}

func TestErrorText(t *testing.T) {
	gerrit := &Error{Kind: KindNotFound, Status: 404, Method: "GET", Path: "changes/1", Gerrit: "Not found: 1"}
	tests := []struct {
		err  error
		want string
	}{
		{Usage("bad %s", "flag"), "bad flag"},
		{gerrit, "gerrit: 404 Not Found on GET changes/1: Not found: 1"},
		{&Error{Status: 409, Method: "POST", Path: "x", Message: "rebase"}, "rebase: gerrit: 409 Conflict on POST x"},
		{Wrap(KindNetwork, errors.New("dial tcp: refused"), "connecting"), "connecting: dial tcp: refused"},
		{Wrap(KindNetwork, errors.New("eof"), ""), "eof"},
	}
	for _, tt := range tests {
		if got := tt.err.Error(); got != tt.want {
			t.Errorf("Error() = %q, want %q", got, tt.want)
		}
	}
}

func TestKindOfAndExitCode(t *testing.T) {
	gerrit := &Error{Kind: KindAuth, Status: 401, Method: "GET", Path: "accounts/self"}
	tests := []struct {
		err  error
		kind Kind
		code int
	}{
		{nil, KindOther, 0},
		{errors.New("plain"), KindOther, 1},
		{Usage("x"), KindUsage, 2},
		{Config("x"), KindConfig, 3},
		{fmt.Errorf("outer: %w", gerrit), KindAuth, 4},
		{Wrap(KindOther, gerrit, "listing"), KindAuth, 4},
		{Wrap(KindConflict, gerrit, "kept"), KindConflict, 7},
		{Wrap(KindOther, errors.New("inner"), "x"), KindOther, 1},
	}
	for _, tt := range tests {
		if tt.err != nil && KindOf(tt.err) != tt.kind {
			t.Errorf("KindOf(%v) = %s, want %s", tt.err, KindOf(tt.err), tt.kind)
		}
		if got := ExitCode(tt.err); got != tt.code {
			t.Errorf("ExitCode(%v) = %d, want %d", tt.err, got, tt.code)
		}
	}
}

func TestGerritDetails(t *testing.T) {
	gerrit := &Error{Kind: KindNotFound, Status: 404, Gerrit: "gone"}
	if d, ok := GerritDetails(Wrap(KindOther, fmt.Errorf("a: %w", gerrit), "b")); !ok || d.Gerrit != "gone" {
		t.Errorf("details = %v %v", d, ok)
	}
	if _, ok := GerritDetails(Usage("x")); ok {
		t.Error("usage error has no Gerrit details")
	}
	if _, ok := GerritDetails(errors.New("x")); ok {
		t.Error("plain error has no Gerrit details")
	}
}
