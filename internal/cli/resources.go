package cli

import (
	"encoding/json"
	"fmt"

	"github.com/clue-cli/cli/internal/output"
	"github.com/clue-cli/cli/pkg/cluesdk"
	"github.com/spf13/cobra"
)

// This file holds the additional list-style resources: projects, work-orders,
// inspections. They share the same command shape — paginated list + curated
// columns. Adding a new one is mechanical: add the cobra subcommand, the
// curated column set, and a render function that pulls the right page type.

// ---------- projects ----------

func newProjectsCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "projects", Short: "Project / job operations"}
	cmd.AddCommand(newProjectsListCmd())
	return cmd
}

var projectsListColumns = []output.Column{
	{Header: "id", Key: "id"},
	{Header: "name", Key: "name"},
	{Header: "code", Key: "code"},
	{Header: "type", Key: "type"},
	{Header: "status", Key: "status"},
	{Header: "city", Key: "city"},
	{Header: "state", Key: "state"},
	{Header: "country", Key: "country"},
	{Header: "latitude", Key: "latitude"},
	{Header: "longitude", Key: "longitude"},
	{Header: "subOrganizationId", Key: "subOrganizationId"},
	{Header: "hasGeofence", Key: "hasGeofence"},
	{Header: "lastUpdatedUtc", Key: "lastUpdatedUtc"},
}

func newProjectsListCmd() *cobra.Command {
	var page, pageSize int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List projects in your organization",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := newClient(cmd)
			if err != nil {
				return err
			}
			res, err := c.ListProjects(cmd.Context(), cluesdk.ListParams{Page: page, PageSize: pageSize})
			if err != nil {
				return err
			}
			return renderPage(cmd, projectsListColumns, projectRows(res.Projects), res.Pagination, res)
		},
	}
	cmd.Flags().IntVar(&page, "page", 0, "1-based page number (default: 1)")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page (default: 100, max: 1000)")
	return cmd
}

// ---------- work-orders ----------

func newWorkOrdersCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "work-orders", Aliases: []string{"workorders", "wo"}, Short: "Work order operations"}
	cmd.AddCommand(newWorkOrdersListCmd())
	return cmd
}

var workOrdersListColumns = []output.Column{
	{Header: "id", Key: "id"},
	{Header: "title", Key: "title"},
	{Header: "status", Key: "status"},
	{Header: "priority", Key: "priority"},
	{Header: "type", Key: "type"},
	{Header: "assetId", Key: "assetId"},
	{Header: "assetName", Key: "assetName"},
	{Header: "projectId", Key: "projectId"},
	{Header: "projectName", Key: "projectName"},
	{Header: "assigneeName", Key: "assigneeName"},
	{Header: "createdAtUtc", Key: "createdAtUtc"},
	{Header: "scheduledStartUtc", Key: "scheduledStartUtc"},
	{Header: "scheduledEndUtc", Key: "scheduledEndUtc"},
}

func newWorkOrdersListCmd() *cobra.Command {
	var page, pageSize int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List work orders in your organization",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := newClient(cmd)
			if err != nil {
				return err
			}
			res, err := c.ListWorkOrders(cmd.Context(), cluesdk.ListParams{Page: page, PageSize: pageSize})
			if err != nil {
				return err
			}
			return renderPage(cmd, workOrdersListColumns, workOrderRows(res.WorkOrders), res.Pagination, res)
		},
	}
	cmd.Flags().IntVar(&page, "page", 0, "1-based page number")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page")
	return cmd
}

// ---------- inspections ----------

func newInspectionsCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "inspections", Short: "Inspection report operations"}
	cmd.AddCommand(newInspectionsListCmd())
	return cmd
}

var inspectionsListColumns = []output.Column{
	{Header: "id", Key: "id"},
	{Header: "templateName", Key: "templateName"},
	{Header: "assetId", Key: "assetId"},
	{Header: "assetName", Key: "assetName"},
	{Header: "submittedByName", Key: "submittedByName"},
	{Header: "passed", Key: "passed"},
	{Header: "issueCount", Key: "issueCount"},
	{Header: "submittedAtUtc", Key: "submittedAtUtc"},
}

func newInspectionsListCmd() *cobra.Command {
	var page, pageSize int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List submitted inspection reports",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := newClient(cmd)
			if err != nil {
				return err
			}
			res, err := c.ListInspections(cmd.Context(), cluesdk.ListParams{Page: page, PageSize: pageSize})
			if err != nil {
				return err
			}
			return renderPage(cmd, inspectionsListColumns, inspectionRows(res.Inspections), res.Pagination, res)
		},
	}
	cmd.Flags().IntVar(&page, "page", 0, "1-based page number")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page")
	return cmd
}

// ---------- shared render path ----------

// renderPage shows the column-projected output for a list of any typed rows.
// `pageObj` is the full SDK page struct — used for json/ndjson dumps. `rows`
// is the typed slice marshaled back to json so we can column-project.
func renderPage(cmd *cobra.Command, cols []output.Column, rows [][]byte, pg cluesdk.Pagination, pageObj any) error {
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
		return enc.Encode(pageObj)
	case output.FormatNDJSON:
		anys := make([]any, len(rows))
		for i, r := range rows {
			var v any
			_ = json.Unmarshal(r, &v)
			anys[i] = v
		}
		return output.WriteNDJSON(w, anys)
	case output.FormatTable, output.FormatCSV:
		set := output.Set{Headers: columnHeaders(cols)}
		for _, r := range rows {
			set.Rows = append(set.Rows, output.Row{Cells: cellsFromJSON(r, cols)})
		}
		if format == output.FormatTable {
			if err := output.WriteTable(w, set); err != nil {
				return err
			}
			fmt.Fprintf(w, "\n%d of %d (page %d, %d/page)\n",
				len(rows), pg.Total, pg.Page, pg.PageSize)
			return nil
		}
		return output.WriteCSV(w, set)
	}
	return fmt.Errorf("unhandled output format %q", format)
}

// helpers: typed slice → []json.RawMessage-style byte slice for renderPage.

func projectRows(in []cluesdk.Project) [][]byte {
	out := make([][]byte, len(in))
	for i, v := range in {
		out[i], _ = json.Marshal(v)
	}
	return out
}
func workOrderRows(in []cluesdk.WorkOrder) [][]byte {
	out := make([][]byte, len(in))
	for i, v := range in {
		out[i], _ = json.Marshal(v)
	}
	return out
}
func inspectionRows(in []cluesdk.Inspection) [][]byte {
	out := make([][]byte, len(in))
	for i, v := range in {
		out[i], _ = json.Marshal(v)
	}
	return out
}
