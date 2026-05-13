package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/getclue/clue-cli/internal/apiclient"
	"github.com/spf13/cobra"
)

func newAssetsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "assets",
		Short: "Work with equipment / asset records",
	}
	cmd.AddCommand(newAssetsListCmd())
	cmd.AddCommand(newAssetsGetPropertiesCmd())
	cmd.AddCommand(newAssetsPMHistoryCmd())
	cmd.AddCommand(newAssetsBulkPMHistoryCmd())
	cmd.AddCommand(newAssetsFuelReportCmd())
	cmd.AddCommand(newAssetsUpdateCmd())
	cmd.AddCommand(newAssetsCreateCmd())
	return cmd
}

var assetsListColumns = []Column{
	{"idEquipment", "idEquipment"},
	{"name", "name"},
	{"serialNumber", "serialNumber"},
	{"make", "make"},
	{"model", "model"},
	{"year", "year"},
	{"assetType", "assetType"},
	{"hourMeter", "hourMeter"},
	{"hourMeterUTC", "hourMeterUTC"},
	{"odometer", "odometer"},
	{"odometerUOM", "odometerUOM"},
	{"lastSeenLat", "lastSeenLat"},
	{"lastSeenLong", "lastSeenLong"},
	{"lastSeenUTC", "lastSeenUTC"},
	{"idProject", "idProject"},
	{"ownership", "ownership"},
	{"operationalStatus", "operationalStatus"},
}

func newAssetsListCmd() *cobra.Command {
	var idEquipment, startUTC, endUTC string
	var pageNumber, pageSize int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List equipment / assets",
		Long: `Lists assets from /assets. Output columns are curated for spreadsheet
import in --output csv mode. Use --output json for the full response with
all available fields.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			params := &apiclient.GetAssetsParams{}
			if idEquipment != "" {
				params.IdEquipment = &idEquipment
			}
			if startUTC != "" {
				params.StartTimeUtc = &startUTC
			}
			if endUTC != "" {
				params.EndTimeUtc = &endUTC
			}
			if pageNumber > 0 {
				params.PageNumber = &pageNumber
			}
			if pageSize > 0 {
				params.PageSize = &pageSize
			}
			resp, err := c.GetAssetsWithResponse(cmd.Context(), params)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, assetsListColumns)
		},
	}
	cmd.Flags().StringVar(&idEquipment, "id", "", "Comma-separated list of equipment IDs to filter on")
	cmd.Flags().StringVar(&startUTC, "start-time-utc", "", "Only assets updated at or after this UTC timestamp")
	cmd.Flags().StringVar(&endUTC, "end-time-utc", "", "Only assets updated at or before this UTC timestamp")
	cmd.Flags().IntVar(&pageNumber, "page", 0, "Page number (default 1)")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page (default 100, max 1000)")
	return cmd
}

func newAssetsGetPropertiesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "properties <idEquipment>",
		Short: "Show equipment-properties for a single asset",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseInt(args[0], "idEquipment")
			if err != nil {
				return err
			}
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			resp, err := c.GetAssetsIdEquipmentPropertiesWithResponse(cmd.Context(), id)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, nil)
		},
	}
}

func newAssetsPMHistoryCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "pm-history <idEquipment>",
		Short: "PM items with status and reset history for a single asset",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseInt(args[0], "idEquipment")
			if err != nil {
				return err
			}
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			resp, err := c.GetAssetsIdEquipmentPmHistoryWithResponse(cmd.Context(), id)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, nil)
		},
	}
}

func newAssetsBulkPMHistoryCmd() *cobra.Command {
	var byStatus string
	var groupByAsset bool
	var pageNumber, pageSize int
	cmd := &cobra.Command{
		Use:   "bulk-pm-history",
		Short: "PM items across many assets at once",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			params := &apiclient.GetAssetsAssetPmHistoryParams{}
			if byStatus != "" {
				params.ByCurrentStatus = &byStatus
			}
			if groupByAsset {
				params.GroupByAsset = &groupByAsset
			}
			if pageNumber > 0 {
				params.PageNumber = &pageNumber
			}
			if pageSize > 0 {
				params.PageSize = &pageSize
			}
			resp, err := c.GetAssetsAssetPmHistoryWithResponse(cmd.Context(), params)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, nil)
		},
	}
	cmd.Flags().StringVar(&byStatus, "by-current-status", "", "Comma-separated statuses (OVERDUE, UPCOMING, GOOD_STANDING)")
	cmd.Flags().BoolVar(&groupByAsset, "group-by-asset", false, "Group response by equipment")
	cmd.Flags().IntVar(&pageNumber, "page", 0, "Page number")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page")
	return cmd
}

func newAssetsFuelReportCmd() *cobra.Command {
	var fromFile string
	cmd := &cobra.Command{
		Use:   "fuel-report --from-file FILE.json",
		Short: "Submit fuel reports for one or more assets",
		Long:  `Reads a JSON payload from --from-file (or - for stdin) and POSTs it to /assets/fuel_report. Requires --confirm.`,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			confirmed, _ := cmd.Flags().GetBool("confirm")
			if !confirmed {
				return fmt.Errorf("--confirm required: this is a write operation that creates fuel report records")
			}
			body, err := readJSONFile(fromFile)
			if err != nil {
				return err
			}
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			resp, err := c.PostAssetsFuelReportWithBodyWithResponse(cmd.Context(), "application/json", body)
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

func newAssetsUpdateCmd() *cobra.Command {
	var fromFile string
	cmd := &cobra.Command{
		Use:   "update <idEquipment> --from-file FILE.json",
		Short: "Update fields on a single asset (PATCH)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			confirmed, _ := cmd.Flags().GetBool("confirm")
			if !confirmed {
				return fmt.Errorf("--confirm required: this is a write operation")
			}
			id, err := parseInt(args[0], "idEquipment")
			if err != nil {
				return err
			}
			body, err := readJSONFile(fromFile)
			if err != nil {
				return err
			}
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			resp, err := c.PatchAssetsIdEquipmentWithBodyWithResponse(cmd.Context(), id, "application/json", body)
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

func newAssetsCreateCmd() *cobra.Command {
	var fromFile string
	cmd := &cobra.Command{
		Use:   "create --from-file FILE.json",
		Short: "Create a new asset (POST)",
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
			resp, err := c.PostAssetsWithBodyWithResponse(cmd.Context(), "application/json", body)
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

func readJSONFile(path string) (*os.File, error) {
	if path == "-" {
		return os.Stdin, nil
	}
	return os.Open(path)
}

func parseInt(s, name string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: must be an integer", name, s)
	}
	_ = json.Marshal // keep import
	return n, nil
}
