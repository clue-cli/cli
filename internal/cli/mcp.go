package cli

import (
	"errors"

	"github.com/spf13/cobra"
)

func newMcpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Run as an MCP server over stdio (for Claude Code, Claude Desktop, etc.)",
		Long: `Starts a Model Context Protocol server speaking over stdio. Every CLUE
API operation is exposed as an MCP tool.

Add to Claude Code with: claude mcp add clue -- clue mcp

Credentials are read from your OS keychain by default; set CLUE_API_USER and
CLUE_API_PASS env vars to override (recommended for portable MCP configs).`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return errors.New("not yet implemented (planned for M3)")
		},
	}
}
