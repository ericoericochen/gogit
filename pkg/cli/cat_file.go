package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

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
	objectFilePath := filepath.Join(gogit.GOGIT_DIRNAME, "objects", objectID[:2], objectID[2:])
	f, err := os.ReadFile(objectFilePath)
	if err != nil {
		return err
	}
	// find the 0-byte
	zeroByteIdx := -1
	for i, b := range f {
		if b == 0 {
			zeroByteIdx = i
			break
		}
	}
	if zeroByteIdx == -1 {
		return errors.New("Malformed blob file")
	}
	// get the file contents
	content := f[zeroByteIdx+1:]
	fmt.Println(string(content))
	return nil
}
