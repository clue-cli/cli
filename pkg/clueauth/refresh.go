package clueauth

import (
	"context"
	"errors"
	"net/url"
)

// Refresh exchanges the session's refresh_token for a fresh idToken/accessToken
// via Cognito /oauth2/token. The returned session has the new tokens; the
// refresh_token may have been rotated (preserved from original if Cognito
// didn't return a new one).
func Refresh(ctx context.Context, cfg Config, s *Session) (*Session, error) {
	if s == nil || s.RefreshToken == "" {
		return nil, errors.New("no refresh token; run `clue login`")
	}
	v := url.Values{}
	v.Set("grant_type", "refresh_token")
	v.Set("client_id", cfg.ClientID)
	v.Set("refresh_token", s.RefreshToken)

	tr, err := postToken(ctx, cfg, v)
	if err != nil {
		return nil, err
	}
	// Cognito's refresh response includes id_token + access_token but not always
	// a new refresh_token. Preserve the old one in that case.
	if tr.RefreshToken == "" {
		tr.RefreshToken = s.RefreshToken
	}
	out := tr.toSession(cfg, s.Source)
	out.Profile = s.Profile
	return out, nil
}
