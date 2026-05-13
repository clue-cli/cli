// Package output renders command results in table, JSON, NDJSON, or CSV form.
package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

type Format string

const (
	FormatTable  Format = "table"
	FormatJSON   Format = "json"
	FormatNDJSON Format = "ndjson"
	FormatCSV    Format = "csv"
)

// Resolve picks the output format given the --output flag value and whether
// stdout is attached to a terminal. Empty flag → table on TTY, ndjson otherwise.
func Resolve(flag string, w io.Writer) (Format, error) {
	if flag == "" {
		if f, ok := w.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
			return FormatTable, nil
		}
		return FormatNDJSON, nil
	}
	switch Format(flag) {
	case FormatTable, FormatJSON, FormatNDJSON, FormatCSV:
		return Format(flag), nil
	}
	return "", fmt.Errorf("invalid --output %q (want: table, json, ndjson, csv)", flag)
}

// Row is one record's columns in display order.
type Row struct {
	Cells []string
}

// Set is a table-shaped result: ordered headers + ordered rows.
// Use for table and CSV output. For JSON / NDJSON, use the typed payload directly.
type Set struct {
	Headers []string
	Rows    []Row
}

// WriteJSON pretty-prints v as a single JSON value.
func WriteJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// WriteNDJSON writes one JSON value per line. items can be nil (writes nothing),
// a slice (one line per element), or any other value (single line).
func WriteNDJSON(w io.Writer, items any) error {
	enc := json.NewEncoder(w)
	switch v := items.(type) {
	case nil:
		return nil
	case []any:
		for _, it := range v {
			if err := enc.Encode(it); err != nil {
				return err
			}
		}
		return nil
	default:
		// Best-effort: marshal to JSON, unmarshal as []any, recurse if it's an array.
		b, err := json.Marshal(items)
		if err != nil {
			return err
		}
		var arr []any
		if json.Unmarshal(b, &arr) == nil {
			for _, it := range arr {
				if err := enc.Encode(it); err != nil {
					return err
				}
			}
			return nil
		}
		return enc.Encode(items)
	}
}

// WriteCSV writes headers + rows as RFC-4180 CSV.
func WriteCSV(w io.Writer, set Set) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(set.Headers); err != nil {
		return err
	}
	for _, r := range set.Rows {
		if err := cw.Write(r.Cells); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// WriteTable renders a simple aligned text table. No external deps —
// keeps the binary small. For something fancier (colors, sortable columns),
// swap in jedib0t/go-pretty later.
func WriteTable(w io.Writer, set Set) error {
	widths := make([]int, len(set.Headers))
	for i, h := range set.Headers {
		widths[i] = len(h)
	}
	for _, r := range set.Rows {
		for i, c := range r.Cells {
			if i < len(widths) && len(c) > widths[i] {
				widths[i] = len(c)
			}
		}
	}
	writeRow := func(cells []string) error {
		for i, c := range cells {
			pad := ""
			if i < len(widths) {
				pad = strings.Repeat(" ", widths[i]-len(c))
			}
			sep := "  "
			if i == len(cells)-1 {
				sep = "\n"
			}
			if _, err := fmt.Fprint(w, c, pad, sep); err != nil {
				return err
			}
		}
		return nil
	}
	if err := writeRow(set.Headers); err != nil {
		return err
	}
	sep := make([]string, len(set.Headers))
	for i, h := range widths {
		_ = h
		sep[i] = strings.Repeat("-", widths[i])
	}
	if err := writeRow(sep); err != nil {
		return err
	}
	for _, r := range set.Rows {
		if err := writeRow(r.Cells); err != nil {
			return err
		}
	}
	return nil
}
