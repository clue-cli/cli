package cli

import (
	"fmt"

	"github.com/getclue/clue-cli/internal/apiclient"
	"github.com/spf13/cobra"
)

func newProjectsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "projects",
		Short: "Work with project / job records",
	}
	cmd.AddCommand(newProjectsListCmd())
	cmd.AddCommand(newProjectsSyncCmd())
	cmd.AddCommand(newPhaseProjectsCmd())
	return cmd
}

var projectsListColumns = []Column{
	{"idProject", "idProject"},
	{"name", "name"},
	{"code", "code"},
	{"type", "type"},
	{"class", "class"},
	{"status", "status"},
	{"city", "city"},
	{"state", "state"},
	{"country", "country"},
	{"latitude", "latitude"},
	{"longitude", "longitude"},
	{"subOrganization", "subOrganization"},
	{"hasGeofence", "hasGeofence"},
	{"lastUpdatedUTC", "lastUpdatedUTC"},
}

func newProjectsListCmd() *cobra.Command {
	var startUTC, endUTC string
	var pageNumber, pageSize int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List projects / jobs",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			start, err := parseTimePtr(startUTC)
			if err != nil {
				return err
			}
			end, err := parseTimePtr(endUTC)
			if err != nil {
				return err
			}
			params := &apiclient.GetProjectsParams{
				StartTimeUtc: start,
				EndTimeUtc:   end,
			}
			if pageNumber > 0 {
				params.PageNumber = &pageNumber
			}
			if pageSize > 0 {
				params.PageSize = &pageSize
			}
			resp, err := c.GetProjectsWithResponse(cmd.Context(), params)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, projectsListColumns)
		},
	}
	cmd.Flags().StringVar(&startUTC, "start-time-utc", "", "Only projects updated at or after this ISO 8601 timestamp")
	cmd.Flags().StringVar(&endUTC, "end-time-utc", "", "Only projects updated at or before this ISO 8601 timestamp")
	cmd.Flags().IntVar(&pageNumber, "page", 0, "Page number")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page")
	return cmd
}

func newProjectsSyncCmd() *cobra.Command {
	var fromFile string
	cmd := &cobra.Command{
		Use:   "sync --from-file FILE.json",
		Short: "Bulk-create or bulk-update projects (POST /projects)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			confirmed, _ := cmd.Flags().GetBool("confirm")
			if !confirmed {
				return fmt.Errorf("--confirm required: this is a write operation")
			}
			body, err := readJSONFile(fromFile)
			if err != nil {
				return err
			}
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			resp, err := c.PostProjectsWithBodyWithResponse(cmd.Context(), "application/json", body)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, nil)
		},
	}
	cmd.Flags().StringVar(&fromFile, "from-file", "", "Path to a JSON file (or - for stdin)")
	cmd.Flags().Bool("confirm", false, "Explicitly confirm the write")
	_ = cmd.MarkFlagRequired("from-file")
	return cmd
}

func newPhaseProjectsCmd() *cobra.Command {
	var fromFile string
	cmd := &cobra.Command{
		Use:   "by-phase --from-file FILE.json",
		Short: "Look up projects by phase codes (POST /phase_projects)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			body, err := readJSONFile(fromFile)
			if err != nil {
				return err
			}
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			resp, err := c.PostPhaseProjectsWithBodyWithResponse(cmd.Context(), "application/json", body)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, nil)
		},
	}
	cmd.Flags().StringVar(&fromFile, "from-file", "", "Path to a JSON file (or - for stdin)")
	_ = cmd.MarkFlagRequired("from-file")
	return cmd
}
