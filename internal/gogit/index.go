package gogit

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

type indexStore struct {
	path  string
	files []indexedFile
}

type indexedFile struct {
	path string // path to the file from the repo dir
	id   string // sha hash of the blob
}

func (is *indexStore) add(f indexedFile) {
	is.files = append(is.files, f)
	slices.SortFunc(is.files, func(a, b indexedFile) int {
		return cmp.Compare(a.path, b.path)
	})
}

func (is *indexStore) save() error {
	file, err := os.Create(is.path)
	if err != nil {
		return err
	}
	defer file.Close()
	for i, f := range is.files {
		line := fmt.Sprintf("%v %v", f.path, f.id)
		if i != len(is.files)-1 {
			line += "\n"
		}
		_, err = file.Write([]byte(line))
		if err != nil {
			return err
		}
	}
	return nil
}

func newIndexStore(path string) (*indexStore, error) {
	// load the index into memory
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\n")
	files := []indexedFile{}
	for i := range lines {
		fmt.Println(i)
	}
	is := &indexStore{
		path:  path,
		files: files,
	}
	return is, nil
}
