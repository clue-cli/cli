package cli

import (
	"context"
	"fmt"

	"github.com/clue-cli/cli/pkg/clueauth"
	"github.com/spf13/cobra"
)

func newLoginCmd() *cobra.Command {
	var headless bool
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Log in to CLUE (browser by default; --headless for SSH/CI)",
		Long: `Authenticates you against CLUE's Cognito user pool.

Default flow opens your system browser to https://auth.getclue.com and catches
the result on a loopback listener. Works with passwords, MFA, and federated
SSO (e.g. Microsoft Entra) — whatever your org uses.

For remote shells, containers, or CI where no browser is available, use:

    clue login --headless

This prints a short code; you complete login at cli-auth.getclue.com from any
device, and the CLI polls until you authorize.

Credentials are stored in your OS keychain (or a 0600 file when no keyring is
available). Use --profile to maintain multiple identities.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			cfg := configFromFlags(cmd)
			st := clueauth.DefaultStorage()

			var session *clueauth.Session
			if headless {
				s, err := runDeviceFlow(ctx, cmd, cfg)
				if err != nil {
					return err
				}
				session = s
			} else {
				cmd.Println("Opening your browser to https://" + cfg.AuthDomain + " ...")
				res, err := clueauth.LoginBrowser(ctx, cfg)
				if err != nil {
					return fmt.Errorf("login failed: %w", err)
				}
				session = res.Session
			}

			if _, err := clueauth.NewAuthenticatorFromSession(cfg, st, session); err != nil {
				return fmt.Errorf("could not save session: %w", err)
			}
			displayWho := session.Email
			if displayWho == "" {
				displayWho = session.PhoneNumber
			}
			if displayWho == "" {
				displayWho = "(no email/phone in token)"
			}
			cmd.Printf("Logged in as %s (profile: %s, storage: %s)\n",
				displayWho, cfg.Profile, st.Name())
			return nil
		},
	}
	cmd.Flags().BoolVar(&headless, "headless", false, "Use device-code flow instead of opening a browser")
	return cmd
}

func runDeviceFlow(ctx context.Context, cmd *cobra.Command, cfg clueauth.Config) (*clueauth.Session, error) {
	st, err := clueauth.LoginDeviceStart(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("could not start device login: %w", err)
	}
	cmd.Println("")
	cmd.Println("To authorize this device, open this URL on any device:")
	cmd.Printf("  %s\n", st.VerificationURI)
	cmd.Println("")
	cmd.Printf("And enter the code: %s\n", st.UserCode)
	cmd.Println("")
	cmd.Printf("(Direct link: %s )\n", st.VerificationURIComplete)
	cmd.Println("")
	cmd.Println("Waiting for authorization...")

	sess, err := clueauth.LoginDevicePoll(ctx, cfg, st)
	if err != nil {
		return nil, fmt.Errorf("login failed: %w", err)
	}
	return sess, nil
}
