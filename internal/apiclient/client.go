package apiclient

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/getclue/clue-cli/internal/auth"
)

// NewForProfile returns a *ClientWithResponses configured with credentials from
// the named profile (env vars take precedence over the keychain) and the API
// base URL. If baseURLOverride is empty, the keychain-stored base URL is used;
// if that is also empty, auth.DefaultBaseURL is used.
func NewForProfile(profile, baseURLOverride string) (*ClientWithResponses, error) {
	r, err := auth.Resolve(profile)
	if err != nil {
		return nil, err
	}
	base := baseURLOverride
	if base == "" {
		base = r.BaseURL
	}
	if base == "" {
		base = auth.DefaultBaseURL
	}
	httpc := &http.Client{
		Timeout: 60 * time.Second,
		Transport: &auth.Transport{
			Username: r.Username,
			Password: r.Password,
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
