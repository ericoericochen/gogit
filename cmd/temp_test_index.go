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

	fmt.Println("ctime: ", ctime)
	fmt.Println("mtime: ", mtime)

	// write a file to the git index

	// save the git index (marshal)
	var buf bytes.Buffer
	index.Write(&buf)

	bytes := buf.Bytes()
	fmt.Println(bytes)

	fmt.Println(string(bytes))

	// unmarshal the git index binary
}
