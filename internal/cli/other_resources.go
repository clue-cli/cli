package cli

import (
	"fmt"

	"github.com/getclue/clue-cli/internal/apiclient"
	"github.com/spf13/cobra"
)

// This file contains the remaining 11 resource groups as minimal commands.
// Each exposes the underlying endpoints with filter / pagination flags but
// emits JSON / NDJSON only — no curated table or CSV columns yet. Add curated
// Column sets per resource as the toll-style workflows demand them.

// ----- fleet -----

func newFleetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fleet",
		Short: "Legacy Fleet endpoints (consider `clue assets` for newer data)",
	}
	cmd.AddCommand(newFleetListCmd())
	cmd.AddCommand(newFleetPageCmd())
	cmd.AddCommand(newFleetSingleCmd())
	return cmd
}

func newFleetListCmd() *cobra.Command {
	var filter string
	var pageNumber, pageSize int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "GET /Fleet",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			params := &apiclient.GetFleetParams{}
			if filter != "" {
				params.Filter = &filter
			}
			if pageNumber > 0 {
				params.PageNumber = &pageNumber
			}
			if pageSize > 0 {
				params.PageSize = &pageSize
			}
			resp, err := c.GetFleetWithResponse(cmd.Context(), params)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, nil)
		},
	}
	cmd.Flags().StringVar(&filter, "filter", "", "Search term to filter equipment by alias")
	cmd.Flags().IntVar(&pageNumber, "page", 0, "Page number")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page (max 500)")
	return cmd
}

func newFleetPageCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "page <pageNumber>",
		Short: "GET /Fleet/page/{page_number}",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n, err := parseInt(args[0], "pageNumber")
			if err != nil {
				return err
			}
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			resp, err := c.GetFleetPagePageNumberWithResponse(cmd.Context(), n, nil)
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

func newFleetSingleCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "single <assetId>",
		Short: "GET /Fleet/single/{asset_id}",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			resp, err := c.GetFleetSingleAssetIdWithResponse(cmd.Context(), args[0])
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

// ----- timecards -----

func newTimecardsCmd() *cobra.Command {
	var idUser, idWO, status, startUTC, endUTC string
	var pageNumber, pageSize int
	cmd := &cobra.Command{
		Use:   "timecards",
		Short: "List timecards (GET /timecards)",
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
			params := &apiclient.GetTimecardsParams{
				StartTimeUtc: start,
				EndTimeUtc:   end,
			}
			if idUser != "" {
				params.IdUser = &idUser
			}
			if idWO != "" {
				params.IdWorkOrder = &idWO
			}
			if status != "" {
				params.Status = &status
			}
			if pageNumber > 0 {
				params.PageNumber = &pageNumber
			}
			if pageSize > 0 {
				params.PageSize = &pageSize
			}
			resp, err := c.GetTimecardsWithResponse(cmd.Context(), params)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, nil)
		},
	}
	cmd.Flags().StringVar(&idUser, "id-user", "", "Comma-separated user IDs")
	cmd.Flags().StringVar(&idWO, "id-work-order", "", "Comma-separated work order IDs")
	cmd.Flags().StringVar(&status, "status", "", "Comma-separated statuses (PENDING, APPROVED, …)")
	cmd.Flags().StringVar(&startUTC, "start-time-utc", "", "ISO 8601 lower bound")
	cmd.Flags().StringVar(&endUTC, "end-time-utc", "", "ISO 8601 upper bound")
	cmd.Flags().IntVar(&pageNumber, "page", 0, "Page number")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page")
	return cmd
}

// ----- users -----

func newUsersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "users",
		Short: "Work with user records",
	}
	cmd.AddCommand(newUsersListCmd())
	cmd.AddCommand(newUsersSyncCmd())
	return cmd
}

func newUsersListCmd() *cobra.Command {
	var pageNumber, pageSize int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "GET /users",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			params := &apiclient.GetUsersParams{}
			if pageNumber > 0 {
				params.PageNumber = &pageNumber
			}
			if pageSize > 0 {
				params.PageSize = &pageSize
			}
			resp, err := c.GetUsersWithResponse(cmd.Context(), params)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, nil)
		},
	}
	cmd.Flags().IntVar(&pageNumber, "page", 0, "Page number")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page (max 1000)")
	return cmd
}

