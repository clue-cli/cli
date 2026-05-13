package clueauth

import (
	"fmt"
	"os"
	"strings"
)

// Default endpoints — production values baked at build time so the CLI works
// out of the box. Each one is overridable via env var or Config field.
const (
	// DefaultClientID is the Cognito App Client ID for the clue CLI (created in
	// pool us-east-1_qvch4ui2z on 2026-05-13).
	DefaultClientID = "1m59c4kk9jvo16tj6pq87h5oeo"

	// DefaultAuthDomain is the Cognito Hosted UI domain. Drives /oauth2/authorize
	// and /oauth2/token.
	DefaultAuthDomain = "auth.getclue.com"

	// DefaultAPIBaseURL is the user-api production base for /cli/* routes.
	DefaultAPIBaseURL = "https://api.getclue.com/v3/user"

	// DefaultScopes requested in the PKCE flow.
	DefaultScopes = "openid email profile"

	// KeychainService used by zalando/go-keyring.
	KeychainService = "com.getclue.cli"
)

// LoopbackPorts are the allowed redirect URI ports for PKCE; each is registered
// on the Cognito App Client. The order is preference — the CLI tries them in
// sequence and uses the first free one.
var LoopbackPorts = []int{8585, 8586, 8587, 8588, 8589}

// Config is everything callers can tweak. Sane defaults come from EnvConfig() or
// DefaultConfig().
type Config struct {
	ClientID    string // Cognito App Client ID
	AuthDomain  string // host portion only, e.g. "auth.getclue.com"
	APIBaseURL  string // user-api base, e.g. "https://api.getclue.com/v3/user"
	Scopes      string // space-separated OAuth scopes
	UserAgent   string // sent as User-Agent on all HTTP calls
	Profile     string // keychain account key; allows multi-account
	DeviceName  string // X-Clue-Device-Name; if "" the hostname is used
	Insecure    bool   // skip TLS verify (dev only)
}

// DefaultConfig returns the baked-in production config.
func DefaultConfig() Config {
	return Config{
		ClientID:   DefaultClientID,
		AuthDomain: DefaultAuthDomain,
		APIBaseURL: DefaultAPIBaseURL,
		Scopes:     DefaultScopes,
		Profile:    "default",
	}
}

// EnvConfig overlays environment variables on top of DefaultConfig.
//
//	CLUE_CLI_CLIENT_ID      Cognito App Client ID
//	CLUE_AUTH_DOMAIN        Cognito Hosted UI host (no scheme)
//	CLUE_API_BASE_URL       user-api base URL
//	CLUE_CLI_SCOPES         OAuth scopes (space-separated)
//	CLUE_PROFILE            keychain account / profile name
//	CLUE_DEVICE_NAME        override device_name sent in audit headers
//	CLUE_INSECURE_TLS=1     skip TLS verification (dev only)
func EnvConfig() Config {
	c := DefaultConfig()
	if v := os.Getenv("CLUE_CLI_CLIENT_ID"); v != "" {
		c.ClientID = v
	}
	if v := os.Getenv("CLUE_AUTH_DOMAIN"); v != "" {
		c.AuthDomain = v
	}
	if v := os.Getenv("CLUE_API_BASE_URL"); v != "" {
		c.APIBaseURL = v
	}
	if v := os.Getenv("CLUE_CLI_SCOPES"); v != "" {
		c.Scopes = v
	}
	if v := os.Getenv("CLUE_PROFILE"); v != "" {
		c.Profile = v
	}
	if v := os.Getenv("CLUE_DEVICE_NAME"); v != "" {
		c.DeviceName = v
	}
	if strings.EqualFold(os.Getenv("CLUE_INSECURE_TLS"), "1") {
		c.Insecure = true
	}
	return c
}

// authorizeURL returns the Cognito /oauth2/authorize endpoint.
func (c Config) authorizeURL() string {
	return fmt.Sprintf("https://%s/oauth2/authorize", c.AuthDomain)
}

// tokenURL returns the Cognito /oauth2/token endpoint.
func (c Config) tokenURL() string {
	return fmt.Sprintf("https://%s/oauth2/token", c.AuthDomain)
}

// apiURL returns "{APIBaseURL}{path}", joining with a single "/".
func (c Config) apiURL(p string) string {
	base := strings.TrimRight(c.APIBaseURL, "/")
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return base + p
}
