package gogit

import (
	"fmt"
	"os"
	"path/filepath"
)

const GOGIT_DIRNAME = ".gogit"

type Repo interface{}

type gogitRepo struct{}

func InitRepo() error {
	// get the current working directory
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	// initialize the .ggit directory with objects/, refs/heads, refs/tags, index and HEAD
	ggitDir := filepath.Join(wd, GOGIT_DIRNAME)
	objectsDir := filepath.Join(ggitDir, "objects")
	refsHeadsDir := filepath.Join(ggitDir, "refs/heads")
	refsTagsDir := filepath.Join(ggitDir, "refs/tags")

	if err := os.MkdirAll(objectsDir, 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(refsHeadsDir, 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(refsTagsDir, 0755); err != nil {
		return err
	}

	// write index file
	indexFile := filepath.Join(ggitDir, "index")
	if err := os.WriteFile(indexFile, []byte{}, 0644); err != nil {
		return err
	}

	// write ref: refs/heads/main to HEAD
	headFile := filepath.Join(ggitDir, "HEAD")
	headContent := []byte("ref: refs/heads/main\n")
	if err := os.WriteFile(headFile, headContent, 0644); err != nil {
		return err
	}

	fmt.Println(fmt.Sprintf("Initialized empty %v repository in %v", GOGIT_DIRNAME, wd))

	return nil
}