func newUsersSyncCmd() *cobra.Command {
	var fromFile string
	cmd := &cobra.Command{
		Use:   "sync --from-file FILE.json",
		Short: "Bulk-create or update users (POST /users)",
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
			resp, err := c.PostUsersWithBodyWithResponse(cmd.Context(), "application/json", body)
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

// ----- inspections -----

func newInspectionsCmd() *cobra.Command {
	var idEquipment, startUTC, endUTC string
	var onlyOpen bool
	var pageNumber, pageSize int
	cmd := &cobra.Command{
		Use:   "inspections",
		Short: "List inspections (GET /inspections)",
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
			params := &apiclient.GetInspectionsParams{
				StartTimeUtc: start,
				EndTimeUtc:   end,
			}
			if idEquipment != "" {
				params.IdEquipment = &idEquipment
			}
			if onlyOpen {
				params.OnlyOpenIssues = &onlyOpen
			}
			if pageNumber > 0 {
				params.PageNumber = &pageNumber
			}
			if pageSize > 0 {
				params.PageSize = &pageSize
			}
			resp, err := c.GetInspectionsWithResponse(cmd.Context(), params)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, nil)
		},
	}
	cmd.Flags().StringVar(&idEquipment, "id", "", "Comma-separated equipment IDs")
	cmd.Flags().StringVar(&startUTC, "start-time-utc", "", "ISO 8601 lower bound")
	cmd.Flags().StringVar(&endUTC, "end-time-utc", "", "ISO 8601 upper bound")
	cmd.Flags().BoolVar(&onlyOpen, "only-open-issues", false, "Only inspections with open issues")
	cmd.Flags().IntVar(&pageNumber, "page", 0, "Page number")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page")
	return cmd
}

// ----- dispatch requests -----

func newDispatchRequestsCmd() *cobra.Command {
	var startUTC, endUTC, resourceType string
	var pageNumber, pageSize int
	cmd := &cobra.Command{
		Use:   "dispatch-requests",
		Short: "List dispatch requests (GET /dispatchrequests)",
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
			params := &apiclient.GetDispatchrequestsParams{
				StartTimeRequestUtc: start,
				EndTimeRequestUtc:   end,
			}
			if resourceType != "" {
				params.ResourceType = &resourceType
			}
			if pageNumber > 0 {
				params.PageNumber = &pageNumber
			}
			if pageSize > 0 {
				params.PageSize = &pageSize
			}
			resp, err := c.GetDispatchrequestsWithResponse(cmd.Context(), params)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, nil)
		},
	}
	cmd.Flags().StringVar(&startUTC, "start-time-request-utc", "", "ISO 8601 lower bound on request time")
	cmd.Flags().StringVar(&endUTC, "end-time-request-utc", "", "ISO 8601 upper bound on request time")
	cmd.Flags().StringVar(&resourceType, "resource-type", "", "asset | people | material_truck")
	cmd.Flags().IntVar(&pageNumber, "page", 0, "Page number")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page")
	return cmd
}

// ----- faultcodes -----

func newFaultCodesCmd() *cobra.Command {
	var idEquipment, startUTC, endUTC string
	var pageNumber, pageSize int
	cmd := &cobra.Command{
		Use:   "faultcodes",
		Short: "Fault codes grouped by equipment (GET /faultcodes)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			params := &apiclient.GetFaultcodesParams{}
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
			resp, err := c.GetFaultcodesWithResponse(cmd.Context(), params)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, nil)
		},
	}
	cmd.Flags().StringVar(&idEquipment, "id", "", "Comma-separated equipment IDs")
	cmd.Flags().StringVar(&startUTC, "start-time-utc", "", "ISO 8601 lower bound")
	cmd.Flags().StringVar(&endUTC, "end-time-utc", "", "ISO 8601 upper bound")
	cmd.Flags().IntVar(&pageNumber, "page", 0, "Page number")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page")
	return cmd
}

// ----- vendors -----

func newVendorsCmd() *cobra.Command {
	var pageNumber, pageSize int
	cmd := &cobra.Command{
		Use:   "vendors",
		Short: "List vendors (GET /vendors)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			params := &apiclient.GetVendorsParams{}
			if pageNumber > 0 {
				params.PageNumber = &pageNumber
			}
			if pageSize > 0 {
				params.PageSize = &pageSize
			}
			resp, err := c.GetVendorsWithResponse(cmd.Context(), params)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, nil)
		},
	}
	cmd.Flags().IntVar(&pageNumber, "page", 0, "Page number")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page")
	return cmd
}

