// Package mcp exposes every leaf cobra command as an MCP tool over stdio.
package mcp

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/getclue/clue-cli/internal/buildinfo"
	"github.com/getclue/clue-cli/internal/cli"
	mcppkg "github.com/mark3labs/mcp-go/mcp"
	mcpsrv "github.com/mark3labs/mcp-go/server"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Serve runs the MCP server over stdio until the client disconnects.
// One MCP tool is registered for each leaf command in the CLI tree. Tool
// names are dot-joined paths (e.g. "assets.list", "workorders.parts"). Each
// tool's input schema is derived from the cobra command's flags and positional
// argument placeholders. Tool output is always the JSON response body of the
// underlying API call.
func Serve() error {
	s := mcpsrv.NewMCPServer(
		"clue",
		buildinfo.Version,
		mcpsrv.WithToolCapabilities(true),
	)
	root := cli.NewRootCmd()
	registerTree(s, root, nil)
	return mcpsrv.ServeStdio(s)
}

func registerTree(s *mcpsrv.MCPServer, cmd *cobra.Command, path []string) {
	if cmd.Hidden {
		return
	}
	// Leaf with a RunE → register as a tool.
	if cmd.Runnable() && !cmd.HasSubCommands() {
		if len(path) > 0 {
			registerLeaf(s, cmd, path)
		}
		return
	}
	for _, sub := range cmd.Commands() {
		if sub.Hidden || sub.Name() == "help" || sub.Name() == "completion" {
			continue
		}
		// Skip auth + mcp + version themselves — those are operator concerns,
		// not API operations. The model should never need them.
		if len(path) == 0 {
			switch sub.Name() {
			case "auth", "mcp", "version":
				continue
			}
		}
		next := append(append([]string{}, path...), sub.Name())
		registerTree(s, sub, next)
	}
}

func registerLeaf(s *mcpsrv.MCPServer, cmd *cobra.Command, path []string) {
	name := strings.Join(path, ".")

	// Annotation heuristics: any command that requires --confirm is a write
	// (POST or PATCH), so it's destructive and not read-only. Everything else
	// is a GET — read-only, idempotent. All tools touch the external CLUE API,
	// so openWorld is true for everything.
	isWrite := cmd.Flag("confirm") != nil
	readOnly := !isWrite
	destructive := isWrite
	idempotent := !isWrite

	opts := []mcppkg.ToolOption{
		mcppkg.WithDescription(toolDescription(cmd)),
		mcppkg.WithReadOnlyHintAnnotation(readOnly),
		mcppkg.WithDestructiveHintAnnotation(destructive),
		mcppkg.WithIdempotentHintAnnotation(idempotent),
		mcppkg.WithOpenWorldHintAnnotation(true),
	}

	// Positional placeholders parsed from cobra.Command.Use.
	positionals := parsePositionals(cmd.Use)
	for _, p := range positionals {
		desc := fmt.Sprintf("Positional argument: %s", p.name)
		if p.required {
			opts = append(opts, mcppkg.WithString(p.name, mcppkg.Description(desc), mcppkg.Required()))
		} else {
			opts = append(opts, mcppkg.WithString(p.name, mcppkg.Description(desc)))
		}
	}

	// Local flags become named parameters.
	cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
		if isMCPSkippedFlag(f.Name) {
			return
		}
		opts = append(opts, toolOptionFromFlag(f))
	})

	// Cross-cutting overrides we want the model to be able to pass.
	opts = append(opts,
		mcppkg.WithString("profile", mcppkg.Description("Override credentials profile (default: default)")),
		mcppkg.WithString("base-url", mcppkg.Description("Override API base URL")),
	)

	tool := mcppkg.NewTool(name, opts...)
	s.AddTool(tool, makeHandler(path, positionals))
}

func toolDescription(cmd *cobra.Command) string {
	if cmd.Long != "" {
		return cmd.Long
	}
	return cmd.Short
}

func toolOptionFromFlag(f *pflag.Flag) mcppkg.ToolOption {
	desc := f.Usage
	switch f.Value.Type() {
	case "bool":
		return mcppkg.WithBoolean(f.Name, mcppkg.Description(desc))
	case "int", "int32", "int64", "uint", "uint32", "uint64":
		return mcppkg.WithNumber(f.Name, mcppkg.Description(desc))
	case "float32", "float64":
		return mcppkg.WithNumber(f.Name, mcppkg.Description(desc))
	default:
		return mcppkg.WithString(f.Name, mcppkg.Description(desc))
	}
}

// isMCPSkippedFlag returns true for flags the MCP layer manages itself.
func isMCPSkippedFlag(name string) bool {
	switch name {
	case "output", "verbose", "help":
		return true
	}
	return false
}

type positional struct {
	name     string
	required bool
}

func parsePositionals(use string) []positional {
	fields := strings.Fields(use)
	var out []positional
	for _, p := range fields[1:] {
		switch {
		case strings.HasPrefix(p, "<") && strings.HasSuffix(p, ">"):
			out = append(out, positional{name: strings.Trim(p, "<>"), required: true})
		case strings.HasPrefix(p, "[") && strings.HasSuffix(p, "]"):
			out = append(out, positional{name: strings.Trim(p, "[]"), required: false})
		default:
			// Skip --flag-style placeholders in Use strings.
		}
	}
	return out
}

func makeHandler(path []string, positionals []positional) mcpsrv.ToolHandlerFunc {
	return func(ctx context.Context, req mcppkg.CallToolRequest) (*mcppkg.CallToolResult, error) {
		args := append([]string{}, path...)
		input := req.GetArguments()

		// Positional args first, in declared order.
		for _, p := range positionals {
			if v, ok := input[p.name]; ok && v != nil {
				args = append(args, fmt.Sprint(v))
			}
		}

		// Then flag values, in whatever order — cobra parses by name.
		for k, v := range input {
			if v == nil {
				continue
			}
			if isPositionalName(k, positionals) {
				continue
			}
			// Booleans get `--flag` or `--flag=false` form.
			switch typed := v.(type) {
			case bool:
				if typed {
					args = append(args, "--"+k)
				} else {
					args = append(args, "--"+k+"=false")
				}
			default:
				args = append(args, "--"+k, fmt.Sprint(v))
			}
		}

		// Force JSON output; the model wants structured data.
		args = append(args, "--output", "json")

		// Build a fresh cobra tree per call for isolation.
		root := cli.NewRootCmd()
		var stdout, stderr bytes.Buffer
		root.SetOut(&stdout)
		root.SetErr(&stderr)
		root.SetArgs(args)

		if err := root.ExecuteContext(ctx); err != nil {
			msg := strings.TrimSpace(stderr.String())
			if msg == "" {
				msg = err.Error()
			}
			return mcppkg.NewToolResultError(msg), nil
		}
		return mcppkg.NewToolResultText(stdout.String()), nil
	}
}

func isPositionalName(name string, ps []positional) bool {
	for _, p := range ps {
		if p.name == name {
			return true
		}
	}
	return false
}
