package git

import (
	"bytes"
	"cmp"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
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
	Mode     FileMode
	Name     string
	ObjectID string
	Uid      uint32
	Gid      uint32
	FileSize uint32
}

// merge mode - normal, base, ours, theirs
type MergeStage byte

const (
	NormalMergeStage MergeStage = 0
	BaseMergeStage   MergeStage = 1
	OursMergeStage   MergeStage = 2
	TheirsMergeStage MergeStage = 3
)

// file mode - regular file, executable file, symbolic link, git link
type FileMode uint16

const (
	RegularFileMode      FileMode = 0o100644
	ExecutableFileMode   FileMode = 0o100755
	SymbolicLinkFileMode FileMode = 0o120000
	GitLinkFileMode      FileMode = 0o160000
)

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

func (gi *gitIndex) Checksum() string {
	var buf bytes.Buffer
	gi.Write(&buf)
	b := buf.Bytes()
	checksum := b[len(b)-20:]
	c := hex.EncodeToString(checksum)
	return c
}

func (gi *gitIndex) NumEntries() int {
	return len(gi.entries)
}

func (gi *gitIndex) Write(w io.Writer) error {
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
	checksum := h.Sum(nil)
	_, err = w.Write(checksum)
	if err != nil {
		return err
	}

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
	// file mode - 100644, 100755, 120000, 160000
	binary.Write(w, binary.BigEndian, uint16(indexEntry.Mode))

	// uid and gid
	binary.Write(w, binary.BigEndian, uint32(indexEntry.Uid))
	binary.Write(w, binary.BigEndian, uint32(indexEntry.Gid))
	// file size
	binary.Write(w, binary.BigEndian, uint32(indexEntry.FileSize))

	// write oid
	oid, err := hex.DecodeString(indexEntry.ObjectID)
	if err != nil {
		return err
	}

	// sha-1 hash must be length 20
	if len(oid) != 20 {
		return errors.New("Invalid SHA-1 Object ID")
	}
	w.Write(oid)

	// 16-bit flags - merge mode + file name length
	var flags uint16 = 0
	flags |= uint16(indexEntry.Stage) << 12
	fileSize := uint16(math.Min(float64(len(indexEntry.Name)), 0xFFF))
	flags |= fileSize

	var flagsBytes [2]byte
	binary.BigEndian.PutUint16(flagsBytes[:], flags)
	w.Write(flagsBytes[:])

	// write file name
	w.Write([]byte(indexEntry.Name))

	// pad 0 bytes until num bytes divisible by 8
	nameLength := len(indexEntry.Name)
	currentBytes := nameLength + 62 // 62 is fixed number of preceding bytes before name
	padLength := (8 - currentBytes%8) % 8
	padBytes := []byte{}
	for i := 0; i < padLength; i++ {
		padBytes = append(padBytes, 0)
	}
	w.Write(padBytes)

	return nil
}

// Decode Errors
var MalformedIndexErr = errors.New("Malformed Index Error")

// Decode the git index binary format to the Index struct.
type IndexDecoder struct {
	reader io.Reader
}

func NewIndexDecoder(reader io.Reader) *IndexDecoder {
	return &IndexDecoder{reader: reader}
}

func (d *IndexDecoder) Decode() (Index, error) {
	fmt.Println("decode")
	// decode and verify the header - DIRC + version + num entries
	dirc, err := d.read(4)
	if err != nil {
		return nil, err
	}
	if string(dirc) != "DIRC" {
		return nil, MalformedIndexErr
	}
	versionBytes, err := d.read(4)
	version := binary.BigEndian.Uint32(versionBytes)
	if version != 2 {
		return nil, MalformedIndexErr
	}
	numEntriesBytes, err := d.read(4)
	if err != nil {
		return nil, MalformedIndexErr
	}
	numEntries := int(binary.BigEndian.Uint32(numEntriesBytes))
	fmt.Println("num entries: ", numEntries)

	for i := 0; i < numEntries; i++ {
		fmt.Println("i: ", i)
		entry, err := d.readIndexEntry()
		if err != nil {
			return nil, err
		}
		fmt.Println("entry: ", entry)
	}

	return nil, nil
}

func (d *IndexDecoder) read(length int) ([]byte, error) {
	buf := make([]byte, length)
	n, err := d.reader.Read(buf)
	if err != nil {
		return nil, err
	}
	if n < length {
		return nil, errors.New("Not Enough Bytes to Read")
	}
	return buf, nil
}

func (d *IndexDecoder) readIndexEntry() (*IndexEntry, error) {
	return nil, nil
}

func printByte(b byte) {
	fmt.Printf("%08b\n", b)
}
