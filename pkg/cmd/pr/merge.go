package pr

import (
	"fmt"
	"strings"

	"github.com/chandrasekar-r/bitbucket-cli/pkg/api"
	"github.com/chandrasekar-r/bitbucket-cli/pkg/cmdutil"
	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
)

// mergeStrategyNames are the merge strategies Bitbucket Cloud accepts.
var mergeStrategyNames = []string{"merge_commit", "squash", "fast_forward"}

// validMergeStrategies maps the accepted strategy names to their values.
var validMergeStrategies = map[string]bool{
	"merge_commit": true,
	"squash":       true,
	"fast_forward": true,
}

func newCmdMerge(f *cmdutil.Factory) *cobra.Command {
	var strategy string
	var force bool
	var message string

	cmd := &cobra.Command{
		Use:   "merge <number>",
		Short: "Merge a pull request",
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

			// Strategy selection
			if strategy != "" && !validMergeStrategies[strategy] {
				return &cmdutil.FlagError{Err: fmt.Errorf("invalid merge strategy %q (valid: %s)",
					strategy, strings.Join(mergeStrategyNames, ", "))}
			}
			if strategy == "" {
				if !f.IOStreams.IsStdoutTTY() || force {
					strategy = "merge_commit"
				} else {
					form := huh.NewForm(huh.NewGroup(
						huh.NewSelect[string]().
							Title(fmt.Sprintf("Merge strategy for PR #%d", id)).
							Options(
								huh.NewOption("Merge commit", "merge_commit"),
								huh.NewOption("Squash", "squash"),
								huh.NewOption("Fast-forward", "fast_forward"),
							).
							Value(&strategy),
					))
					if err := form.Run(); err != nil {
						return err
					}
				}
			}

			// Confirm in TTY unless --force
			if !force && f.IOStreams.IsStdoutTTY() {
				var confirmed bool
				form := huh.NewForm(huh.NewGroup(
					huh.NewConfirm().
						Title(fmt.Sprintf("Merge PR #%d using %s?", id, strategy)).
						Value(&confirmed),
				))
				if err := form.Run(); err != nil {
					return err
				}
				if !confirmed {
					fmt.Fprintln(f.IOStreams.Out, "Cancelled")
					return nil
				}
			} else if !force && !f.IOStreams.IsStdoutTTY() {
				return &cmdutil.NoTTYError{Operation: fmt.Sprintf("merge PR #%d", id)}
			}

			merged, err := client.MergePR(workspace, slug, id, api.MergeStrategy(strategy), message)
			if err != nil {
				return fmt.Errorf("merging PR: %w", err)
			}

			fmt.Fprintf(f.IOStreams.Out, "✓ Merged PR #%d: %s\n", merged.ID, merged.Title)
			return nil
		},
	}

	cmd.Flags().StringVar(&strategy, "strategy", "",
		"Merge strategy: merge_commit, squash, fast_forward (interactive when omitted)")
	cmd.Flags().BoolVar(&force, "force", false, "Skip confirmation")
	cmd.Flags().StringVar(&message, "message", "", "Custom merge commit message")
	cmd.ValidArgsFunction = cmdutil.CompletePRIDs(f, "OPEN")
	return cmd
}
