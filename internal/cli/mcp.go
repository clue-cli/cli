package cli

import (
	"github.com/spf13/cobra"
)

// mcpServeFn is set by main() to avoid an import cycle
// (internal/mcp imports internal/cli to build the tool tree).
var mcpServeFn func() error

// SetMcpServeFn wires the MCP server entrypoint. Called once from main.
func SetMcpServeFn(fn func() error) { mcpServeFn = fn }

func newMcpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Run as an MCP server over stdio (for Claude Code, Claude Desktop, etc.)",
		Long: `Starts a Model Context Protocol server speaking over stdio. Every CLUE
API operation is exposed as a structured MCP tool that Claude can call directly.

Add to Claude Code with: claude mcp add clue -- clue mcp

Credentials are read from your OS keychain by default; set CLUE_API_USER and
CLUE_API_PASS env vars to override (recommended for portable MCP configs).`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if mcpServeFn == nil {
				cmd.SilenceUsage = true
				return errMcpUnavailable
			}
			return mcpServeFn()
		},
	}
}
