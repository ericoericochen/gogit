package cli

import "github.com/spf13/cobra"

func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "gogit",
		Short: "gogit is a toy implementation of git written in Go for fun and profit.",
	}

	// register commands
	cmd.AddCommand(newInitCommand())
	cmd.AddCommand(newHashObjectCmd())
	cmd.AddCommand(newCatFileCmd())
	cmd.AddCommand(newAddCmd())
	cmd.AddCommand(newCommitCmd())
	cmd.AddCommand(newBranchCmd())
	cmd.AddCommand(newCheckoutCmd())

	return cmd
}