// ----- rental contracts -----

func newRentalContractsCmd() *cobra.Command {
	var idContracts, startUTC, endUTC string
	var pageNumber, pageSize int
	cmd := &cobra.Command{
		Use:   "rental-contracts",
		Short: "Rental contracts + calculations (GET /rentalcontracts)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			params := &apiclient.GetRentalcontractsParams{}
			if idContracts != "" {
				params.IdRentalContracts = &idContracts
			}
			if startUTC != "" {
				params.StartTimeRequestUtc = &startUTC
			}
			if endUTC != "" {
				params.EndTimeRequestUtc = &endUTC
			}
			if pageNumber > 0 {
				params.PageNumber = &pageNumber
			}
			if pageSize > 0 {
				params.PageSize = &pageSize
			}
			resp, err := c.GetRentalcontractsWithResponse(cmd.Context(), params)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, nil)
		},
	}
	cmd.Flags().StringVar(&idContracts, "id", "", "Comma-separated rental contract IDs")
	cmd.Flags().StringVar(&startUTC, "start-time-request-utc", "", "ISO 8601 lower bound on contract request time")
	cmd.Flags().StringVar(&endUTC, "end-time-request-utc", "", "ISO 8601 upper bound on contract request time")
	cmd.Flags().IntVar(&pageNumber, "page", 0, "Page number")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page")
	return cmd
}

// ----- workorders -----

func newWorkOrdersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workorders",
		Short: "Work with work-order records",
	}
	cmd.AddCommand(newWorkOrdersListCmd())
	cmd.AddCommand(newWorkOrderPartsCmd())
	cmd.AddCommand(newWorkOrderInvoicesCmd())
	return cmd
}

func newWorkOrdersListCmd() *cobra.Command {
	var idEquipment, startUTC, endUTC string
	var pageNumber, pageSize int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "GET /workorders",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			params := &apiclient.GetWorkordersParams{}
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
			resp, err := c.GetWorkordersWithResponse(cmd.Context(), params)
			if err != nil {
				return err
			}
			if err := httpError(resp.HTTPResponse, resp.Body); err != nil {
				return err
			}
			return renderEnvelope(cmd, resp.Body, nil)
		},
	}
	cmd.Flags().StringVar(&idEquipment, "id", "", "Comma-separated equipment IDs")
	cmd.Flags().StringVar(&startUTC, "start-time-utc", "", "ISO 8601 lower bound")
	cmd.Flags().StringVar(&endUTC, "end-time-utc", "", "ISO 8601 upper bound")
	cmd.Flags().IntVar(&pageNumber, "page", 0, "Page number")
	cmd.Flags().IntVar(&pageSize, "page-size", 0, "Items per page (max 1000)")
	return cmd
}

func newWorkOrderPartsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "parts <idWo>",
		Short: "List part orders for a work order (GET /workorders/{id_wo}/parts)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseInt(args[0], "idWo")
			if err != nil {
				return err
			}
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			resp, err := c.GetWorkordersIdWoPartsWithResponse(cmd.Context(), id, nil)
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

func newWorkOrderInvoicesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "invoices <idWo>",
		Short: "List vendor invoices for a work order (GET /workorders/{id_wo}/invoices)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parseInt(args[0], "idWo")
			if err != nil {
				return err
			}
			c, err := clientFromFlags(cmd)
			if err != nil {
				return err
			}
			resp, err := c.GetWorkordersIdWoInvoicesWithResponse(cmd.Context(), id, nil)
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

// ----- part-orders -----

func newPartOrdersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "part-orders",
		Short: "Part-order operations",
	}
	cmd.AddCommand(newPartOrderUpdateCmd())
	return cmd
}

func newPartOrderUpdateCmd() *cobra.Command {
	var fromFile string
	cmd := &cobra.Command{
		Use:   "update <idPartOrder> --from-file FILE.json",
		Short: "Update part-order status (PATCH /partOrder/{id_part_order})",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			confirmed, _ := cmd.Flags().GetBool("confirm")
			if !confirmed {
				return fmt.Errorf("--confirm required: this is a write operation")
			}
			id, err := parseInt(args[0], "idPartOrder")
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
			resp, err := c.PatchPartOrderIdPartOrderWithBodyWithResponse(cmd.Context(), id, "application/json", body)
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
