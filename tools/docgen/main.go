// docgen emits a single Markdown file documenting every CLI command.
// Run with `make docs` — the output is committed to docs/cli-reference.md
// so it's discoverable on GitHub without cloning.
package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/getclue/clue-cli/internal/cli"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func main() {
	root := cli.NewRootCmd()
	out := os.Stdout
	if len(os.Args) > 1 {
		f, err := os.Create(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		out = f
	}
	fmt.Fprintln(out, "# `clue` CLI reference")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Auto-generated from the cobra command tree by `tools/docgen`. Do not edit by hand — run `make docs` to regenerate.")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "## Global flags")
	fmt.Fprintln(out)
	root.PersistentFlags().VisitAll(func(f *pflag.Flag) {
		fmt.Fprintf(out, "- `--%s` (%s): %s", f.Name, f.Value.Type(), f.Usage)
		if f.DefValue != "" && f.DefValue != "false" {
			fmt.Fprintf(out, " — default `%s`", f.DefValue)
		}
		fmt.Fprintln(out)
	})
	fmt.Fprintln(out)
	fmt.Fprintln(out, "## Commands")
	fmt.Fprintln(out)
	walk(out, root, nil)
}

func walk(out io.Writer, cmd *cobra.Command, path []string) {
	if cmd.Hidden {
		return
	}
	cur := path
	if cmd != cmd.Root() {
		cur = append(append([]string{}, path...), cmd.Name())
		printCmd(out, cmd, cur)
	}
	subs := make([]*cobra.Command, 0, len(cmd.Commands()))
	for _, s := range cmd.Commands() {
		if s.Hidden || s.Name() == "help" || s.Name() == "completion" {
			continue
		}
		subs = append(subs, s)
	}
	sort.Slice(subs, func(i, j int) bool { return subs[i].Name() < subs[j].Name() })
	for _, s := range subs {
		walk(out, s, cur)
	}
}

func printCmd(out io.Writer, cmd *cobra.Command, path []string) {
	level := len(path) + 2
	if level > 6 {
		level = 6
	}
	header := strings.Repeat("#", level)
	full := "clue " + strings.Join(path, " ")
	fmt.Fprintf(out, "%s `%s`\n\n", header, full)
	if cmd.Short != "" {
		fmt.Fprintln(out, cmd.Short)
		fmt.Fprintln(out)
	}
	if cmd.Long != "" && cmd.Long != cmd.Short {
		fmt.Fprintln(out, cmd.Long)
		fmt.Fprintln(out)
	}
	if cmd.Runnable() && !cmd.HasSubCommands() {
		fmt.Fprintf(out, "```\n%s\n```\n\n", cmd.UseLine())
		hasLocal := false
		cmd.LocalFlags().VisitAll(func(f *pflag.Flag) { hasLocal = true })
		if hasLocal {
			fmt.Fprintln(out, "Flags:")
			fmt.Fprintln(out)
			cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
				fmt.Fprintf(out, "- `--%s` (%s): %s", f.Name, f.Value.Type(), f.Usage)
				if f.DefValue != "" && f.DefValue != "false" && f.DefValue != "0" {
					fmt.Fprintf(out, " — default `%s`", f.DefValue)
				}
				fmt.Fprintln(out)
			})
			fmt.Fprintln(out)
		}
	}
}
