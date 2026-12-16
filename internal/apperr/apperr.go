package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

type Kind int

const (
	KindOther Kind = iota
	KindUsage
	KindConfig
	KindAuth
	KindForbidden
	KindNotFound
	KindConflict
	KindBadRequest
	KindNetwork
)

var exitCodes = map[Kind]int{
	KindOther:      1,
	KindUsage:      2,
	KindConfig:     3,
	KindAuth:       4,
	KindForbidden:  5,
	KindNotFound:   6,
	KindConflict:   7,
	KindBadRequest: 8,
	KindNetwork:    9,
}

var kindNames = map[Kind]string{
	KindOther:      "error",
	KindUsage:      "usage",
	KindConfig:     "config",
	KindAuth:       "auth",
	KindForbidden:  "forbidden",
	KindNotFound:   "not_found",
	KindConflict:   "conflict",
	KindBadRequest: "bad_request",
	KindNetwork:    "network",
}

func (k Kind) String() string { return kindNames[k] }

func (k Kind) ExitCode() int { return exitCodes[k] }

// Error is the error type every gerry command returns. Status, Method and
// Path are set when the error came from a Gerrit HTTP response.
type Error struct {
	Kind    Kind
	Message string
	Status  int
	Method  string
	Path    string
	Gerrit  string
	Err     error
}

func (e *Error) Error() string {
	msg := e.Message
	if e.Status != 0 {
		msg = fmt.Sprintf("gerrit: %d %s on %s %s", e.Status, http.StatusText(e.Status), e.Method, e.Path)
		if e.Gerrit != "" {
			msg += ": " + e.Gerrit
		}
		if e.Message != "" {
			msg = e.Message + ": " + msg
		}
	}
	if e.Err != nil {
		if msg == "" {
			return e.Err.Error()
		}
		return msg + ": " + e.Err.Error()
	}
	return msg
}

func (e *Error) Unwrap() error { return e.Err }

func New(kind Kind, format string, args ...any) *Error {
	return &Error{Kind: kind, Message: fmt.Sprintf(format, args...)}
}

func Wrap(kind Kind, err error, format string, args ...any) *Error {
	return &Error{Kind: kind, Message: fmt.Sprintf(format, args...), Err: err}
}

func Usage(format string, args ...any) *Error { return New(KindUsage, format, args...) }

func Config(format string, args ...any) *Error { return New(KindConfig, format, args...) }

// KindForStatus maps an HTTP status to the error kind used for exit codes.
func KindForStatus(status int) Kind {
	switch {
	case status == http.StatusUnauthorized:
		return KindAuth
	case status == http.StatusForbidden:
		return KindForbidden
	case status == http.StatusNotFound:
		return KindNotFound
	case status == http.StatusConflict, status == http.StatusPreconditionFailed:
		return KindConflict
	case status == http.StatusBadRequest, status == http.StatusUnprocessableEntity, status == http.StatusMethodNotAllowed:
		return KindBadRequest
	case status >= 500, status == http.StatusTooManyRequests, status == http.StatusRequestTimeout:
		return KindNetwork
	}
	return KindOther
}

// KindOf returns the kind of the first *Error in err's chain.
func KindOf(err error) Kind {
	var e *Error
	if errors.As(err, &e) {
		if e.Kind == KindOther && e.Err != nil {
			if inner := KindOf(e.Err); inner != KindOther {
				return inner
			}
		}
		return e.Kind
	}
	return KindOther
}

func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	return KindOf(err).ExitCode()
}


func GerritDetails(err error) (*Error, bool) {
	var e *Error
	for errors.As(err, &e) {
		if e.Status != 0 {
			return e, true
		}
		if e.Err == nil {
			break
		}
		err = e.Err
	}
	return nil, false
}
