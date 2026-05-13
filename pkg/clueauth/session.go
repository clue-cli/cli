package clueauth

import (
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// SessionVersion is bumped when the on-disk/keychain format changes; older
// blobs are detected by version mismatch and a re-login is forced.
const SessionVersion = 1

// Source describes how the current session was acquired. Diagnostic only.
type Source string

const (
	SourceBrowser Source = "browser"
	SourceDevice  Source = "device"
	SourceUnknown Source = "unknown"
)

// Session is the local persisted authentication state. It mirrors Cognito's
// token response (id/access/refresh + expiry) plus a small amount of metadata.
type Session struct {
	Version          int       `json:"version"`
	IDToken          string    `json:"id_token"`
	AccessToken      string    `json:"access_token"`
	RefreshToken     string    `json:"refresh_token"`
	TokenType        string    `json:"token_type"`
	ExpiresAt        time.Time `json:"expires_at"`        // when ID/access tokens expire
	RefreshExpiresAt time.Time `json:"refresh_expires_at"` // best-effort; Cognito doesn't always include
	Source           Source    `json:"source"`
	Profile          string    `json:"profile"`
	APIBaseURL       string    `json:"api_base_url"`
	AuthDomain       string    `json:"auth_domain"`
	ClientID         string    `json:"client_id"`
	UpdatedAt        time.Time `json:"updated_at"`

	// Cached identity claims extracted from the idToken — convenience for the
	// CLI to print "Logged in as ..." without an API call.
	Subject     string `json:"sub,omitempty"`      // Cognito user sub
	PhoneNumber string `json:"phone_number,omitempty"`
	Email       string `json:"email,omitempty"`
}

// Encode marshals to bytes for keychain/file storage.
func (s *Session) Encode() ([]byte, error) {
	return json.Marshal(s)
}

// DecodeSession parses bytes from keychain/file storage. Returns an error if
// the version is unknown (forces re-login).
func DecodeSession(b []byte) (*Session, error) {
	var s Session
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	if s.Version != SessionVersion {
		return nil, errors.New("session: unsupported on-disk format version; please run `clue login` again")
	}
	if s.TokenType == "" {
		s.TokenType = "Bearer"
	}
	return &s, nil
}

// NeedsRefresh reports whether the idToken is at or past expiry minus skew.
func (s *Session) NeedsRefresh(skew time.Duration) bool {
	if s.ExpiresAt.IsZero() {
		return true
	}
	return time.Now().Add(skew).After(s.ExpiresAt)
}

// PopulateClaimsFromIDToken decodes the JWT payload (no signature check; that's
// done by the API Gateway authorizer server-side) and stuffs the well-known
// claims onto the Session struct. Best effort — if decoding fails the call is
// silent.
func (s *Session) PopulateClaimsFromIDToken() {
	claims, err := parseUnverifiedJWTClaims(s.IDToken)
	if err != nil {
		return
	}
	if v, _ := claims["sub"].(string); v != "" {
		s.Subject = v
	}
	if v, _ := claims["phone_number"].(string); v != "" {
		s.PhoneNumber = v
	}
	if v, _ := claims["email"].(string); v != "" {
		s.Email = v
	}
}

// FillExpiry sets ExpiresAt from a Cognito-style expires_in (seconds).
func (s *Session) FillExpiry(expiresInSeconds int) {
	if expiresInSeconds <= 0 {
		expiresInSeconds = 3600
	}
	s.ExpiresAt = time.Now().Add(time.Duration(expiresInSeconds) * time.Second)
}

// --- tokenResponse: Cognito's /oauth2/token response, used by both PKCE + device flows ---

type tokenResponse struct {
	IDToken      string `json:"id_token"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

func (t tokenResponse) toSession(cfg Config, src Source) *Session {
	s := &Session{
		Version:      SessionVersion,
		IDToken:      t.IDToken,
		AccessToken:  t.AccessToken,
		RefreshToken: t.RefreshToken,
		TokenType:    strDefault(t.TokenType, "Bearer"),
		Source:       src,
		Profile:      cfg.Profile,
		APIBaseURL:   cfg.APIBaseURL,
		AuthDomain:   cfg.AuthDomain,
		ClientID:     cfg.ClientID,
		UpdatedAt:    time.Now(),
	}
	s.FillExpiry(t.ExpiresIn)
	s.PopulateClaimsFromIDToken()
	return s
}

func strDefault(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}
