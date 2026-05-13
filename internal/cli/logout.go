package cli

import (
	"errors"
	"fmt"

	"github.com/clue-cli/cli/pkg/clueauth"
	"github.com/spf13/cobra"
)

func newLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Forget the stored CLUE session for the active profile",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg := configFromFlags(cmd)
			st := clueauth.DefaultStorage()
			auth, err := clueauth.NewAuthenticator(cfg, st)
			if err != nil {
				if errors.Is(err, clueauth.ErrNoSession) {
					cmd.Println("Not logged in — nothing to do.")
					return nil
				}
				return fmt.Errorf("could not load session: %w", err)
			}
			if err := auth.Logout(); err != nil {
				return fmt.Errorf("could not delete session: %w", err)
			}
			cmd.Printf("Logged out (profile: %s).\n", cfg.Profile)
			return nil
		},
	}
}
