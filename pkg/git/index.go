package git

import (
	"encoding/binary"
	"fmt"
	"io"
	"time"
)

const INDEX_VERSION = 2

// Git index binary.
// Stores the snapshot of the working directory before the next commit.
type Index interface {
	Version() int
	NumEntries() int
	Entries() []IndexEntry
	Add(entry IndexEntry)
	Checksum() string
	Write(w io.Writer) error
}

type IndexEntry struct {
	Ctime    time.Time // last file metadata change
	Mtime    time.Time // last file content modified
	Dev      uint32
	Ino      uint32
	Mode     MergeMode
	FileType FileType
	Name     string
	ObjectID string
	Uid      uint32
	Gid      uint32
	FileSize uint32
}

// file type - regular file, symbolic link, git link
type FileType string

const (
	RegularFileType      FileType = "regular"
	SymbolicLinkFileType FileType = "symbolic_link"
	GitLinkFileType      FileType = "git_link"
)

// merge mode - normal, base, ours, theirs
type MergeMode string

const (
	NormalMergeMode MergeMode = "normal"
	BaseMergeMode   MergeMode = "base"
	OursMergeMode   MergeMode = "ours"
	TheirsMergeMode MergeMode = "theirs"
)

// Implementation of Index
type gitIndex struct {
	version int
	entries map[string]IndexEntry
}

func NewIndex() Index {
	return &gitIndex{
		version: INDEX_VERSION,
		entries: map[string]IndexEntry{},
	}
}

func (gi *gitIndex) Version() int {
	return gi.version
}

// Entries implements Index.
func (gi *gitIndex) Entries() []IndexEntry {
	panic("unimplemented")
}

func (gi *gitIndex) Add(entry IndexEntry) {
	gi.entries[entry.Name] = entry
}

// Checksum implements Index.
func (gi *gitIndex) Checksum() string {
	panic("unimplemented")
}

// NumEntries implements Index.
func (gi *gitIndex) NumEntries() int {
	return len(gi.entries)
}

func (gi *gitIndex) Write(w io.Writer) error {
	fmt.Println("writing index")

	var err error

	// write header
	// DIRC + version + number of entries
	_, err = w.Write([]byte("DIRC"))
	if err != nil {
		return err
	}
	err = binary.Write(w, binary.BigEndian, int32(gi.version))
	if err != nil {
		return err
	}
	err = binary.Write(w, binary.BigEndian, int32(gi.NumEntries()))
	if err != nil {
		return err
	}

	// write index entries

	return nil
}

// Decode the git index binary format to the Index struct.
type IndexDecoder struct {
	reader io.Reader
}

func (d *IndexDecoder) Decode() (Index, error) {
	return nil, nil
}
