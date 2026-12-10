package gogit

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

type indexStore struct {
	path       string
	nameToFile map[string]indexedFile
	files      []string
}

type indexedFile struct {
	permission string // file permission
	name       string // path to the file from the repo dir
	objectID   string // sha hash of the blob
}

func (is *indexStore) add(f indexedFile) {
	_, exists := is.nameToFile[f.name]
	// save the file name to indexed file
	is.nameToFile[f.name] = f
	// add the file to the list of indexed files if not already
	// there and sort in ascending order
	if !exists {
		is.files = append(is.files, f.name)
		slices.SortFunc(is.files, func(a, b string) int {
			return cmp.Compare(a, b)
		})
	}
}

func (is *indexStore) getIndexedFiles() []indexedFile {
	indexFiles := []indexedFile{}
	for _, f := range is.files {
		indexFile := is.nameToFile[f]
		indexFiles = append(indexFiles, indexFile)
	}
	return indexFiles
}

func (is *indexStore) save() error {
	file, err := os.Create(is.path)
	if err != nil {
		return err
	}
	defer file.Close()
	for i, f := range is.files {
		idxF := is.nameToFile[f]
		line := fmt.Sprintf("%v %v    %v", idxF.permission, idxF.objectID, idxF.name)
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

func (is *indexStore) clear() error {
	err := os.WriteFile(is.path, []byte(""), 0644)
	return err
}

func newIndexStore(path string) (*indexStore, error) {
	// load the index into memory
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\n")
	nameToFile := map[string]indexedFile{}
	files := []string{}
	for _, line := range lines {
		permission := line[:6]
		objectID := line[7 : 7+40]
		name := line[47+4:]
		indexedFile := indexedFile{
			permission: permission,
			objectID:   objectID,
			name:       name,
		}
		nameToFile[name] = indexedFile
		files = append(files, name)
	}
	is := &indexStore{
		path:       path,
		nameToFile: nameToFile,
		files:      files,
	}
	return is, nil
}
