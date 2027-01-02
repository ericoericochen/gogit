package cli

import (
	"os"

	"github.com/ericoericochen/gogit/pkg/git"
	"github.com/spf13/cobra"
)

func newInitCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create an empty gogit repository",
		RunE: func(cmd *cobra.Command, args []string) error {
			wd, err := os.Getwd()
			if err != nil {
				return err
			}
			return git.InitRepo(wd)
		},
	}
	return cmd
}
