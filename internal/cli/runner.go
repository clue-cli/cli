package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/getclue/clue-cli/internal/apiclient"
	"github.com/getclue/clue-cli/internal/output"
	"github.com/spf13/cobra"
)

// parseTimePtr parses an ISO 8601 / RFC 3339 timestamp (or YYYY-MM-DD shorthand)
// into a *time.Time. Empty input returns (nil, nil).
func parseTimePtr(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("invalid timestamp %q (want RFC 3339, e.g. 2026-05-01T00:00:00Z, or YYYY-MM-DD)", s)
}

// clientFromFlags resolves credentials + base URL from the cobra flag set and
// returns a ready-to-use API client. Honors the global --verbose flag by
// piping request/response logs to stderr.
func clientFromFlags(cmd *cobra.Command) (*apiclient.ClientWithResponses, error) {
	profile, _ := cmd.Flags().GetString("profile")
	baseURL, _ := cmd.Flags().GetString("base-url")
	verbose, _ := cmd.Flags().GetBool("verbose")
	opts := apiclient.Options{BaseURLOverride: baseURL}
	if verbose {
		opts.VerboseTo = cmd.ErrOrStderr()
	}
	return apiclient.NewForProfile(profile, opts)
}

// outputFormat resolves the --output flag against the actual stdout writer.
func outputFormat(cmd *cobra.Command) (output.Format, error) {
	flag, _ := cmd.Flags().GetString("output")
	return output.Resolve(flag, cmd.OutOrStdout())
}

// httpError converts a non-2xx HTTP response into a user-readable error.
// Returns nil for 2xx.
func httpError(resp *http.Response, body []byte) error {
	if resp == nil {
		return nil
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	switch resp.StatusCode {
	case 401:
		return fmt.Errorf("401 unauthorized — run `clue auth login` or check your CLUE_API_USER / CLUE_API_PASS env vars")
	case 403:
		return fmt.Errorf("403 forbidden — your API account lacks access to this endpoint; contact your CLUE account team")
	case 404:
		return fmt.Errorf("404 not found — check the resource ID")
	case 429:
		ra := resp.Header.Get("Retry-After")
		if ra != "" {
			return fmt.Errorf("429 rate limited — retry after %ss", ra)
		}
		return fmt.Errorf("429 rate limited — slow down and retry")
	default:
		snippet := strings.TrimSpace(string(body))
		if len(snippet) > 200 {
			snippet = snippet[:200] + "…"
		}
		if snippet != "" {
			return fmt.Errorf("%s: %s", resp.Status, snippet)
		}
		return fmt.Errorf("%s", resp.Status)
	}
}

// renderEnvelope handles the standard CLUE response envelope of
// { success, message, data: [...], total } for list operations.
// `cols` specifies the curated column set for table/CSV. Each entry maps
// header → JSON key in the data item. When cols is nil and the format is
// table/csv, returns an error suggesting --output json.
func renderEnvelope(cmd *cobra.Command, body []byte, cols []Column) error {
	fmt0, err := outputFormat(cmd)
	if err != nil {
		return err
	}
	switch fmt0 {
	case output.FormatJSON:
		return prettyJSON(cmd.OutOrStdout(), body)
	case output.FormatNDJSON:
		return ndjsonFromEnvelope(cmd.OutOrStdout(), body)
	case output.FormatTable, output.FormatCSV:
		if cols == nil {
			return fmt.Errorf("table/csv output not curated for this command — use --output json or ndjson")
		}
		set, err := setFromEnvelope(body, cols)
		if err != nil {
			return err
		}
		if fmt0 == output.FormatTable {
			return output.WriteTable(cmd.OutOrStdout(), set)
		}
		return output.WriteCSV(cmd.OutOrStdout(), set)
	}
	return fmt.Errorf("unhandled output format %q", fmt0)
}

// Column is one curated output column: a header to print and a JSON pointer-ish
// key into the data item. Nested keys use dot notation (e.g. "owner.name").
type Column struct {
	Header string
	Key    string
}

// dotted reads a value from a map using dot-separated keys.
func dotted(m map[string]any, key string) any {
	parts := strings.Split(key, ".")
	var cur any = m
	for _, p := range parts {
		mm, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = mm[p]
	}
	return cur
}

// stringify formats a JSON value as a single-line string for table/csv cells.
func stringify(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		// Render integers without trailing .000000.
		if x == float64(int64(x)) {
			return fmt.Sprintf("%d", int64(x))
		}
		return fmt.Sprintf("%g", x)
	case bool:
		if x {
			return "true"
		}
		return "false"
	default:
		b, _ := json.Marshal(x)
		return string(b)
	}
}

func setFromEnvelope(body []byte, cols []Column) (output.Set, error) {
	var env struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		// Some endpoints return a top-level array. Try that.
		var arr []map[string]any
		if err2 := json.Unmarshal(body, &arr); err2 != nil {
			return output.Set{}, fmt.Errorf("unexpected response shape: %w", err)
		}
		env.Data = arr
	}
	headers := make([]string, len(cols))
	for i, c := range cols {
		headers[i] = c.Header
	}
	rows := make([]output.Row, 0, len(env.Data))
	for _, item := range env.Data {
		cells := make([]string, len(cols))
		for i, c := range cols {
			cells[i] = stringify(dotted(item, c.Key))
		}
		rows = append(rows, output.Row{Cells: cells})
	}
	return output.Set{Headers: headers, Rows: rows}, nil
}

func prettyJSON(w io.Writer, body []byte) error {
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		_, werr := w.Write(body)
		return werr
	}
	return output.WriteJSON(w, v)
}

func ndjsonFromEnvelope(w io.Writer, body []byte) error {
	var env struct {
		Data []any `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err == nil && env.Data != nil {
		return output.WriteNDJSON(w, env.Data)
	}
	// Fall back: try top-level array.
	var arr []any
	if err := json.Unmarshal(body, &arr); err == nil {
		return output.WriteNDJSON(w, arr)
	}
	// Single object: write one line.
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	return enc.Encode(v)
}

// ctxCancel returns a context derived from cmd.Context(). Placeholder for
// future signal handling.
func ctxCancel(cmd *cobra.Command) (context.Context, context.CancelFunc) {
	return context.WithCancel(cmd.Context())
}
