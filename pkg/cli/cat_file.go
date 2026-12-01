package cli

import (
	"fmt"
	"os"

	"github.com/ericoericochen/gogit/internal/gogit"
	"github.com/spf13/cobra"
)

func newCatFileCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cat-file",
		Short: "Provide contents or details of repository objects",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			objectID := args[0]
			return runCatFile(objectID)
		},
	}
	return cmd
}

func runCatFile(objectID string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	repo, err := gogit.NewRepoFromDir(cwd)
	if err != nil {
		return err
	}
	object, err := repo.GetObject(objectID)
	if err != nil {
		return err
	}
	fmt.Println(object)
	return nil
}
