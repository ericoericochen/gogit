package main

import (
	"bytes"
	"fmt"
	"os"
	"syscall"
	"time"

	"github.com/ericoericochen/gogit/pkg/git"
)

func main() {
	// create a git index
	index := git.NewIndex()
	fmt.Println(index)

	// read a file
	path := "/Users/ericchen/ericoericochen/gogit/tmp/README.md"

	// get the ctime and mtime
	info, err := os.Stat(path)
	if err != nil {
		panic(err)
	}

	stat := info.Sys().(*syscall.Stat_t)
	ctime := time.Unix(stat.Ctimespec.Sec, stat.Ctimespec.Nsec)
	mtime := info.ModTime()
	dev := stat.Dev
	ino := stat.Ino
	uid := stat.Uid
	gid := stat.Gid
	size := info.Size()
	perm := info.Mode().Perm()
	fmt.Println(perm)

	fmt.Println("ctime: ", ctime)
	fmt.Println("mtime: ", mtime)
	fmt.Println("dev: ", dev)
	fmt.Println("ino: ", ino)
	fmt.Println("uid: ", uid)
	fmt.Println("gid: ", gid)
	fmt.Println("size: ", size)

	// write a file to the git index
	entry := git.IndexEntry{
		Ctime: ctime,
		Mtime: mtime,
		Dev:   uint32(dev),
		Ino:   uint32(ino),
		Stage: git.NormalMergeStage,
		// Stage:    git.TheirsMergeStage,
		Mode:     git.RegularFileMode,
		Name:     "README.md",
		ObjectID: "7e4b9c2a8f1d6e305b7c4a9d2f8e1b6c3a0d5f92",
		Uid:      uid,
		Gid:      gid,
		FileSize: uint32(size),
	}
	index.Add(entry)

	for _, entry := range index.Entries() {
		fmt.Println(entry)
	}

	// save the git index (marshal)
	var buf bytes.Buffer
	index.Write(&buf)

	b := buf.Bytes()
	fmt.Println(b)

	fmt.Println(string(b))

	// unmarshal the git index binary
	r := bytes.NewReader(b)
	decoder := git.NewIndexDecoder(r)
	decodedIndex, err := decoder.Decode()
	fmt.Println("decoded index: ", decodedIndex)

	for _, entry := range decodedIndex.Entries() {
		fmt.Println(entry)
	}
}
