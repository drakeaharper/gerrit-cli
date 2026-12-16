package gerrit

import (
	"context"
	"net/url"
	"strconv"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
	"github.com/drakeaharper/gerrit-cli/internal/config"
)

// RESTClient keeps the call shapes the older commands use, on top of Client.
type RESTClient struct {
	C   *Client
	Ctx context.Context
	err error
}

// ClientFromConfig builds a Client from the config and the first credential
// source that has a secret.
func ClientFromConfig(cfg *config.Config) (*Client, error) {
	cred := cfg.ResolveCredential()
	if cred.Source == config.SourceNone {
		return nil, apperr.Config("no Gerrit HTTP credential found; run 'gerry auth login' or set GERRIT_HTTP_PASSWORD")
	}
	return NewClient(cfg.BaseURL(), cfg.User, cred.Secret)
}

func NewRESTClient(cfg *config.Config) *RESTClient {
	c, err := ClientFromConfig(cfg)
	return &RESTClient{C: c, Ctx: context.Background(), err: err}
}

func WrapClient(c *Client, ctx context.Context) *RESTClient {
	return &RESTClient{C: c, Ctx: ctx}
}

func (c *RESTClient) Err() error { return c.err }

func (c *RESTClient) get(path string, query url.Values, out any) error {
	if c.err != nil {
		return c.err
	}
	return c.C.Get(c.Ctx, path, query, out)
}

func (c *RESTClient) post(path string, body, out any) error {
	if c.err != nil {
		return c.err
	}
	return c.C.Post(c.Ctx, path, body, out)
}

func (c *RESTClient) TestConnection() error {
	var version string
	if err := c.get("config/server/version", nil, &version); err != nil {
		return err
	}
	if version == "" {
		return apperr.New(apperr.KindOther, "empty version from Gerrit server")
	}
	return nil
}

func (c *RESTClient) GetChange(changeID string) (*Change, error) {
	var change Change
	q := url.Values{"o": {"DETAILED_LABELS", "CURRENT_REVISION", "CURRENT_COMMIT", "DETAILED_ACCOUNTS"}}
	if err := c.get(Path("changes", changeID), q, &change); err != nil {
		return nil, err
	}
	return &change, nil
}

func (c *RESTClient) GetChangeComments(changeID string) (map[string][]CommentInfo, error) {
	var comments map[string][]CommentInfo
	if err := c.get(Path("changes", changeID)+"/comments", nil, &comments); err != nil {
		return nil, err
	}
	return comments, nil
}

// ListChanges runs a query; query is plain Gerrit search syntax.
func (c *RESTClient) ListChanges(query string, limit int) ([]Change, error) {
	q := url.Values{"q": {query}, "n": {strconv.Itoa(limit)}, "o": {"DETAILED_LABELS", "CURRENT_REVISION", "DETAILED_ACCOUNTS"}}
	var changes []Change
	if err := c.get("changes/", q, &changes); err != nil {
		return nil, err
	}
	return changes, nil
}

func (c *RESTClient) ListChangesPage(query string, limit, start int) ([]Change, error) {
	q := url.Values{"q": {query}, "n": {strconv.Itoa(limit)}, "S": {strconv.Itoa(start)}, "o": {"CURRENT_REVISION", "DETAILED_ACCOUNTS", "SKIP_DIFFSTAT"}}
	var changes []Change
	if err := c.get("changes/", q, &changes); err != nil {
		return nil, err
	}
	return changes, nil
}

func (c *RESTClient) QueryAccounts(query string) ([]Account, error) {
	var accounts []Account
	if err := c.get("accounts/", url.Values{"q": {query}, "o": {"DETAILS"}, "n": {"10"}}, &accounts); err != nil {
		return nil, err
	}
	return accounts, nil
}

func (c *RESTClient) GetSelf() (*Account, error) {
	var account Account
	if err := c.get("accounts/self", nil, &account); err != nil {
		return nil, err
	}
	return &account, nil
}

func (c *RESTClient) GetChangeFiles(changeID, revision string) (map[string]FileInfo, error) {
	var files map[string]FileInfo
	if err := c.get(Path("changes", changeID, "revisions", revision, "files"), nil, &files); err != nil {
		return nil, err
	}
	return files, nil
}

func (c *RESTClient) GetChangeMessages(changeID string) ([]ChangeMessageInfo, error) {
	var messages []ChangeMessageInfo
	if err := c.get(Path("changes", changeID, "messages"), nil, &messages); err != nil {
		return nil, err
	}
	return messages, nil
}

func (c *RESTClient) PostReview(changeID, revision, message string) error {
	return c.post(Path("changes", changeID, "revisions", revision, "review"), ReviewInput{Message: message}, nil)
}

type ReviewComment struct {
	InReplyTo  string `json:"in_reply_to,omitempty"`
	Line       int    `json:"line,omitempty"`
	Message    string `json:"message"`
	Unresolved *bool  `json:"unresolved,omitempty"`
}

func (c *RESTClient) PostReviewWithComments(changeID, revision string, comments map[string][]ReviewComment) error {
	return c.post(Path("changes", changeID, "revisions", revision, "review"), map[string]any{"comments": comments}, nil)
}

func (c *RESTClient) PostVote(changeID, revision, message string, labels map[string]int) error {
	if len(labels) == 0 {
		return apperr.Usage("at least one label vote is required")
	}
	return c.post(Path("changes", changeID, "revisions", revision, "review"), ReviewInput{Message: message, Labels: labels}, nil)
}

// AddReviewer adds a reviewer; state is "REVIEWER" or "CC".
func (c *RESTClient) AddReviewer(changeID, reviewer, state string) error {
	return c.post(Path("changes", changeID, "reviewers"), map[string]any{"reviewer": reviewer, "state": state}, nil)
}

// RemoveReviewer removes a reviewer or CC and deletes their votes.
func (c *RESTClient) RemoveReviewer(changeID, account string) error {
	return c.post(Path("changes", changeID, "reviewers", account, "delete"), map[string]any{}, nil)
}

// RebaseChange rebases onto base (empty for the target branch tip, a SHA-1, or
// "change~patchset").
func (c *RESTClient) RebaseChange(changeID, base string, allowConflicts bool) (*Change, error) {
	in := map[string]any{}
	if base != "" {
		in["base"] = base
	}
	if allowConflicts {
		in["allow_conflicts"] = true
	}
	var change Change
	if err := c.post(Path("changes", changeID, "rebase"), in, &change); err != nil {
		return nil, err
	}
	return &change, nil
}

// TestConnectionAuthenticated checks the credential, not just reachability.
func (c *RESTClient) TestConnectionAuthenticated() error {
	_, err := c.GetSelf()
	return err
}

// FailedClient returns a client whose every call fails with err.
func FailedClient(err error) *RESTClient { return &RESTClient{err: err} }
