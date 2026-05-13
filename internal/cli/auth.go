package cli

import (
	"fmt"

	"github.com/getclue/clue-cli/internal/auth"
	"github.com/spf13/cobra"
)

func newAuthCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage CLUE API credentials in your OS keychain",
	}
	cmd.AddCommand(newAuthLoginCmd())
	cmd.AddCommand(newAuthLogoutCmd())
	cmd.AddCommand(newAuthWhoamiCmd())
	cmd.AddCommand(newAuthStatusCmd())
	return cmd
}

func newAuthLoginCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Log in to CLUE and store credentials in your OS keychain",
		Long: `Prompts for username and password, verifies them against the CLUE API
(via a low-impact GET request), then stores them in the OS keychain under the
named profile (default: "default"). The password is never written to disk in
plaintext.

For CI or sandboxed environments, set CLUE_API_USER and CLUE_API_PASS env
vars instead. Env vars take precedence over keychain entries.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			profile, _ := cmd.Flags().GetString("profile")
			baseURL, _ := cmd.Flags().GetString("base-url")
			out := cmd.OutOrStdout()

			user, pass, err := auth.Prompt(out)
			if err != nil {
				return err
			}
			fmt.Fprintln(out, "Verifying credentials…")
			if err := auth.Verify(cmd.Context(), baseURL, user, pass); err != nil {
				return err
			}
			if err := auth.Save(profile, auth.Credentials{Username: user, Password: pass, BaseURL: baseURL}); err != nil {
				return fmt.Errorf("could not save to keychain: %w", err)
			}
			fmt.Fprintf(out, "Logged in as %s (profile: %s)\n", user, profile)
			return nil
		},
	}
}

func newAuthLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Remove stored CLUE credentials from your OS keychain",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			profile, _ := cmd.Flags().GetString("profile")
			if err := auth.Delete(profile); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Removed credentials for profile %q.\n", profile)
			return nil
		},
	}
}

func newAuthWhoamiCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show which CLUE identity is currently active",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			profile, _ := cmd.Flags().GetString("profile")
			r, err := auth.Resolve(profile)
			if err != nil {
				return err
			}
			base := r.BaseURL
			if base == "" {
				base = auth.DefaultBaseURL
			}
			fmt.Fprintf(cmd.OutOrStdout(),
				"User:     %s\nSource:   %s\nProfile:  %s\nBase URL: %s\n",
				r.Username, r.Source, r.Profile, base)
			return nil
		},
	}
}

func newAuthStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Check that stored credentials can reach the API",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			profile, _ := cmd.Flags().GetString("profile")
			r, err := auth.Resolve(profile)
			if err != nil {
				return err
			}
			if err := auth.Verify(cmd.Context(), r.BaseURL, r.Username, r.Password); err != nil {
				return fmt.Errorf("credentials failed: %w", err)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "ok: credentials valid")
			return nil
		},
	}
}
