// Package cli is the cobra command tree for the clue binary.
package cli

import (
	"github.com/clue-cli/cli/internal/buildinfo"
	"github.com/clue-cli/cli/pkg/cluesdk"
	"github.com/spf13/cobra"
)

// NewRootCmd returns the top-level cobra command. main wires this and Execute()s.
func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clue",
		Short: "Per-user CLI for the CLUE fleet platform",
		Long: `clue is the official command-line interface for CLUE (https://getclue.com).

You authenticate as yourself (via your CLUE Cognito account, with SSO if your
org uses it), and the CLI calls user-api routes under your identity — your
roles and permissions are respected exactly as they are in the webapp.

To start: run "clue login" once (or "clue login --headless" on a remote host),
then commands like "clue me" or "clue assets list" use that session.`,
		Version:       buildinfo.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.SetVersionTemplate("clue {{.Version}}\n")

	cmd.PersistentFlags().String("profile", "default", "Credentials profile name (lets multiple CLUE identities coexist)")
	cmd.PersistentFlags().StringP("output", "o", "", "Output: table | json | ndjson | csv (default: table on TTY, ndjson when piped)")
	cmd.PersistentFlags().BoolP("verbose", "v", false, "Verbose request/response logging to stderr (Authorization masked)")

	cmd.AddCommand(newLoginCmd())
	cmd.AddCommand(newLogoutCmd())
	cmd.AddCommand(newMeCmd())
	cmd.AddCommand(newAssetsCmd())
	cmd.AddCommand(newProjectsCmd())
	cmd.AddCommand(newWorkOrdersCmd())
	cmd.AddCommand(newInspectionsCmd())
	cmd.AddCommand(newStartCmd())
	cmd.AddCommand(newVersionCmd())

	// Make sure the SDK ships our build version in X-Clue-Client-Version.
	cluesdk.SetClientVersion(buildinfo.Version)

	return cmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version, commit and build date",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.Printf("clue %s\n  commit: %s\n  date:   %s\n",
				buildinfo.Version, buildinfo.Commit, buildinfo.Date)
			return nil
		},
	}
}
