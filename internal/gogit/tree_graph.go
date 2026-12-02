package gogit

import (
	"fmt"
	"strings"
)

type treeGraph struct {
	rootObjectID string
	trees        map[string]Tree
}

// Build tree graph from index.
// The index is a sorted list of files by name in ascending order.
func buildTreeGraphFromIndex(index []indexedFile) *treeGraph {
	var buildTreeHelper func(index []indexedFile) string

	buildTreeHelper = func(index []indexedFile) string {
		filenamesToFile := map[string]indexedFile{}
		dirsToChildren := map[string][]indexedFile{}
		names := []string{}
		for _, file := range index {
			// is the file an immediate child of the current directory
			parts := strings.Split(file.name, "/")
			childFile := len(parts) == 1
			if childFile {
				names = append(names, file.name)
				filenamesToFile[file.name] = file
			} else {
				// this is a directory
				// get the parent directory and group the file under it
				dir := parts[0] + "/"
				restName := strings.Join(parts[1:], "/")
				subTreeFile := indexedFile{
					permission: file.permission,
					name:       restName,
					objectID:   file.objectID,
				}
				files, exists := dirsToChildren[dir]
				if exists {
					files = append(files, subTreeFile)
					dirsToChildren[dir] = files
				} else {
					names = append(names, dir)
					dirsToChildren[dir] = []indexedFile{subTreeFile}
				}
			}
		}

		// create the objects refs
		refs := []TreeObjectRef{}
		for _, name := range names {
			isFile := !strings.HasSuffix(name, "/")
			if isFile {
				file := filenamesToFile[name]
				ref := TreeObjectRef{
					Permission: "100644",
					ObjectType: ObjectTypeBlob,
					ObjectID:   file.objectID,
					Name:       file.name,
				}
				refs = append(refs, ref)
			} else {

			}
		}

		fmt.Println("refs: ", refs)

		fmt.Println("names: ", names)
		fmt.Println("dirs: ", dirsToChildren)

		return ""
	}

	buildTreeHelper(index)

	return nil
}

func traverseTreeGraph() {

}
