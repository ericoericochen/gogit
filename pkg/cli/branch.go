package cli

import (
	"fmt"
	"os"

	"github.com/ericoericochen/gogit/internal/gogit"
	"github.com/spf13/cobra"
)

func newBranchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "branch",
		Short: "List, create, or delete branches",
		Run:   runBranchCmd,
	}
	return cmd
}

func runBranchCmd(cmd *cobra.Command, args []string) {
	cwd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	repo, err := gogit.NewRepoFromDir(cwd)
	branch, err := repo.GetCurrentBranch()
	if branch != nil {
		fmt.Println(branch.Name())
	}
}
