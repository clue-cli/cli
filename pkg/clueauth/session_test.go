package clueauth

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestSessionEncodeRoundTrip(t *testing.T) {
	in := &Session{
		Version:      SessionVersion,
		IDToken:      "id.tok.fake",
		AccessToken:  "ac.tok.fake",
		RefreshToken: "rt.tok.fake",
		TokenType:    "Bearer",
		ExpiresAt:    time.Now().Add(1 * time.Hour).UTC().Round(time.Second),
		Source:       SourceBrowser,
		Profile:      "default",
		ClientID:     "abc123",
		APIBaseURL:   "https://api.getclue.com/v3/user",
		AuthDomain:   "auth.getclue.com",
		UpdatedAt:    time.Now().UTC().Round(time.Second),
	}
	blob, err := in.Encode()
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	out, err := DecodeSession(blob)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.IDToken != in.IDToken || out.RefreshToken != in.RefreshToken {
		t.Errorf("tokens did not round-trip: %+v vs %+v", in, out)
	}
	if out.Profile != "default" || out.Source != SourceBrowser {
		t.Errorf("metadata did not round-trip: %+v", out)
	}
	if !out.ExpiresAt.Equal(in.ExpiresAt) {
		t.Errorf("expiry did not round-trip: %v vs %v", in.ExpiresAt, out.ExpiresAt)
	}
}

func TestSessionRejectsUnknownVersion(t *testing.T) {
	blob := []byte(`{"version":999,"id_token":"x"}`)
	if _, err := DecodeSession(blob); err == nil {
		t.Fatal("expected error for unknown version, got nil")
	}
}

func TestNeedsRefresh(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name     string
		expiry   time.Time
		skew     time.Duration
		wantNeed bool
	}{
		{"already expired", now.Add(-5 * time.Minute), 60 * time.Second, true},
		{"expires within skew", now.Add(30 * time.Second), 60 * time.Second, true},
		{"plenty of headroom", now.Add(10 * time.Minute), 60 * time.Second, false},
		{"zero expiry — must refresh", time.Time{}, 60 * time.Second, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := &Session{ExpiresAt: c.expiry}
			if got := s.NeedsRefresh(c.skew); got != c.wantNeed {
				t.Errorf("got %v, want %v", got, c.wantNeed)
			}
		})
	}
}

func TestPopulateClaimsFromIDToken(t *testing.T) {
	// Build a tiny unsigned-style JWT: header.payload.signature
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	claims := map[string]any{
		"sub":          "abc-def",
		"phone_number": "+13036661234",
		"email":        "test@getclue.com",
	}
	payload, _ := json.Marshal(claims)
	payloadEnc := base64.RawURLEncoding.EncodeToString(payload)
	jwt := strings.Join([]string{header, payloadEnc, "sigplaceholder"}, ".")

	s := &Session{IDToken: jwt}
	s.PopulateClaimsFromIDToken()
	if s.Subject != "abc-def" || s.PhoneNumber != "+13036661234" || s.Email != "test@getclue.com" {
		t.Errorf("claims not populated: %+v", s)
	}
}
