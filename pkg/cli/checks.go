package cli

import (
	"github.com/spf13/cobra"

	"github.com/akhila14/kubectl-gonogo/pkg/checks"
	"github.com/akhila14/kubectl-gonogo/pkg/output"
)

func newChecksCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "checks",
		Short: "List all checks with ID, severity, and description",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			output.RenderChecksList(cmd.OutOrStdout(), checks.All())
		},
	}
}
