package git

import (
	"cmp"
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"io"
	"slices"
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
	Stage    MergeStage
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
type MergeStage string

const (
	NormalMergeStage MergeStage = "normal"
	BaseMergeStage   MergeStage = "base"
	OursMergeStage   MergeStage = "ours"
	TheirsMergeStage MergeStage = "theirs"
)

// Mode Bytes
var fileTypeToBytes map[FileType]byte = map[FileType]byte{
	RegularFileType:      byte(0b00001000),
	SymbolicLinkFileType: byte(0b00001010),
	GitLinkFileType:      byte(0b00001110),
}

// Implementation of Index
type gitIndex struct {
	version int
	entries map[gitIndexEntryKey]IndexEntry
}

// Index Entry Key (name, stage)
type gitIndexEntryKey struct {
	name  string
	stage MergeStage
}

func NewIndex() Index {
	return &gitIndex{
		version: INDEX_VERSION,
		entries: map[gitIndexEntryKey]IndexEntry{},
	}
}

func (gi *gitIndex) Version() int {
	return gi.version
}

// Entries implements Index.
func (gi *gitIndex) Entries() []IndexEntry {
	entries := []IndexEntry{}
	for _, entry := range gi.entries {
		entries = append(entries, entry)
	}

	// sort the index entries by (name, stage)
	slices.SortFunc(entries, func(a, b IndexEntry) int {
		if c := cmp.Compare(a.Name, b.Name); c != 0 {
			return c
		}

		return cmp.Compare(a.Stage, b.Stage)
	})
	return entries
}

func (gi *gitIndex) Add(entry IndexEntry) {
	key := gitIndexEntryKey{name: entry.Name, stage: entry.Stage}
	gi.entries[key] = entry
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

	h := sha1.New()

	// dual writer to w and h (sha1 hash)
	dw := io.MultiWriter(w, h)

	var err error

	// write header
	err = gi.writeHeader(dw)
	if err != nil {
		return err
	}

	// write index entries
	for _, entry := range gi.Entries() {
		err = gi.writeIndexEntry(dw, entry)
		if err != nil {
			return err
		}
	}

	// compute the checksum and write to w

	return nil
}

func (gi *gitIndex) writeHeader(w io.Writer) error {
	var err error

	// write header
	// DIRC + version + number of entries
	_, err = w.Write([]byte("DIRC"))
	if err != nil {
		return err
	}
	err = binary.Write(w, binary.BigEndian, uint32(gi.version))
	if err != nil {
		return err
	}
	err = binary.Write(w, binary.BigEndian, uint32(gi.NumEntries()))
	if err != nil {
		return err
	}
	return nil
}

func (gi *gitIndex) writeIndexEntry(w io.Writer, indexEntry IndexEntry) error {
	// write ctime unix seconds and nanoseconds
	binary.Write(w, binary.BigEndian, uint32(indexEntry.Ctime.Unix()))
	binary.Write(w, binary.BigEndian, uint32(indexEntry.Ctime.Nanosecond()))
	// write mtime unix seconds and nanoseconds
	binary.Write(w, binary.BigEndian, uint32(indexEntry.Mtime.Unix()))
	binary.Write(w, binary.BigEndian, uint32(indexEntry.Mtime.Nanosecond()))
	// write dev
	binary.Write(w, binary.BigEndian, uint32(indexEntry.Dev))
	// write inode
	binary.Write(w, binary.BigEndian, uint32(indexEntry.Ino))
	// write 32-bit mode
	// first 2 bytes (16 bits) are 0
	w.Write([]byte{0, 0})
	// 4-bit object type - 1000 regular file, 1010 symbolic link, 1110 git link
	var modeBytes [2]byte
	modeBytes[0] |= fileTypeToBytes[indexEntry.FileType] << 4
	// write 10644 or 10755
	w.Write(modeBytes[:])

	// uid and gid
	binary.Write(w, binary.BigEndian, uint32(indexEntry.Uid))
	binary.Write(w, binary.BigEndian, uint32(indexEntry.Gid))
	// file size
	binary.Write(w, binary.BigEndian, uint32(indexEntry.FileSize))

	// 16-bit flags

	// write file name

	// pad 0 bytes until num bytes divisible by 8

	return nil
}

func (gi *gitIndex) writeMode(w io.Writer, indexEntry IndexEntry) error {
	return nil
}

// Decode the git index binary format to the Index struct.
type IndexDecoder struct {
	reader io.Reader
}

func (d *IndexDecoder) Decode() (Index, error) {
	return nil, nil
}

func printByte(b byte) {
	fmt.Printf("%08b\n", b)
}
