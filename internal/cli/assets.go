package cli

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/clue-cli/cli/internal/output"
	"github.com/clue-cli/cli/pkg/cluesdk"
	"github.com/spf13/cobra"
)

func newAssetsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "assets",
		Short: "Equipment / asset operations",
	}
	cmd.AddCommand(newAssetsListCmd())
	return cmd
}

var assetsListColumns = []output.Column{
	{Header: "id", Key: "id"},
	{Header: "name", Key: "name"},
	{Header: "serialNumber", Key: "serialNumber"},
	{Header: "make", Key: "make"},
	{Header: "model", Key: "model"},
	{Header: "year", Key: "year"},
	{Header: "assetType", Key: "assetType"},
	{Header: "ownership", Key: "ownership"},
	{Header: "operationalStatus", Key: "operationalStatus"},
	{Header: "hourMeter", Key: "hourMeter"},
	{Header: "odometer", Key: "odometer"},
	{Header: "currentProjectId", Key: "currentProjectId"},
	{Header: "subOrganizationId", Key: "subOrganizationId"},
	{Header: "lastSeenLat", Key: "lastSeenLat"},
	{Header: "lastSeenLong", Key: "lastSeenLong"},
	{Header: "lastSeenUtc", Key: "lastSeenUtc"},
}

func newAssetsListCmd() *cobra.Command {
	var page, pageSize int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List assets in your organization (scoped by your role/permissions)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := newClient(cmd)
			if err != nil {
				return err
			}
			res, err := c.ListAssets(cmd.Context(), cluesdk.AssetsListParams{
				Page: page, PageSize: pageSize,
			})
			if err != nil {
				return err
			}
			return renderAssets(cmd, res)
		},
	}
	cmd.Flags().IntVar(&page, "page", 0, "1-based page number (default: 1)")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page (default: 100, max: 1000)")
	return cmd
}

func renderAssets(cmd *cobra.Command, page *cluesdk.AssetsPage) error {
	w := cmd.OutOrStdout()
	flag, _ := cmd.Flags().GetString("output")
	format, err := output.Resolve(flag, w)
	if err != nil {
		return err
	}

	switch format {
	case output.FormatJSON:
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(page)
	case output.FormatNDJSON:
		return output.WriteNDJSON(w, assetSliceAsAny(page.Assets))
	case output.FormatTable, output.FormatCSV:
		set := output.Set{Headers: columnHeaders(assetsListColumns)}
		for _, a := range page.Assets {
			row, _ := json.Marshal(a)
			set.Rows = append(set.Rows, output.Row{Cells: cellsFromJSON(row, assetsListColumns)})
		}
		if format == output.FormatTable {
			if err := output.WriteTable(w, set); err != nil {
				return err
			}
			fmt.Fprintf(w, "\n%d of %d (page %d, %d/page)\n",
				len(page.Assets), page.Pagination.Total, page.Pagination.Page, page.Pagination.PageSize)
			return nil
		}
		return output.WriteCSV(w, set)
	}
	return fmt.Errorf("unhandled output format %q", format)
}

// --- helpers shared by other resource renderers (kept here until we add more) ---

func columnHeaders(cols []output.Column) []string {
	h := make([]string, len(cols))
	for i, c := range cols {
		h[i] = c.Header
	}
	return h
}

// cellsFromJSON marshals a value to JSON then extracts the requested column
// keys with dot-notation. This lets us reuse the same column-projection logic
// across typed result types without reflection ceremony.
func cellsFromJSON(b []byte, cols []output.Column) []string {
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = output.Stringify(output.Dotted(m, c.Key))
	}
	return out
}

func assetSliceAsAny(in []cluesdk.Asset) []any {
	out := make([]any, len(in))
	for i, v := range in {
		out[i] = v
	}
	return out
}

// suppress unused-import warning when iterating quickly
var _ = time.Time{}
