package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/clue-cli/cli/pkg/clueauth"
	"github.com/clue-cli/cli/pkg/cluesdk"
	"github.com/spf13/cobra"
)

// configFromFlags assembles a clueauth.Config from env + the cobra persistent
// flags. Used by every command that touches auth or the SDK.
func configFromFlags(cmd *cobra.Command) clueauth.Config {
	cfg := clueauth.EnvConfig()
	if profile, _ := cmd.Flags().GetString("profile"); profile != "" {
		cfg.Profile = profile
	}
	return cfg
}

// loadAuthenticator loads the stored session for the active profile. Returns a
// friendly error if not logged in.
func loadAuthenticator(cmd *cobra.Command) (*clueauth.Authenticator, error) {
	cfg := configFromFlags(cmd)
	st := clueauth.DefaultStorage()
	auth, err := clueauth.NewAuthenticator(cfg, st)
	if err != nil {
		if errors.Is(err, clueauth.ErrNoSession) {
			return nil, fmt.Errorf("not logged in. Run `clue login` (or `clue login --headless` on a remote host)")
		}
		return nil, err
	}
	return auth, nil
}

// newClient is the common path: load authenticator, build SDK client, honor --verbose.
func newClient(cmd *cobra.Command) (*cluesdk.Client, error) {
	auth, err := loadAuthenticator(cmd)
	if err != nil {
		return nil, err
	}
	opts := cluesdk.Options{}
	if v, _ := cmd.Flags().GetBool("verbose"); v {
		opts.VerboseTo = os.Stderr
	}
	return cluesdk.NewClient(auth, opts)
}
