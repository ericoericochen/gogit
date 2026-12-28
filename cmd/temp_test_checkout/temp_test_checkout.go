package main

import (
	"fmt"

	"github.com/ericoericochen/gogit/pkg/git"
)

func main() {
	repo, err := git.NewRepoFromDir("./tmp")
	if err != nil {
		panic(err)
	}
	fmt.Println("repo: ", repo)

	// create a fake tree object
	tree := git.NewTree(&git.TreeData{
		Entries: []git.TreeEntry{
			{
				Mode:       git.RegularFileMode,
				Name:       "README.md",
				ObjectType: git.BlobType,
				ObjectID:   "9f2c7a1e4b8d0365c0a9f6e21d7b4380a5c6e9d2",
			},
			{
				Mode:       git.RegularFileMode,
				Name:       "a.txt",
				ObjectType: git.BlobType,
				ObjectID:   "9f2c7a1e4b8d0365c0a9f6e21d7b4380a5c6e9d2",
			},
		},
	})

	fmt.Println(tree.Data())
	fmt.Println("bytes: ", tree.Data().Bytes())

	fmt.Println(string(tree.Data().Bytes()))

	decoder := git.NewTreeDecoder(tree.Data().Bytes())
	oid := "9f2c7a1e4b8d0365c0a9f6e21d7b4380a5c6e9d2"
	decoded, err := decoder.Decode(oid)
	if err != nil {
		panic(err)
	}
	fmt.Println("decoded: ", decoded)
	fmt.Println(decoded.Data())
}
