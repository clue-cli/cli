package cli

import (
	"net/http"
	"strings"
	"testing"
)

func TestParseTimePtrFormats(t *testing.T) {
	for _, in := range []string{
		"2026-05-13",
		"2026-05-13T08:30:00Z",
		"2026-05-13T08:30:00.500Z",
		"2026-05-13T08:30:00",
	} {
		got, err := parseTimePtr(in)
		if err != nil {
			t.Errorf("parseTimePtr(%q) err: %v", in, err)
		}
		if got == nil {
			t.Errorf("parseTimePtr(%q) = nil, want non-nil", in)
		}
	}
}

func TestParseTimePtrEmpty(t *testing.T) {
	got, err := parseTimePtr("")
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Errorf("empty input should return nil pointer, got %v", got)
	}
}

func TestParseTimePtrInvalid(t *testing.T) {
	if _, err := parseTimePtr("not-a-timestamp"); err == nil {
		t.Errorf("expected error for invalid timestamp")
	}
}

func TestDotted(t *testing.T) {
	m := map[string]any{
		"a": map[string]any{
			"b": map[string]any{"c": "leaf"},
		},
		"top": 42,
	}
	if got := dotted(m, "top"); got != 42 {
		t.Errorf("dotted top = %v, want 42", got)
	}
	if got := dotted(m, "a.b.c"); got != "leaf" {
		t.Errorf("dotted nested = %v, want leaf", got)
	}
	if got := dotted(m, "missing"); got != nil {
		t.Errorf("missing key = %v, want nil", got)
	}
	if got := dotted(m, "a.missing.c"); got != nil {
		t.Errorf("missing intermediate = %v, want nil", got)
	}
}

func TestStringify(t *testing.T) {
	cases := []struct {
		in   any
		want string
	}{
		{nil, ""},
		{"hello", "hello"},
		{float64(42), "42"},      // JSON-decoded ints come in as float64
		{float64(3.14), "3.14"},
		{true, "true"},
		{false, "false"},
	}
	for _, c := range cases {
		if got := stringify(c.in); got != c.want {
			t.Errorf("stringify(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestHTTPError(t *testing.T) {
	cases := []struct {
		status int
		header http.Header
		want   string
	}{
		{200, nil, ""},
		{401, nil, "run `clue auth login`"},
		{403, nil, "lacks access"},
		{404, nil, "not found"},
		{429, http.Header{"Retry-After": []string{"30"}}, "retry after 30s"},
		{429, nil, "rate limited"},
		{500, nil, "500"},
	}
	for _, c := range cases {
		// Real http.Response.Status is "500 Internal Server Error" — include the code.
		statusLine := http.StatusText(c.status)
		if c.status != 200 {
			statusLine = "500 Internal Server Error"
			if c.status != 500 {
				statusLine = http.StatusText(c.status)
			}
		}
		resp := &http.Response{StatusCode: c.status, Status: statusLine, Header: c.header}
		err := httpError(resp, []byte("oops"))
		if c.want == "" {
			if err != nil {
				t.Errorf("status %d should be ok, got %v", c.status, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("status %d → err %v, want substring %q", c.status, err, c.want)
		}
	}
}

func TestParsePositionals(t *testing.T) {
	// parsePositionals lives in internal/mcp/server.go; the cobra side relies
	// on the same conventions (Use strings like "properties <idEquipment>").
	// Verify the cobra side: parseInt handles numeric positional args.
	if n, err := parseInt("123", "x"); err != nil || n != 123 {
		t.Errorf("parseInt(\"123\") = (%d, %v), want (123, nil)", n, err)
	}
	if _, err := parseInt("abc", "x"); err == nil {
		t.Errorf("parseInt(\"abc\") should error")
	}
}
