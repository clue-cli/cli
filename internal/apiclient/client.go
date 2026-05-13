package apiclient

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/getclue/clue-cli/internal/auth"
)

// Options shape NewForProfile's behavior beyond the bare profile lookup.
type Options struct {
	// BaseURLOverride, if non-empty, replaces the resolved base URL.
	BaseURLOverride string
	// VerboseTo, if non-nil, enables request/response logging (with masked
	// Authorization header) to this writer. Typically os.Stderr when the
	// CLI is run with --verbose.
	VerboseTo io.Writer
}

// NewForProfile returns a *ClientWithResponses configured with credentials from
// the named profile (env vars take precedence over the keychain). The base URL
// resolution order is: explicit override → keychain-stored URL → DefaultBaseURL.
func NewForProfile(profile string, opts Options) (*ClientWithResponses, error) {
	r, err := auth.Resolve(profile)
	if err != nil {
		return nil, err
	}
	base := opts.BaseURLOverride
	if base == "" {
		base = r.BaseURL
	}
	if base == "" {
		base = auth.DefaultBaseURL
	}
	httpc := &http.Client{
		Timeout: 60 * time.Second,
		Transport: &auth.Transport{
			Username:  r.Username,
			Password:  r.Password,
			VerboseTo: opts.VerboseTo,
		},
	}
	c, err := NewClientWithResponses(base, WithHTTPClient(httpc))
	if err != nil {
		return nil, fmt.Errorf("init API client: %w", err)
	}
	return c, nil
}

// IsAuthError reports whether err is the not-logged-in sentinel.
func IsAuthError(err error) bool {
	return errors.Is(err, auth.ErrNotLoggedIn)
}
