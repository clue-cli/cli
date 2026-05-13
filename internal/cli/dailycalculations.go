package cli

import (
	"strconv"

	"github.com/getclue/clue-cli/internal/apiclient"
	"github.com/spf13/cobra"
)

var dailyCalcColumns = []Column{
	{"date", "date"},
	{"idEquipment", "idEquipment"},
	{"assetName", "assetName"},
	{"idProject", "idProject"},
	{"multiDays", "multiDays"},
	{"operatingHours", "operatingHours"},
	{"idleHours", "idleHours"},
	{"idleRate", "idleRate"},
	{"utilizationRate", "utilizationRate"},
	{"engineHoursAtStart", "engineHoursAtStart"},
	{"engineHoursAtEnd", "engineHoursAtEnd"},
	{"odometerAtStart", "odometerAtStart"},
	{"odometerAtEnd", "odometerAtEnd"},
	{"odometerUnits", "odometerUnits"},
	{"fuelUsed", "fuelUsed"},
	{"fuelUsedUnits", "fuelUsedUnits"},
}

func newDailyCalculationsCmd() *cobra.Command {
	var idEquipment, startDate, endDate string
	var minOpHours float32
	var excludeMulti bool
	var pageNumber, pageSize int

	cmd := &cobra.Command{
		Use:   "daily-calculations",
		Short: "Per-asset per-day calculation records (operating hours, idle, fuel, project assignment)",
		Long: `Returns daily aggregated records for each asset: which project it was
assigned to, how many operating/idle hours it ran, fuel use, and meters.

This is the table you want for workflows like "attribute toll charges to jobs":
for each (idEquipment, date) you get the idProject the asset was working on.

Defaults: last 7 days, all assets. Max date range: 90 days per request.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			params := &apiclient.GetDailycalculationsParams{}
			if idEquipment != "" {
				params.IdEquipment = &idEquipment
			}
			if startDate != "" {
				params.StartDate = &startDate
			}
			if endDate != "" {
				params.EndDate = &endDate
			}
			if minOpHours > 0 {
				params.MinOperatingHours = &minOpHours
			}
			if excludeMulti {
				params.ExcludeMultiDays = &excludeMulti
			}
			if pageNumber > 0 {
				params.PageNumber = &pageNumber
			}
			if pageSize > 0 {
				params.PageSize = &pageSize
			}
			resp, err := c.GetDailycalculationsWithResponse(cmd.Context(), params)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, dailyCalcColumns)
		},
	}
	cmd.Flags().StringVar(&idEquipment, "id", "", "Comma-separated equipment IDs (e.g. 123,456)")
	cmd.Flags().StringVar(&startDate, "from", "", "Start date YYYY-MM-DD (default: 7 days ago)")
	cmd.Flags().StringVar(&endDate, "to", "", "End date YYYY-MM-DD (default: today)")
	cmd.Flags().Float32Var(&minOpHours, "min-operating-hours", 0, "Only records with at least this many operating hours")
	cmd.Flags().BoolVar(&excludeMulti, "exclude-multi-days", false, "Exclude multi-day records")
	cmd.Flags().IntVar(&pageNumber, "page", 0, "Page number")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page (max 1000)")

	// Override flag.Lookup pattern — cobra doesn't expose a typed int default
	// easily, but we want the help text to show "default 1" / "default 100":
	_ = strconv.Itoa
	return cmd
}
