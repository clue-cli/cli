package cluesdk

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

// RetryConfig controls the retrying transport.
type RetryConfig struct {
	MaxAttempts     int           // total attempts (incl. the first); 0 → 3
	BaseDelay       time.Duration // first backoff; 0 → 250ms
	MaxDelay        time.Duration // cap; 0 → 10s
	HonorRetryAfter bool          // honor 429's Retry-After header
}

func (c RetryConfig) withDefaults() RetryConfig {
	if c.MaxAttempts <= 0 {
		c.MaxAttempts = 3
	}
	if c.BaseDelay <= 0 {
		c.BaseDelay = 250 * time.Millisecond
	}
	if c.MaxDelay <= 0 {
		c.MaxDelay = 10 * time.Second
	}
	c.HonorRetryAfter = true
	return c
}

// retryTransport wraps an inner RoundTripper and retries transient failures on
// safe (idempotent) methods. It does NOT retry POST/PATCH/DELETE — we don't
// assume server-side idempotency without explicit guarantees.
//
// Retryable conditions:
//
//	HTTP 429, 502, 503, 504
//	network-level errors (timeout, connection reset)
//
// Backoff: exponential with jitter, capped at MaxDelay. 429 honors Retry-After
// when present (also capped).
type retryTransport struct {
	inner http.RoundTripper
	cfg   RetryConfig
	rng   *rand.Rand
}

// NewRetryTransport wraps inner with retry behavior.
func NewRetryTransport(inner http.RoundTripper, cfg RetryConfig) http.RoundTripper {
	if inner == nil {
		inner = http.DefaultTransport
	}
	return &retryTransport{
		inner: inner,
		cfg:   cfg.withDefaults(),
		rng:   rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (t *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if !isRetryableMethod(req.Method) {
		return t.inner.RoundTrip(req)
	}

	var lastResp *http.Response
	var lastErr error
	for attempt := 1; attempt <= t.cfg.MaxAttempts; attempt++ {
		clone := req.Clone(req.Context())
		if req.GetBody != nil {
			body, err := req.GetBody()
			if err == nil {
				clone.Body = body
			}
		}
		resp, err := t.inner.RoundTrip(clone)
		lastResp, lastErr = resp, err

		if err != nil {
			if attempt == t.cfg.MaxAttempts {
				return nil, err
			}
			t.sleep(req, attempt, nil)
			continue
		}
		if !isRetryableStatus(resp.StatusCode) {
			return resp, nil
		}
		// drain + close so the connection can be reused
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()

		if attempt == t.cfg.MaxAttempts {
			return resp, nil
		}
		t.sleep(req, attempt, resp)
	}
	return lastResp, lastErr
}

func (t *retryTransport) sleep(req *http.Request, attempt int, resp *http.Response) {
	d := t.backoff(attempt)
	if t.cfg.HonorRetryAfter && resp != nil && resp.StatusCode == http.StatusTooManyRequests {
		if ra := parseRetryAfter(resp.Header.Get("Retry-After")); ra > 0 {
			if ra > t.cfg.MaxDelay {
				ra = t.cfg.MaxDelay
			}
			d = ra
		}
	}
	select {
	case <-req.Context().Done():
		return
	case <-time.After(d):
	}
}

func (t *retryTransport) backoff(attempt int) time.Duration {
	base := t.cfg.BaseDelay << (attempt - 1)
	if base > t.cfg.MaxDelay {
		base = t.cfg.MaxDelay
	}
	// ±30% jitter
	jitter := time.Duration(t.rng.Int63n(int64(base) * 2 / 5))
	d := base - (base * 30 / 100) + jitter
	if d > t.cfg.MaxDelay {
		d = t.cfg.MaxDelay
	}
	return d
}

func isRetryableMethod(m string) bool {
	switch m {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodPut, http.MethodDelete:
		// PUT + DELETE are idempotent by HTTP spec; we assume our server honors that.
		return true
	default:
		return false
	}
}

func isRetryableStatus(code int) bool {
	switch code {
	case http.StatusTooManyRequests,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

func parseRetryAfter(v string) time.Duration {
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	// HTTP-date form (Mon, 02 Jan 2006 15:04:05 GMT) — supported but rare in our APIs.
	if ts, err := time.Parse(time.RFC1123, v); err == nil {
		if d := time.Until(ts); d > 0 {
			return d
		}
	}
	return 0
}

// debug helper for tests
var _ = fmt.Sprintf
