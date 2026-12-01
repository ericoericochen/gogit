package cli

import (
	"os"

	"github.com/ericoericochen/gogit/internal/gogit"
	"github.com/spf13/cobra"
)

func newAddCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add file contents to the index",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAdd(args[0])
		},
	}
	return cmd
}

func runAdd(path string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	repo, err := gogit.NewRepoFromDir(cwd)
	if err != nil {
		return err
	}
	return repo.AddToIndex(path)
}
