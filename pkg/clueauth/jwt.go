package clueauth

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
)

// parseUnverifiedJWTClaims decodes the payload segment of a JWT without verifying
// the signature. We rely on the API Gateway Cognito authorizer for verification;
// the CLI only needs read-only access to a few well-known claims for cosmetic
// display (sub, phone_number, email).
//
// DO NOT use this anywhere that needs trust in the claims.
func parseUnverifiedJWTClaims(tok string) (map[string]any, error) {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return nil, errors.New("not a JWT")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		raw, err = base64.URLEncoding.DecodeString(parts[1])
		if err != nil {
			return nil, err
		}
	}
	var claims map[string]any
	if err := json.Unmarshal(raw, &claims); err != nil {
		return nil, err
	}
	return claims, nil
}
