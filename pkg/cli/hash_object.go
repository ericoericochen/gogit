package cli

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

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
	// check that the file exists
	_, err := os.Stat(path)
	if err != nil {
		return err
	}

	// compute the object hash by running sha1 on "blob " + length + "\0" + content
	f, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var objBuf bytes.Buffer
	// write header + content
	length := len(f)
	header := fmt.Sprintf("blob %v\x00", length)
	objBuf.Write([]byte(header))
	objBuf.Write(f)

	objectID := computeSha1Hash(objBuf.Bytes())
	fmt.Println(objectID)

	// save the object to the repository in loose files
	if write {
		objectDirPath := filepath.Join(gogit.GOGIT_DIRNAME, "objects", objectID[:2])
		objectFilePath := filepath.Join(objectDirPath, objectID[2:])
		if err := os.MkdirAll(objectDirPath, 0755); err != nil {
			return err
		}

		// TODO: zlib compress this
		if err := os.WriteFile(objectFilePath, objBuf.Bytes(), 0644); err != nil {
			return err
		}
	}

	return nil
}

func computeSha1Hash(b []byte) string {
	hash := sha1.Sum(b)
	s := hex.EncodeToString(hash[:])
	return s
}
