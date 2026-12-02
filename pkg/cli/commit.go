package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newCommitCmd() *cobra.Command {
	var message string
	cmd := &cobra.Command{
		Use:   "commit",
		Short: "",
		Run: func(cmd *cobra.Command, args []string) {
			runCommit(message)
		},
	}
	return cmd
}

func runCommit(message string) {
	fmt.Println("message: ", message)
}
