package cli

import (
	"fmt"
	"os"

	"github.com/ericoericochen/gogit/internal/gogit"
	"github.com/spf13/cobra"
)

func newHashObjectCmd() *cobra.Command {
	var write bool
	cmd := &cobra.Command{
		Use:   "hash-object",
		Short: "Compute object ID and optionally create an object from a file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := args[0]
			return runHashObject(path, write)
		},
	}
	cmd.Flags().BoolVarP(&write, "write", "w", false, "Actually write the object into the object database.")
	return cmd
}

func runHashObject(path string, write bool) error {
	// get the repository
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	repo, err := gogit.NewRepoFromDir(cwd)
	if err != nil {
		return err
	}

	// check that the file exists
	_, err = os.Stat(path)
	if err != nil {
		return err
	}

	// create the blob object
	bytes, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	object := gogit.NewBlob(&gogit.BlobData{Data: bytes})
	fmt.Println(object.ID())

	// save the object to the object store
	if write {
		return repo.SaveObject(object)
	}

	return nil
}
