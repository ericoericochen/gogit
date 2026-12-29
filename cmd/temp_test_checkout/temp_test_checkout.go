package main

import (
	"bytes"
	"fmt"
	"time"

	"github.com/ericoericochen/gogit/pkg/git"
)

func main() {
	repo, err := git.NewRepoFromDir("./tmp")
	if err != nil {
		panic(err)
	}
	fmt.Println("repo: ", repo)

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

	treeBytes := tree.Marshal()
	fmt.Println(treeBytes)
	fmt.Println(string(treeBytes))

	buf := bytes.NewReader(treeBytes)
	decoder := git.NewObjectDecoder(buf)
	fmt.Println("decoder: ", decoder)

	object, err := decoder.Decode(tree.ID())
	fmt.Println("object: ", object)
	fmt.Println(object.Data())

	timestamp := time.Date(2026, 12, 28, 8, 0, 0, 0, time.FixedZone("EST", -5*60*60))
	commit := git.NewCommit(&git.CommitData{
		Tree:    tree.ID(),
		Parents: []string{"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		Author: git.Signature{
			Name:      "Eric Chen",
			Email:     "ericchen9025@gmail.com",
			Timestamp: timestamp,
		},
		Committer: git.Signature{
			Name:      "Eric Chen",
			Email:     "ericchen9025@gmail.com",
			Timestamp: timestamp,
		},
		Message: "mock commit",
	})

	commitBytes := commit.Marshal()
	cDecoder := git.NewObjectDecoder(bytes.NewReader(commitBytes))
	object, err = cDecoder.Decode(commit.ID())

	fmt.Println(object.Data())

	// fmt.Println(commit.Data())
	// fmt.Println("bytes: ", commit.Data().Bytes())
	// fmt.Println(string(commit.Data().Bytes()))

	// decoder := git.NewCommitDecoder(commit.Data().Bytes())
	// decoded, err := decoder.Decode(commit.ID())
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println("decoded: ", decoded)
	// fmt.Println(decoded.Data())
}
