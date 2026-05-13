package clueauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/cli/browser"
)

// LoginBrowserResult is what LoginBrowser returns on success.
type LoginBrowserResult struct {
	Session  *Session
	Redirect string // the redirect_uri we actually used
}

// LoginBrowser runs the OAuth 2.1 Authorization Code + PKCE flow:
//
//  1. Open a loopback HTTP listener on the first free port in LoopbackPorts.
//  2. Generate code_verifier + code_challenge (S256).
//  3. Open the system browser at Cognito Hosted UI's /oauth2/authorize.
//  4. Receive the authorization code on the loopback /callback.
//  5. Exchange code + verifier at Cognito /oauth2/token.
//  6. Return a Session.
//
// The function blocks until the user completes auth, the listener times out
// (5 min), or ctx is cancelled.
func LoginBrowser(ctx context.Context, cfg Config) (*LoginBrowserResult, error) {
	if cfg.ClientID == "" {
		return nil, errors.New("LoginBrowser: ClientID is required")
	}
	if cfg.AuthDomain == "" {
		return nil, errors.New("LoginBrowser: AuthDomain is required")
	}

	listener, port, err := openLoopbackListener()
	if err != nil {
		return nil, fmt.Errorf("could not open loopback listener: %w", err)
	}
	redirectURI := fmt.Sprintf("http://127.0.0.1:%d/callback", port)

	state, err := randomURLSafe(24)
	if err != nil {
		return nil, err
	}
	verifier, challenge, err := newPKCEPair()
	if err != nil {
		return nil, err
	}

	authURL := buildAuthorizeURL(cfg, redirectURI, state, challenge)

	codeCh := make(chan callbackResult, 1)
	srv := &http.Server{
		Handler:      callbackHandler(state, codeCh),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() { _ = srv.Serve(listener) }()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	// Try to open the browser, but don't fail the whole flow if it's missing —
	// the user can still paste the URL into a browser they have.
	if err := browser.OpenURL(authURL); err != nil {
		fmt.Fprintf(getStderr(), "clue: could not open browser automatically. Paste this URL into a browser to continue:\n  %s\n\n", authURL)
	}

	timeout := time.NewTimer(5 * time.Minute)
	defer timeout.Stop()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timeout.C:
		return nil, errors.New("timed out waiting for browser authorization (5 min)")
	case res := <-codeCh:
		if res.err != nil {
			return nil, res.err
		}
		tok, err := exchangeAuthCode(ctx, cfg, redirectURI, res.code, verifier)
		if err != nil {
			return nil, err
		}
		session := tok.toSession(cfg, SourceBrowser)
		return &LoginBrowserResult{Session: session, Redirect: redirectURI}, nil
	}
}

// --- callback handling ---

type callbackResult struct {
	code string
	err  error
}

func callbackHandler(expectedState string, out chan<- callbackResult) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/callback" {
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query()
		if e := q.Get("error"); e != "" {
			out <- callbackResult{err: fmt.Errorf("Cognito returned error: %s (%s)", e, q.Get("error_description"))}
			writeCallbackHTML(w, false, "Authentication failed.")
			return
		}
		state := q.Get("state")
		code := q.Get("code")
		if state == "" || code == "" {
			out <- callbackResult{err: errors.New("callback missing state or code")}
			writeCallbackHTML(w, false, "Malformed authentication callback.")
			return
		}
		if state != expectedState {
			out <- callbackResult{err: errors.New("callback state mismatch (possible CSRF)")}
			writeCallbackHTML(w, false, "Security check failed (state mismatch).")
			return
		}
		out <- callbackResult{code: code}
		writeCallbackHTML(w, true, "You can close this tab and return to your terminal.")
	})
}

func writeCallbackHTML(w http.ResponseWriter, ok bool, msg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	color := "#0a7d3e"
	heading := "Logged in"
	if !ok {
		color = "#a3261d"
		heading = "Login failed"
	}
	fmt.Fprintf(w, `<!doctype html><html><head><meta charset="utf-8"><title>clue CLI</title></head>
<body style="font-family:system-ui,sans-serif;margin:8vh auto;max-width:480px;text-align:center;color:#222">
  <h1 style="color:%s;margin-bottom:0.3em">%s</h1>
  <p>%s</p>
</body></html>`, color, heading, msg)
}

// --- helpers ---

func openLoopbackListener() (net.Listener, int, error) {
	var lastErr error
	for _, port := range LoopbackPorts {
		l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			return l, port, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = errors.New("no loopback ports available")
	}
	return nil, 0, lastErr
}

func newPKCEPair() (verifier, challenge string, err error) {
	v, err := randomURLSafe(64)
	if err != nil {
		return "", "", err
	}
	h := sha256.Sum256([]byte(v))
	c := base64.RawURLEncoding.EncodeToString(h[:])
	return v, c, nil
}

func randomURLSafe(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func buildAuthorizeURL(cfg Config, redirectURI, state, challenge string) string {
	v := url.Values{}
	v.Set("response_type", "code")
	v.Set("client_id", cfg.ClientID)
	v.Set("redirect_uri", redirectURI)
	v.Set("scope", cfg.Scopes)
	v.Set("state", state)
	v.Set("code_challenge", challenge)
	v.Set("code_challenge_method", "S256")
	return cfg.authorizeURL() + "?" + v.Encode()
}

// exchangeAuthCode hits POST /oauth2/token with the authorization-code grant.
func exchangeAuthCode(ctx context.Context, cfg Config, redirectURI, code, verifier string) (*tokenResponse, error) {
	v := url.Values{}
	v.Set("grant_type", "authorization_code")
	v.Set("client_id", cfg.ClientID)
	v.Set("code", code)
	v.Set("redirect_uri", redirectURI)
	v.Set("code_verifier", verifier)
	return postToken(ctx, cfg, v)
}

func postToken(ctx context.Context, cfg Config, form url.Values) (*tokenResponse, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", cfg.tokenURL(),
		strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if cfg.UserAgent != "" {
		req.Header.Set("User-Agent", cfg.UserAgent)
	}
	resp, err := tokenHTTPClient(cfg).Do(req)
	if err != nil {
		return nil, fmt.Errorf("token endpoint unreachable: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("token endpoint %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var tr tokenResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return nil, fmt.Errorf("could not parse token response: %w", err)
	}
	if tr.IDToken == "" {
		return nil, errors.New("token response missing id_token")
	}
	return &tr, nil
}

func tokenHTTPClient(cfg Config) *http.Client {
	// Reasonable timeout; the actual request is small.
	c := &http.Client{Timeout: 30 * time.Second}
	// Insecure mode lives in transport.go's helper to avoid duplicating TLS config.
	if cfg.Insecure {
		c.Transport = insecureTransport()
	}
	return c
}

// getStderr is a seam for tests.
var getStderr = func() io.Writer { return defaultStderr() }
