package cli

import (
	"os"

	"github.com/ericoericochen/gogit/internal/gogit"
	"github.com/spf13/cobra"
)

func newCommitCmd() *cobra.Command {
	var message string
	cmd := &cobra.Command{
		Use:   "commit",
		Short: "",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCommit(message)
		},
	}
	cmd.Flags().StringVarP(&message, "message", "m", "", "Commit message")
	return cmd
}

func runCommit(message string) error {
	// get the repository
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	repo, err := gogit.NewRepoFromDir(cwd)
	if err != nil {
		return err
	}
	return repo.Commit(message)
}
