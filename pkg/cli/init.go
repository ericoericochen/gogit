package cli

import (
	"github.com/ericoericochen/gogit/pkg/git"
	"github.com/spf13/cobra"
)

func newInitCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create an empty gogit repository",
		RunE: func(cmd *cobra.Command, args []string) error {
			return git.InitRepo()
		},
	}
	return cmd
}
