package git

import (
	"fmt"
	"strings"
)

type treeGraph struct {
	rootObjectID string
	trees        map[string]Tree
}

type indexedFile struct {
	name       string
	objectID   string
	permission string
}

func newTreeGraphFromIndex(index Index) *treeGraph {
	trees := map[string]Tree{}

	var buildTreeHelper func(files []indexedFile) Tree

	buildTreeHelper = func(files []indexedFile) Tree {
		filenamesToFile := map[string]indexedFile{}
		dirsToChildren := map[string][]indexedFile{}
		names := []string{}

		for _, file := range files {
			fmt.Println("file: ", file)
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
				// map dir name to files in the dir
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
		entries := []TreeEntry{}
		for _, name := range names {
			isFile := !strings.HasSuffix(name, "/")
			if isFile {
				file := filenamesToFile[name]
				entry := TreeEntry{
					Permission: file.permission,
					ObjectType: BlobType,
					ObjectID:   file.objectID,
					Name:       file.name,
				}
				entries = append(entries, entry)
			} else {
				// directory
				// recursively build the tree
				subIndex := dirsToChildren[name]
				subTree := buildTreeHelper(subIndex)
				dir, _ := strings.CutSuffix(name, "/")
				entry := TreeEntry{
					Permission: "040000",
					ObjectType: TreeType,
					ObjectID:   subTree.ID(),
					Name:       dir,
				}
				entries = append(entries, entry)
			}
		}
		tree := NewTree(&TreeData{Entries: entries})
		trees[tree.ID()] = tree
		return tree
	}

	files := []indexedFile{}
	for _, entry := range index.Entries() {
		file := indexedFile{
			name:       entry.Name,
			objectID:   entry.ObjectID,
			permission: "100644", // use octal number?
		}
		files = append(files, file)
	}

	tree := buildTreeHelper(files)

	return &treeGraph{
		rootObjectID: tree.ID(),
		trees:        trees,
	}
}

// // Build tree graph from index.
// // The index is a sorted list of files by name in ascending order.
// func buildTreeGraphFromIndex(index []indexedFile) *treeGraph {
// 	trees := map[string]Tree{}
// 	var buildTreeHelper func(index []indexedFile) Tree

// 	buildTreeHelper = func(index []indexedFile) Tree {
// 		filenamesToFile := map[string]indexedFile{}
// 		dirsToChildren := map[string][]indexedFile{}
// 		names := []string{}
// 		for _, file := range index {
// 			// is the file an immediate child of the current directory
// 			parts := strings.Split(file.name, "/")
// 			childFile := len(parts) == 1
// 			if childFile {
// 				names = append(names, file.name)
// 				filenamesToFile[file.name] = file
// 			} else {
// 				// this is a directory
// 				// get the parent directory and group the file under it
// 				dir := parts[0] + "/"
// 				restName := strings.Join(parts[1:], "/")
// 				subTreeFile := indexedFile{
// 					permission: file.permission,
// 					name:       restName,
// 					objectID:   file.objectID,
// 				}
// 				files, exists := dirsToChildren[dir]
// 				if exists {
// 					files = append(files, subTreeFile)
// 					dirsToChildren[dir] = files
// 				} else {
// 					names = append(names, dir)
// 					dirsToChildren[dir] = []indexedFile{subTreeFile}
// 				}
// 			}
// 		}

// 		// create the objects refs
// 		entries := []TreeEntry{}
// 		for _, name := range names {
// 			isFile := !strings.HasSuffix(name, "/")
// 			if isFile {
// 				file := filenamesToFile[name]
// 				entry := TreeEntry{
// 					Permission: "100644",
// 					ObjectType: BlobType,
// 					ObjectID:   file.objectID,
// 					Name:       file.name,
// 				}
// 				entries = append(entries, entry)
// 			} else {
// 				// directory
// 				// recursively build the tree
// 				subIndex := dirsToChildren[name]
// 				subTree := buildTreeHelper(subIndex)
// 				dir, _ := strings.CutSuffix(name, "/")
// 				entry := TreeEntry{
// 					Permission: "040000",
// 					ObjectType: TreeType,
// 					ObjectID:   subTree.ID(),
// 					Name:       dir,
// 				}
// 				entries = append(entries, entry)
// 			}
// 		}
// 		tree := NewTree(&TreeData{Entries: entries})
// 		trees[tree.ID()] = tree
// 		return tree
// 	}

// 	tree := buildTreeHelper(index)

// 	return &treeGraph{
// 		rootObjectID: tree.ID(),
// 		trees:        trees,
// 	}
// }

// func traverseTreeGraph() {

// }
