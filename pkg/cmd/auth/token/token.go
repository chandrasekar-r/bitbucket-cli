package token

import (
	"errors"
	"fmt"

	bbauth "github.com/chandrasekar-r/bitbucket-cli/pkg/auth"
	"github.com/chandrasekar-r/bitbucket-cli/pkg/cmdutil"
	"github.com/spf13/cobra"
)

// NewCmdToken creates the `bb auth token` command.
// Prints the active access token to stdout — useful for scripting.
func NewCmdToken(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "token",
		Short: "Print the active Bitbucket access token",
		Long: `Print the active Bitbucket access token to stdout.

Useful for scripting and tooling that needs the token directly:

  export BB_TOKEN=$(bb auth token)
  curl -H "Authorization: Bearer $BB_TOKEN" https://api.bitbucket.org/2.0/user`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Environment credentials win over stored ones, so report them
			// first — otherwise a CI script would get "not authenticated"
			// for a session that works for every other command.
			if envAcc := bbauth.EnvAccount(); envAcc != nil {
				fmt.Fprintln(f.IOStreams.Out, envAcc.AccessToken)
				return nil
			}

			store := bbauth.NewTokenStore()
			acc, err := store.GetActive()
			if err != nil {
				return err
			}
			if acc == nil {
				return errors.New("not authenticated. Run: bb auth login")
			}

			// Refresh if expired
			if acc.IsExpired() {
				if acc.RefreshToken == "" {
					return errors.New("token expired and cannot be refreshed. Run: bb auth login")
				}
				if rfErr := bbauth.RefreshAccessToken(store, acc.Username); rfErr != nil {
					return fmt.Errorf("session expired: %w\nRun: bb auth login", rfErr)
				}
				// Reload the account that was refreshed — the active account
				// may have changed while the refresh was in flight.
				acc, err = store.GetAccount(acc.Username)
				if err != nil || acc == nil {
					return errors.New("could not retrieve refreshed token. Run: bb auth login")
				}
			}

			if acc.IsExpired() {
				return errors.New("token expired and cannot be refreshed. Run: bb auth login")
			}

			fmt.Fprintln(f.IOStreams.Out, acc.AccessToken)
			return nil
		},
	}
	return cmd
}
