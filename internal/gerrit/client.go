package gerrit

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/drakeaharper/gerrit-cli/internal/apperr"
)

const (
	DefaultTimeout   = 60 * time.Second
	dialTimeout      = 10 * time.Second
	headerTimeout    = 30 * time.Second
	defaultRetries   = 2
	defaultRetryBase = 500 * time.Millisecond
	maxRetryDelay    = 30 * time.Second
	maxErrorBody     = 4 << 10
)

var xssiPrefix = []byte(")]}'")

// Client talks to Gerrit's authenticated REST API under <base>/a/.
type Client struct {
	BaseURL   *url.URL
	User      string
	Password  string
	UserAgent string
	HTTP      *http.Client
	Timeout   time.Duration
	Retries   int
	RetryBase time.Duration
	DryRun    bool
	DryRunOut io.Writer
	Debugf    func(format string, args ...any)
	sleep     func(context.Context, time.Duration) error
}

type Request struct {
	Method      string
	Path        string
	Query       url.Values
	Body        any
	RawBody     []byte
	ContentType string
	// Accept defaults to application/json. Gerrit sends file content and
	// patches as base64 only when the client does not ask for JSON.
	Accept    string
	Anonymous bool
}

type Response struct {
	Status int
	Header http.Header
	Body   []byte
	DryRun bool
}

func NewClient(baseURL, user, password string) (*Client, error) {
	u, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, apperr.Config("invalid Gerrit base URL %q", baseURL)
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: dialTimeout, KeepAlive: 30 * time.Second}).DialContext
	transport.ResponseHeaderTimeout = headerTimeout
	return &Client{
		BaseURL:   u,
		User:      user,
		Password:  password,
		UserAgent: "gerry",
		HTTP:      &http.Client{Transport: transport, CheckRedirect: guardRedirect},
		Timeout:   DefaultTimeout,
		Retries:   defaultRetries,
		RetryBase: defaultRetryBase,
		sleep:     sleepContext,
	}, nil
}

// guardRedirect drops credentials when a redirect leaves the original host and
// refuses an https to http downgrade.
func guardRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	first := via[0].URL
	if first.Scheme == "https" && req.URL.Scheme == "http" {
		return fmt.Errorf("refusing redirect from https to http (%s)", req.URL.Redacted())
	}
	if !strings.EqualFold(first.Host, req.URL.Host) {
		req.Header.Del("Authorization")
	}
	return nil
}

func sleepContext(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func StripXSSI(body []byte) []byte {
	if !bytes.HasPrefix(body, xssiPrefix) {
		return body
	}
	body = body[len(xssiPrefix):]
	body = bytes.TrimPrefix(body, []byte("\r"))
	return bytes.TrimPrefix(body, []byte("\n"))
}

func (c *Client) URL(req Request) string {
	u := *c.BaseURL
	prefix := "/a/"
	if req.Anonymous {
		prefix = "/"
	}
	rawPath := strings.TrimRight(u.EscapedPath(), "/") + prefix + strings.TrimPrefix(req.Path, "/")
	if p, err := url.PathUnescape(rawPath); err == nil {
		u.Path = p
		u.RawPath = rawPath
	}
	u.RawQuery = req.Query.Encode()
	return u.String()
}

func (c *Client) encodeBody(req Request) ([]byte, string, error) {
	if req.RawBody != nil {
		ct := req.ContentType
		if ct == "" {
			ct = "application/json"
		}
		return req.RawBody, ct, nil
	}
	if req.Body == nil {
		return nil, "", nil
	}
	b, err := json.Marshal(req.Body)
	if err != nil {
		return nil, "", apperr.Wrap(apperr.KindUsage, err, "encode request body")
	}
	return b, "application/json", nil
}

func idempotent(method string) bool {
	return method == http.MethodGet || method == http.MethodHead
}

func (c *Client) Do(ctx context.Context, req Request) (*Response, error) {
	if req.Method == "" {
		req.Method = http.MethodGet
	}
	req.Method = strings.ToUpper(req.Method)
	body, contentType, err := c.encodeBody(req)
	if err != nil {
		return nil, err
	}
	fullURL := c.URL(req)

	if c.DryRun && !idempotent(req.Method) {
		c.printDryRun(req.Method, fullURL, body)
		return &Response{DryRun: true}, nil
	}

	if c.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.Timeout)
		defer cancel()
	}

	retries := 0
	if idempotent(req.Method) {
		retries = c.Retries
	}
	for attempt := 0; ; attempt++ {
		resp, err := c.send(ctx, req, fullURL, body, contentType)
		retryable := false
		var delay time.Duration
		switch {
		case err != nil:
			retryable = retryableError(err)
		case retryableStatus(resp.Status):
			retryable = true
			delay = retryAfter(resp.Header)
		}
		if !retryable || attempt >= retries || ctx.Err() != nil {
			if err != nil {
				return nil, c.networkError(req, err)
			}
			if resp.Status >= 400 {
				return nil, c.statusError(req, resp)
			}
			return resp, nil
		}
		if delay == 0 {
			delay = c.backoff(attempt)
		}
		c.debugf("retrying %s %s in %s (attempt %d)", req.Method, req.Path, delay, attempt+2)
		if serr := c.sleep(ctx, delay); serr != nil {
			return nil, c.networkError(req, serr)
		}
	}
}

