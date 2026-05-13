package clueauth

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"os"
	"sync"
	"time"
)

const refreshSkew = 60 * time.Second // refresh 1 minute before token expiry

// Authenticator owns the live session and refresh state machine. Constructed
// via NewAuthenticator. Pass its Transport() into an *http.Client to get
// authed + auto-refreshing requests.
type Authenticator struct {
	cfg     Config
	storage Storage

	mu      sync.Mutex
	session *Session
}

// NewAuthenticator loads the session for cfg.Profile from storage. Returns
// ErrNoSession (wrapped) if the user isn't logged in yet.
func NewAuthenticator(cfg Config, st Storage) (*Authenticator, error) {
	blob, err := st.Load(cfg.Profile)
	if err != nil {
		return nil, err
	}
	sess, err := DecodeSession(blob)
	if err != nil {
		return nil, err
	}
	return &Authenticator{cfg: cfg, storage: st, session: sess}, nil
}

// NewAuthenticatorFromSession constructs an Authenticator around an in-memory
// session (useful right after LoginBrowser / LoginDevice). The session is
// persisted to storage.
func NewAuthenticatorFromSession(cfg Config, st Storage, sess *Session) (*Authenticator, error) {
	if sess == nil {
		return nil, fmt.Errorf("nil session")
	}
	blob, err := sess.Encode()
	if err != nil {
		return nil, err
	}
	if err := st.Save(cfg.Profile, blob); err != nil {
		return nil, err
	}
	return &Authenticator{cfg: cfg, storage: st, session: sess}, nil
}

// Session returns a copy of the current session.
func (a *Authenticator) Session() Session {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session == nil {
		return Session{}
	}
	return *a.session
}

// IDToken returns a valid idToken, refreshing first if needed.
func (a *Authenticator) IDToken(ctx context.Context) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session == nil {
		return "", ErrNoSession
	}
	if a.session.NeedsRefresh(refreshSkew) {
		if err := a.refreshLocked(ctx); err != nil {
			return "", err
		}
	}
	return a.session.IDToken, nil
}

// PhoneNumber returns the cached phone_number claim from the current session.
// Used to populate the User-Id header user-api expects.
func (a *Authenticator) PhoneNumber() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session == nil {
		return ""
	}
	return a.session.PhoneNumber
}

// Logout deletes the session from storage and clears in-memory state.
func (a *Authenticator) Logout() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.session = nil
	return a.storage.Delete(a.cfg.Profile)
}

func (a *Authenticator) refreshLocked(ctx context.Context) error {
	newSess, err := Refresh(ctx, a.cfg, a.session)
	if err != nil {
		return err
	}
	blob, err := newSess.Encode()
	if err != nil {
		return err
	}
	if err := a.storage.Save(a.cfg.Profile, blob); err != nil {
		return err
	}
	a.session = newSess
	return nil
}

// Transport returns an http.RoundTripper that adds Authorization + User-Id
// headers to every request and triggers a refresh if the cached idToken is
// near expiry. If inner is nil, http.DefaultTransport is used (or an insecure
// transport if cfg.Insecure is set).
func (a *Authenticator) Transport(inner http.RoundTripper) http.RoundTripper {
	if inner == nil {
		if a.cfg.Insecure {
			inner = insecureTransport()
		} else {
			inner = http.DefaultTransport
		}
	}
	return &authTransport{auth: a, inner: inner}
}

type authTransport struct {
	auth      *Authenticator
	inner     http.RoundTripper
	VerboseTo io.Writer // optional verbose logging
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	idToken, err := t.auth.IDToken(req.Context())
	if err != nil {
		return nil, err
	}
	r := req.Clone(req.Context())
	r.Header.Set("Authorization", "Bearer "+idToken)
	// user-api's Cognito authorizer maps the JWT's phone_number claim into a
	// User-Id header automatically at API Gateway level — but we also send it
	// explicitly here as a fallback for local-dev (where the Authorizer isn't
	// running) and for clarity in audit logs.
	if phone := t.auth.PhoneNumber(); phone != "" && r.Header.Get("User-Id") == "" {
		r.Header.Set("User-Id", phone)
	}

	if t.VerboseTo != nil {
		masked := r.Clone(r.Context())
		masked.Header = r.Header.Clone()
		masked.Header.Set("Authorization", "Bearer ***")
		if dump, err := httputil.DumpRequestOut(masked, false); err == nil {
			fmt.Fprintf(t.VerboseTo, "→ %s", dump)
		}
	}

	start := time.Now()
	resp, err := t.inner.RoundTrip(r)
	if t.VerboseTo != nil {
		if err != nil {
			fmt.Fprintf(t.VerboseTo, "← error after %s: %v\n", time.Since(start), err)
		} else {
			fmt.Fprintf(t.VerboseTo, "← %s (%s, %d bytes)\n", resp.Status, time.Since(start), resp.ContentLength)
		}
	}
	return resp, err
}

// SetVerbose enables masked request/response logging on this transport.
func (t *authTransport) SetVerbose(w io.Writer) { t.VerboseTo = w }

// --- shared TLS helper ---

func insecureTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} // dev only
	return t
}

// defaultStderr is a seam for testing; resolves to os.Stderr.
func defaultStderr() io.Writer { return os.Stderr }
