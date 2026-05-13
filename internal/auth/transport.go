package auth

import "net/http"

// Transport wraps an http.RoundTripper and injects HTTP Basic auth.
// If Inner is nil, http.DefaultTransport is used.
type Transport struct {
	Username string
	Password string
	Inner    http.RoundTripper
}

func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	r := req.Clone(req.Context())
	r.SetBasicAuth(t.Username, t.Password)
	inner := t.Inner
	if inner == nil {
		inner = http.DefaultTransport
	}
	return inner.RoundTrip(r)
}
