package auth

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"time"
)

// Transport wraps an http.RoundTripper and injects HTTP Basic auth.
// If Inner is nil, http.DefaultTransport is used.
type Transport struct {
	Username string
	Password string
	Inner    http.RoundTripper

	// VerboseTo, if non-nil, receives one log entry per request: the wire-form
	// of the request (without the Authorization header) and the response status
	// line + body size. Intended for the CLI's --verbose flag.
	VerboseTo io.Writer
}

func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	r := req.Clone(req.Context())
	r.SetBasicAuth(t.Username, t.Password)

	if t.VerboseTo != nil {
		// Mask Authorization before dumping.
		masked := r.Clone(r.Context())
		masked.Header = r.Header.Clone()
		masked.Header.Set("Authorization", "Basic ***")
		if dump, err := httputil.DumpRequestOut(masked, false); err == nil {
			fmt.Fprintf(t.VerboseTo, "→ %s", dump)
		}
	}

	inner := t.Inner
	if inner == nil {
		inner = http.DefaultTransport
	}
	start := time.Now()
	resp, err := inner.RoundTrip(r)
	if t.VerboseTo != nil {
		if err != nil {
			fmt.Fprintf(t.VerboseTo, "← error after %s: %v\n", time.Since(start), err)
		} else {
			fmt.Fprintf(t.VerboseTo, "← %s (%s, %d bytes)\n", resp.Status, time.Since(start), resp.ContentLength)
		}
	}
	return resp, err
}
