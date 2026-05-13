package cluesdk

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/clue-cli/cli/pkg/clueauth"
)

// Client is the high-level entry point for /cli/v1/*. Construct it with NewClient.
//
// Concurrency: safe for concurrent use; the underlying http.Client + authenticator
// handle their own locking.
type Client struct {
	cfg         clueauth.Config
	httpClient  *http.Client
	verboseTo   io.Writer
	userAgent   string
	deviceName  string
}

// Options shape the client beyond the defaults baked into the Authenticator.
type Options struct {
	HTTPClient *http.Client       // override the default (with retries)
	Retry      RetryConfig        // retry tuning; ignored if HTTPClient set
	VerboseTo  io.Writer          // request/response dump (Authorization masked)
	UserAgent  string             // override the User-Agent string
	DeviceName string             // X-Clue-Device-Name header
}

// NewClient wires up an authenticated, retrying HTTP client around the given
// authenticator. The Authenticator must already hold a valid (or refresh-able)
// session.
func NewClient(auth *clueauth.Authenticator, opts Options) (*Client, error) {
	if auth == nil {
		return nil, errors.New("cluesdk.NewClient: authenticator is required")
	}
	cfg := authConfigFromSession(auth)

	if opts.UserAgent == "" {
		opts.UserAgent = "clue-cli"
	}

	hc := opts.HTTPClient
	if hc == nil {
		authTr := auth.Transport(nil)
		retryTr := NewRetryTransport(authTr, opts.Retry)
		hc = &http.Client{
			Timeout:   60 * time.Second,
			Transport: retryTr,
		}
	}
	return &Client{
		cfg:        cfg,
		httpClient: hc,
		verboseTo:  opts.VerboseTo,
		userAgent:  opts.UserAgent,
		deviceName: opts.DeviceName,
	}, nil
}

// authConfigFromSession reconstructs the Config the SDK needs from the
// authenticator's stored session. We re-read from the session so the SDK is
// always pointed at the same API base / domain the user logged in against.
func authConfigFromSession(a *clueauth.Authenticator) clueauth.Config {
	s := a.Session()
	cfg := clueauth.DefaultConfig()
	if s.APIBaseURL != "" {
		cfg.APIBaseURL = s.APIBaseURL
	}
	if s.AuthDomain != "" {
		cfg.AuthDomain = s.AuthDomain
	}
	if s.ClientID != "" {
		cfg.ClientID = s.ClientID
	}
	if s.Profile != "" {
		cfg.Profile = s.Profile
	}
	return cfg
}

// ---------------- typed endpoints ----------------

// GetMe calls GET /cli/v1/me.
func (c *Client) GetMe(ctx context.Context) (*Me, error) {
	var env itemEnvelope[Me]
	if err := c.do(ctx, "GET", "/cli/v1/me", nil, nil, &env); err != nil {
		return nil, err
	}
	return &env.Data, nil
}

// AssetsPage is one page of results from ListAssets.
type AssetsPage struct {
	Assets     []Asset
	Pagination Pagination
	RequestID  string
}

// ListAssets calls GET /cli/v1/assets.
func (c *Client) ListAssets(ctx context.Context, p ListParams) (*AssetsPage, error) {
	q := pageQuery(p)
	var env listEnvelope[Asset]
	if err := c.do(ctx, "GET", "/cli/v1/assets", q, nil, &env); err != nil {
		return nil, err
	}
	return &AssetsPage{
		Assets:     env.Data,
		Pagination: env.Pagination,
		RequestID:  env.RequestID,
	}, nil
}

// ProjectsPage / WorkOrdersPage / InspectionsPage mirror AssetsPage.
type ProjectsPage struct {
	Projects   []Project
	Pagination Pagination
	RequestID  string
}

type WorkOrdersPage struct {
	WorkOrders []WorkOrder
	Pagination Pagination
	RequestID  string
}

type InspectionsPage struct {
	Inspections []Inspection
	Pagination  Pagination
	RequestID   string
}

