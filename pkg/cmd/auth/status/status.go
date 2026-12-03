package status

import (
	"errors"
	"fmt"

	bbauth "github.com/chandrasekar-r/bitbucket-cli/pkg/auth"
	"github.com/chandrasekar-r/bitbucket-cli/pkg/cmdutil"
	"github.com/spf13/cobra"
)

// NewCmdStatus creates the `bb auth status` command.
func NewCmdStatus(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show authentication status",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Environment credentials take priority over stored ones, so they
			// are reported as the effective session.
			if envAcc := bbauth.EnvAccount(); envAcc != nil {
				fmt.Fprintf(f.IOStreams.Out, "bitbucket.org\n")
				fmt.Fprintf(f.IOStreams.Out, "  ✓ Logged in to bitbucket.org account %s (active, from environment)\n", envAcc.Username)
				fmt.Fprintf(f.IOStreams.Out, "  - Auth type: %s\n", envAcc.AuthType)
				fmt.Fprintf(f.IOStreams.Out, "  - Token: valid (no expiry)\n")
			}

			store := bbauth.NewTokenStore()
			tf, err := store.Load()
			if err != nil {
				return err
			}
			// Accounts stored before bb learned to read Bitbucket's
			// "nickname" field have no handle at all — fill it in so the
			// account is identifiable.
			if acc, aerr := store.GetActive(); aerr == nil && acc != nil {
				_ = cmdutil.EnsureAccountUsername(f, store, acc)
				if tf, err = store.Load(); err != nil {
					return err
				}
			}
			if len(tf.Accounts) == 0 && bbauth.EnvAccount() == nil {
				return errors.New("not logged in. Run: bb auth login")
			}

			for username, acc := range tf.Accounts {
				active := ""
				if username == tf.ActiveAccount {
					active = " (active)"
				}
				fmt.Fprintf(f.IOStreams.Out, "bitbucket.org\n")
				fmt.Fprintf(f.IOStreams.Out, "  ✓ Logged in to bitbucket.org account %s%s\n", acc.Username, active)
				fmt.Fprintf(f.IOStreams.Out, "  - Auth type: %s\n", acc.AuthType)

				if !acc.Expiry.IsZero() {
					if acc.IsExpired() {
						// Attempt transparent refresh
						if rfErr := bbauth.RefreshAccessToken(store, username); rfErr != nil {
							fmt.Fprintf(f.IOStreams.Out, "  - Token: expired (run `bb auth login` to re-authenticate)\n")
						} else {
							fmt.Fprintf(f.IOStreams.Out, "  - Token: refreshed\n")
						}
					} else {
						fmt.Fprintf(f.IOStreams.Out, "  - Token: valid (expires %s)\n", acc.Expiry.Format("2006-01-02 15:04"))
					}
				} else {
					fmt.Fprintf(f.IOStreams.Out, "  - Token: valid (no expiry)\n")
				}

				if len(acc.WorkspaceSlugs) > 0 {
					fmt.Fprintf(f.IOStreams.Out, "  - Workspaces: %v\n", acc.WorkspaceSlugs)
				}
			}
			return nil
		},
	}
	return cmd
}
