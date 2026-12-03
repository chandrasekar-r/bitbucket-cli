package pr

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/chandrasekar-r/bitbucket-cli/pkg/api"
	"github.com/chandrasekar-r/bitbucket-cli/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func newCmdCheckout(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "checkout <number>",
		Short: "Check out a PR's source branch locally",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			workspace, slug, err := repoContext(f)
			if err != nil {
				return err
			}
			httpClient, err := f.HttpClient()
			if err != nil {
				return err
			}
			client := api.New(httpClient, f.BaseURL)
			id, err := resolvePRID(f, client, workspace, slug, args)
			if err != nil {
				return err
			}
			pr, err := client.GetPR(workspace, slug, id)
			if err != nil {
				return err
			}

			branch := pr.Source.Branch.Name
			fmt.Fprintf(f.IOStreams.Out, "Checking out branch %q...\n", branch)

			// Fetch + checkout
			// FINDING-002: prepend "--" to prevent a branch name beginning with "-"
			// (e.g. "--upload-pack=/evil") from being interpreted as a git flag.
			// This is the same class as CVE-2017-1000117.
			fetchCmd := exec.Command("git", "fetch", "origin", "--", branch+":"+branch)
			fetchCmd.Stdout = os.Stdout
			fetchCmd.Stderr = os.Stderr
			if err := fetchCmd.Run(); err != nil {
				// The fetch error is the real cause: continuing would check
				// out a stale local branch of the same name, or report a
				// confusing "pathspec did not match" error instead.
				return fmt.Errorf("git fetch origin %q failed: %w", branch, err)
			}

			checkoutCmd := exec.Command("git", "checkout", "--", branch)
			checkoutCmd.Stdout = os.Stdout
			checkoutCmd.Stderr = os.Stderr
			if err := checkoutCmd.Run(); err != nil {
				return fmt.Errorf("git checkout %q failed: %w", branch, err)
			}
			return nil
		},
	}
	cmd.ValidArgsFunction = cmdutil.CompletePRIDs(f, "OPEN")
	return cmd
}