// ListProjects calls GET /cli/v1/projects.
func (c *Client) ListProjects(ctx context.Context, p ListParams) (*ProjectsPage, error) {
	var env listEnvelope[Project]
	if err := c.do(ctx, "GET", "/cli/v1/projects", pageQuery(p), nil, &env); err != nil {
		return nil, err
	}
	return &ProjectsPage{Projects: env.Data, Pagination: env.Pagination, RequestID: env.RequestID}, nil
}

// ListWorkOrders calls GET /cli/v1/work-orders.
func (c *Client) ListWorkOrders(ctx context.Context, p ListParams) (*WorkOrdersPage, error) {
	var env listEnvelope[WorkOrder]
	if err := c.do(ctx, "GET", "/cli/v1/work-orders", pageQuery(p), nil, &env); err != nil {
		return nil, err
	}
	return &WorkOrdersPage{WorkOrders: env.Data, Pagination: env.Pagination, RequestID: env.RequestID}, nil
}

// ListInspections calls GET /cli/v1/inspections.
func (c *Client) ListInspections(ctx context.Context, p ListParams) (*InspectionsPage, error) {
	var env listEnvelope[Inspection]
	if err := c.do(ctx, "GET", "/cli/v1/inspections", pageQuery(p), nil, &env); err != nil {
		return nil, err
	}
	return &InspectionsPage{Inspections: env.Data, Pagination: env.Pagination, RequestID: env.RequestID}, nil
}

func pageQuery(p ListParams) url.Values {
	q := url.Values{}
	if p.Page > 0 {
		q.Set("page", strconv.Itoa(p.Page))
	}
	if p.PageSize > 0 {
		q.Set("pageSize", strconv.Itoa(p.PageSize))
	}
	return q
}

// ---------------- transport ----------------

// do builds a request, runs it, and decodes the response into `out`. Non-2xx
// responses are decoded into an *APIError. Network/transport errors are
// returned as-is.
func (c *Client) do(
	ctx context.Context,
	method, path string,
	query url.Values,
	bodyJSON any,
	out any,
) error {
	u, err := url.Parse(c.cfg.APIBaseURL + path)
	if err != nil {
		return fmt.Errorf("bad URL: %w", err)
	}
	if query != nil {
		u.RawQuery = query.Encode()
	}

	var bodyReader io.Reader
	if bodyJSON != nil {
		b, err := json.Marshal(bodyJSON)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), bodyReader)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if bodyJSON != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	if c.deviceName != "" {
		req.Header.Set("X-Clue-Device-Name", c.deviceName)
	}
	req.Header.Set("X-Clue-Client-Version", clientVersion)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if out == nil || len(raw) == 0 {
			return nil
		}
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
		return nil
	}

	// Try the stable error envelope first.
	var ee errorEnvelope
	if err := json.Unmarshal(raw, &ee); err == nil && ee.Error.Code != "" {
		return &APIError{
			HTTPStatus: resp.StatusCode,
			Code:       ee.Error.Code,
			Message:    ee.Error.Message,
			Details:    ee.Error.Details,
			RequestID:  ee.RequestID,
		}
	}
	// Fall back to a generic non-2xx error.
	return &APIError{
		HTTPStatus: resp.StatusCode,
		Code:       fallbackCodeForStatus(resp.StatusCode),
		Message:    fallbackMessageForStatus(resp.StatusCode, raw),
		RequestID:  resp.Header.Get("X-Request-Id"),
	}
}

func fallbackCodeForStatus(s int) string {
	switch s {
	case http.StatusUnauthorized:
		return ErrUnauthenticated
	case http.StatusForbidden:
		return ErrForbidden
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusTooManyRequests:
		return ErrRateLimited
	case http.StatusConflict:
		return ErrConflict
	default:
		return ErrInternal
	}
}

func fallbackMessageForStatus(s int, body []byte) string {
	snippet := strings.TrimSpace(string(body))
	if len(snippet) > 200 {
		snippet = snippet[:200] + "..."
	}
	if snippet == "" {
		return http.StatusText(s)
	}
	return snippet
}

// clientVersion is stamped by build flags via cmd/clue (see internal/buildinfo).
// Defaults to "dev" when not set. The CLI overrides this before constructing a
// client.
var clientVersion = "dev"

// SetClientVersion lets the CLI plant its build version on outbound requests.
func SetClientVersion(v string) { clientVersion = v }
