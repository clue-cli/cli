package main

import (
	"fmt"
	"os"

	"github.com/getclue/clue-cli/internal/cli"
	"github.com/getclue/clue-cli/internal/mcp"
)

func main() {
	// Wire the MCP server into the CLI tree at startup. Done here (not in
	// internal/cli) to avoid an import cycle between cli ↔ mcp.
	cli.SetMcpServeFn(mcp.Serve)

	if err := cli.NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
