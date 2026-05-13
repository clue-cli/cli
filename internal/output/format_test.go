package output

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
)

func TestResolveExplicit(t *testing.T) {
	var buf bytes.Buffer
	for _, in := range []string{"table", "json", "ndjson", "csv"} {
		got, err := Resolve(in, &buf)
		if err != nil {
			t.Errorf("Resolve(%q) err: %v", in, err)
		}
		if string(got) != in {
			t.Errorf("Resolve(%q) = %q, want %q", in, got, in)
		}
	}
}

func TestResolveInvalid(t *testing.T) {
	var buf bytes.Buffer
	if _, err := Resolve("yaml", &buf); err == nil {
		t.Errorf("Resolve(\"yaml\") should error")
	}
}

func TestResolveDefaultsToNDJSONForNonTTY(t *testing.T) {
	var buf bytes.Buffer
	got, err := Resolve("", &buf)
	if err != nil {
		t.Fatal(err)
	}
	if got != FormatNDJSON {
		t.Errorf("got %q, want %q for non-TTY writer", got, FormatNDJSON)
	}
}

func TestWriteCSV(t *testing.T) {
	var buf bytes.Buffer
	set := Set{
		Headers: []string{"id", "name", "score"},
		Rows: []Row{
			{Cells: []string{"1", "Asphalt Plant", "0.91"}},
			{Cells: []string{"2", "Excavator, model 5", "0.77"}}, // embedded comma must be quoted
		},
	}
	if err := WriteCSV(&buf, set); err != nil {
		t.Fatal(err)
	}
	// Round-trip via the stdlib csv reader to verify shape.
	r := csv.NewReader(&buf)
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatalf("csv parse failed: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("got %d rows, want 3", len(rows))
	}
	if rows[2][1] != "Excavator, model 5" {
		t.Errorf("embedded comma not preserved: %v", rows[2])
	}
}

func TestWriteNDJSON(t *testing.T) {
	var buf bytes.Buffer
	items := []any{
		map[string]any{"id": 1, "name": "a"},
		map[string]any{"id": 2, "name": "b"},
	}
	if err := WriteNDJSON(&buf, items); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2 (one JSON value per line)", len(lines))
	}
	if !strings.Contains(lines[0], `"id":1`) || !strings.Contains(lines[1], `"name":"b"`) {
		t.Errorf("unexpected content: %q", buf.String())
	}
}

func TestWriteTable(t *testing.T) {
	var buf bytes.Buffer
	set := Set{
		Headers: []string{"a", "bbb"},
		Rows: []Row{
			{Cells: []string{"1", "x"}},
			{Cells: []string{"22", "yyyy"}},
		},
	}
	if err := WriteTable(&buf, set); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	// Header line, separator, two rows = 4 lines.
	if strings.Count(out, "\n") < 4 {
		t.Errorf("table too short: %q", out)
	}
	// "bbb" header should be at least 4 chars wide (because "yyyy" is wider).
	if !strings.Contains(out, "yyyy") {
		t.Errorf("widest cell missing: %q", out)
	}
}
