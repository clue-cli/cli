package cli

import "errors"

var errMcpUnavailable = errors.New("MCP server not wired in this build (internal error)")
