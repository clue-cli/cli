package cli

import (
	"github.com/clue-cli/cli/internal/buildinfo"
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clue",
		Short: "Official CLI and MCP server for the CLUE public API",
		Long: `clue is the official command-line interface and Model Context Protocol (MCP)
server for the CLUE public API (https://public.getclue.com/v1).

Use it as a CLI to query and mutate CLUE data from your terminal, or run
"clue mcp" to expose every endpoint as a structured tool inside Claude Code,
Claude Desktop, or any other MCP-aware client.`,
		Version:       buildinfo.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	// Use the same line format as `clue version` for --version output.
	cmd.SetVersionTemplate("clue {{.Version}}\n")

	cmd.PersistentFlags().StringP("output", "o", "", "Output format: table | json | ndjson | csv (default: table on TTY, ndjson when piped)")
	cmd.PersistentFlags().String("profile", "default", "Credentials profile in the keychain")
	cmd.PersistentFlags().String("base-url", "", "Override API base URL (default: https://public.getclue.com/v1)")
	cmd.PersistentFlags().BoolP("verbose", "v", false, "Verbose request/response logging to stderr")

	cmd.AddCommand(newStartCmd())
	cmd.AddCommand(newVersionCmd())
	cmd.AddCommand(newAuthCmd())
	cmd.AddCommand(newMcpCmd())
	cmd.AddCommand(newAssetsCmd())
	cmd.AddCommand(newDailyCalculationsCmd())
	cmd.AddCommand(newProjectsCmd())
	cmd.AddCommand(newFleetCmd())
	cmd.AddCommand(newTimecardsCmd())
	cmd.AddCommand(newUsersCmd())
	cmd.AddCommand(newInspectionsCmd())
	cmd.AddCommand(newDispatchRequestsCmd())
	cmd.AddCommand(newFaultCodesCmd())
	cmd.AddCommand(newVendorsCmd())
	cmd.AddCommand(newRentalContractsCmd())
	cmd.AddCommand(newWorkOrdersCmd())
	cmd.AddCommand(newPartOrdersCmd())
	return cmd
}