func (c *Client) send(ctx context.Context, req Request, fullURL string, body []byte, contentType string) (*Response, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	hreq, err := http.NewRequestWithContext(ctx, req.Method, fullURL, reader)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		hreq.Header.Set("Content-Type", contentType)
	}
	accept := req.Accept
	if accept == "" {
		accept = "application/json"
	}
	hreq.Header.Set("Accept", accept)
	hreq.Header.Set("User-Agent", c.UserAgent)
	if !req.Anonymous && c.User != "" {
		hreq.SetBasicAuth(c.User, c.Password)
	}
	start := time.Now()
	hresp, err := c.HTTP.Do(hreq)
	if err != nil {
		return nil, err
	}
	defer func() { _ = hresp.Body.Close() }()
	data, err := io.ReadAll(hresp.Body)
	if err != nil {
		return nil, err
	}
	c.debugf("%s %s -> %d (%s)", req.Method, redact(fullURL), hresp.StatusCode, time.Since(start).Round(time.Millisecond))
	return &Response{Status: hresp.StatusCode, Header: hresp.Header, Body: StripXSSI(data)}, nil
}

func redact(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	return u.Redacted()
}

func (c *Client) printDryRun(method, fullURL string, body []byte) {
	out := c.DryRunOut
	if out == nil {
		return
	}
	fmt.Fprintf(out, "dry run: %s %s\n", method, redact(fullURL))
	if len(body) > 0 {
		var pretty bytes.Buffer
		if json.Indent(&pretty, body, "", "  ") == nil {
			body = pretty.Bytes()
		}
		fmt.Fprintf(out, "%s\n", body)
	}
}

func (c *Client) debugf(format string, args ...any) {
	if c.Debugf != nil {
		c.Debugf(format, args...)
	}
}

func (c *Client) backoff(attempt int) time.Duration {
	d := c.RetryBase << attempt
	if d > maxRetryDelay {
		d = maxRetryDelay
	}
	return d + time.Duration(rand.Int63n(int64(d/4)+1)) //nolint:gosec // jitter only
}

func retryAfter(h http.Header) time.Duration {
	v := strings.TrimSpace(h.Get("Retry-After"))
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil && secs >= 0 {
		return min(time.Duration(secs)*time.Second, maxRetryDelay)
	}
	if t, err := http.ParseTime(v); err == nil {
		return min(max(time.Until(t), 0), maxRetryDelay)
	}
	return 0
}

func retryableStatus(code int) bool {
	switch code {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

func retryableError(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var certErr x509.CertificateInvalidError
	var authErr x509.UnknownAuthorityError
	var hostErr x509.HostnameError
	if errors.As(err, &certErr) || errors.As(err, &authErr) || errors.As(err, &hostErr) {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

func (c *Client) networkError(req Request, err error) error {
	return &apperr.Error{Kind: apperr.KindNetwork, Message: fmt.Sprintf("%s %s failed", req.Method, req.Path), Err: err}
}

func (c *Client) statusError(req Request, resp *Response) error {
	text := strings.TrimSpace(string(resp.Body))
	if len(text) > maxErrorBody {
		text = text[:maxErrorBody] + "..."
	}
	if strings.HasPrefix(strings.ToLower(text), "<!doctype") || strings.HasPrefix(strings.ToLower(text), "<html") {
		text = ""
	}
	e := &apperr.Error{
		Kind:   apperr.KindForStatus(resp.Status),
		Status: resp.Status,
		Method: req.Method,
		Path:   "/" + strings.TrimPrefix(req.Path, "/"),
		Gerrit: text,
	}
	switch resp.Status {
	case http.StatusUnauthorized:
		e.Message = "authentication failed; check your HTTP credential with 'gerry auth status'"
	case http.StatusForbidden:
		if e.Gerrit == "" {
			e.Message = "permission denied"
		}
	}
	return e
}

// JSON sends req and decodes the response into out. A dry run or an empty body
// leaves out untouched.
func (c *Client) JSON(ctx context.Context, req Request, out any) error {
	resp, err := c.Do(ctx, req)
	if err != nil {
		return err
	}
	if out == nil || resp.DryRun || len(bytes.TrimSpace(resp.Body)) == 0 {
		return nil
	}
	if err := json.Unmarshal(resp.Body, out); err != nil {
		return apperr.Wrap(apperr.KindOther, err, "decode response from %s %s", req.Method, req.Path)
	}
	return nil
}

func (c *Client) Get(ctx context.Context, path string, query url.Values, out any) error {
	return c.JSON(ctx, Request{Method: http.MethodGet, Path: path, Query: query}, out)
}

func (c *Client) Post(ctx context.Context, path string, body, out any) error {
	return c.JSON(ctx, Request{Method: http.MethodPost, Path: path, Body: body}, out)
}

func (c *Client) Put(ctx context.Context, path string, body, out any) error {
	return c.JSON(ctx, Request{Method: http.MethodPut, Path: path, Body: body}, out)
}

func (c *Client) Delete(ctx context.Context, path string) error {
	return c.JSON(ctx, Request{Method: http.MethodDelete, Path: path}, nil)
}

// Path joins segments, escaping each one (including "/") for use as a single
// path element, which is how Gerrit expects project names and file paths.
func Path(segments ...string) string {
	escaped := make([]string, len(segments))
	for i, s := range segments {
		escaped[i] = url.PathEscape(s)
	}
	return strings.Join(escaped, "/")
}

// Paginate calls fetch with increasing start offsets until it reports no more
// results or limit items have been collected (limit <= 0 means no cap).
func Paginate[T any](pageSize, limit int, fetch func(start, n int) ([]T, bool, error)) ([]T, error) {
	var all []T
	for start := 0; ; {
		n := pageSize
		if limit > 0 && limit-len(all) < n {
			n = limit - len(all)
		}
		page, more, err := fetch(start, n)
		if err != nil {
			return all, err
		}
		all = append(all, page...)
		start += len(page)
		if !more || len(page) == 0 || (limit > 0 && len(all) >= limit) {
			return all, nil
		}
	}
}
