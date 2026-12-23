package git

import (
	"bytes"
	"cmp"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"math"
	"os"
	"slices"
	"syscall"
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
	Write(w io.Writer) error
}

type IndexEntry struct {
	Ctime    time.Time  // last file metadata change
	Mtime    time.Time  // last file content modified
	Dev      uint32     // device id
	Ino      uint32     // inode number
	Stage    MergeStage // merge stage
	Mode     FileMode   // mode
	Name     string     // path to the file from the repo dir
	ObjectID string     // object id of the git blob
	Uid      uint32     // user id
	Gid      uint32     // group id
	FileSize uint32     // size of file
}

func NewIndexEntryFromFileInfo(
	fileName string,
	objectID string,
	info os.FileInfo,
) IndexEntry {
	stat := info.Sys().(*syscall.Stat_t)
	ctime := time.Unix(stat.Ctimespec.Sec, stat.Ctimespec.Nsec)
	mtime := info.ModTime()
	dev := uint32(stat.Dev)
	ino := uint32(stat.Ino)
	uid := stat.Uid
	gid := stat.Gid
	size := info.Size()

	return IndexEntry{
		Ctime:    ctime,
		Mtime:    mtime,
		Dev:      dev,
		Ino:      ino,
		Stage:    NormalMergeStage,
		Mode:     RegularFileMode, // TODO: figure out if its executable, symlink, ignore gitlink
		Name:     fileName,
		ObjectID: objectID,
		Uid:      uid,
		Gid:      gid,
		FileSize: uint32(size),
	}
}

func (i IndexEntry) String() string {
	s := "IndexEntry{\n"
	s += fmt.Sprintf("\tCtime: %v\n", i.Ctime)
	s += fmt.Sprintf("\tMtime: %v\n", i.Mtime)
	s += fmt.Sprintf("\tDev: %v\n", i.Dev)
	s += fmt.Sprintf("\tIno: %v\n", i.Ino)
	s += fmt.Sprintf("\tStage: %v\n", mergeStageToName[i.Stage])
	s += fmt.Sprintf("\tMode: %v\n", fileModeToName[i.Mode])
	s += fmt.Sprintf("\tName: %v\n", i.Name)
	s += fmt.Sprintf("\tUid: %v\n", i.Uid)
	s += fmt.Sprintf("\tGid: %v\n", i.Gid)
	s += fmt.Sprintf("\tObjectID: %v\n", i.ObjectID)
	s += fmt.Sprintf("\tFileSize: %v\n", i.FileSize)
	s += "}"

	return s
}

// merge mode - normal, base, ours, theirs
type MergeStage byte

const (
	NormalMergeStage MergeStage = 0
	BaseMergeStage   MergeStage = 1
	OursMergeStage   MergeStage = 2
	TheirsMergeStage MergeStage = 3
)

var mergeStageToName map[MergeStage]string = map[MergeStage]string{
	NormalMergeStage: "Normal",
	BaseMergeStage:   "Base",
	OursMergeStage:   "Ours",
	TheirsMergeStage: "Theirs",
}

// file mode - regular file, executable file, symbolic link, git link
type FileMode uint16

const (
	RegularFileMode      FileMode = 0o100644
	ExecutableFileMode   FileMode = 0o100755
	SymbolicLinkFileMode FileMode = 0o120000
	GitLinkFileMode      FileMode = 0o160000
)

var fileModeToName map[FileMode]string = map[FileMode]string{
	RegularFileMode:      "Regular",
	ExecutableFileMode:   "Executable",
	SymbolicLinkFileMode: "SymbolicLink",
	GitLinkFileMode:      "GitLink",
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

// Marshal Index
func MarshalIndex(index Index) []byte {
	var buf bytes.Buffer
	err := index.Write(&buf)
	if err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// Decode Errors
var MalformedIndexErr = errors.New("Malformed Index Error")

// Decode the git index binary format to the Index struct.
type IndexDecoder struct {
	reader   io.Reader
	checksum hash.Hash
}

func NewIndexDecoder(reader io.Reader) *IndexDecoder {
	return &IndexDecoder{reader: reader, checksum: sha1.New()}
}

func (d *IndexDecoder) Decode() (Index, error) {
	fmt.Println("decode")

	// decode and verify the header - DIRC + version + num entries
	dirc, err := d.read(4, true)
	if err != nil {
		return nil, err
	}
	if string(dirc) != "DIRC" {
		return nil, MalformedIndexErr
	}
	versionBytes, err := d.read(4, true)
	version := binary.BigEndian.Uint32(versionBytes)
	if version != 2 {
		return nil, MalformedIndexErr
	}
	numEntriesBytes, err := d.read(4, true)
	if err != nil {
		return nil, MalformedIndexErr
	}
	numEntries := int(binary.BigEndian.Uint32(numEntriesBytes))
	fmt.Println("num entries: ", numEntries)

	// read entries
	entries := []*IndexEntry{}
	for i := 0; i < numEntries; i++ {
		fmt.Println("i: ", i)
		entry, err := d.readIndexEntry()
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
		fmt.Println("entry: ", entry)
	}

	// verify checksum
	checksum, err := d.read(20, false)
	if err != nil {
		return nil, MalformedIndexErr
	}

	actualChecksum := d.checksum.Sum(nil)
	equalChecksums := bytes.Compare(checksum, actualChecksum)
	if equalChecksums != 0 {
		// checksums are not equal - malformed
		return nil, MalformedIndexErr
	}

	// construct index
	index := NewIndex()
	for _, entry := range entries {
		index.Add(*entry)
	}

	return index, nil
}

// Read `length` bytes from reader. If `checksum` is true, update the
// current checksum with the bytes.
func (d *IndexDecoder) read(length int, checksum bool) ([]byte, error) {
	buf := make([]byte, length)
	n, err := d.reader.Read(buf)
	if err != nil {
		return nil, err
	}
	if n < length {
		return nil, errors.New("Not Enough Bytes to Read")
	}
	if checksum {
		d.checksum.Write(buf)
	}
	return buf, nil
}

func (d *IndexDecoder) readIndexEntry() (*IndexEntry, error) {
	// read the ctime
	ctimeBytes, err := d.read(8, true)
	if err != nil {
		return nil, err
	}
	ctimeSec := binary.BigEndian.Uint32(ctimeBytes[:4])
	ctimeNano := binary.BigEndian.Uint32(ctimeBytes[4:])
	ctime := time.Unix(int64(ctimeSec), int64(ctimeNano))
	fmt.Println("ctime: ", ctime)

	// read the mtime
	mtimeBytes, err := d.read(8, true)
	if err != nil {
		return nil, err
	}
	mtimeSec := binary.BigEndian.Uint32(mtimeBytes[:4])
	mtimeNano := binary.BigEndian.Uint32(mtimeBytes[4:])
	mtime := time.Unix(int64(mtimeSec), int64(mtimeNano))
	fmt.Println("mtime: ", mtime)

	// read the dev and ino
	devBytes, err := d.read(4, true)
	if err != nil {
		return nil, err
	}
	dev := binary.BigEndian.Uint32(devBytes)
	inoBytes, err := d.read(4, true)
	if err != nil {
		return nil, err
	}
	ino := binary.BigEndian.Uint32(inoBytes)
	fmt.Println("dev: ", dev)
	fmt.Println("ino: ", ino)

	// read the mode - first 2 bytes are 0
	modeStart, err := d.readUint16(true)
	if err != nil {
		return nil, err
	}
	if modeStart != 0 {
		return nil, MalformedIndexErr
	}

	mode, err := d.readUint16(true)
	if err != nil {
		return nil, err
	}
	fileMode := FileMode(mode)
	fmt.Printf("file-mode: %016b\n", fileMode)

	// read uid and gid
	uid, err := d.readUint32(true)
	if err != nil {
		return nil, err
	}
	gid, err := d.readUint32(true)
	if err != nil {
		return nil, err
	}
	fmt.Println("uid: ", uid)
	fmt.Println("gid: ", gid)

	// read file size
	fileSize, err := d.readUint32(true)
	if err != nil {
		return nil, err
	}

	fmt.Println("file-size: ", fileSize)

	// read oid
	oid, err := d.read(20, true)
	if err != nil {
		return nil, err
	}
	objectID := hex.EncodeToString(oid)

	fmt.Println("oid: ", oid)

	// read flags - 2 bytes
	flags, err := d.readUint16(true)
	if err != nil {
		return nil, err
	}
	stage := MergeStage(flags >> 12)
	nameLength := int(flags & 0x0FFF)

	fmt.Printf("flags: %016b\n", flags)
	fmt.Printf("mergeMode: %08b\n", stage)
	fmt.Println("name-length: ", nameLength)

	// read the file name
	fileNameBytes, err := d.read(nameLength, true)
	if err != nil {
		return nil, err
	}
	fileName := string(fileNameBytes)
	fmt.Println("filename: ", fileName)

	// consume the pad bytes
	// validate they are all 0
	currentBytes := nameLength + 62 // 62 is fixed number of preceding bytes before name
	padLength := (8 - currentBytes%8) % 8
	if padLength > 0 {
		padBytes, err := d.read(padLength, true)
		if err != nil {
			return nil, err
		}
		for _, pb := range padBytes {
			if pb != 0 {
				return nil, MalformedIndexErr
			}
		}
	}

	// create index entry
	entry := &IndexEntry{
		Ctime:    ctime,
		Mtime:    mtime,
		Dev:      dev,
		Ino:      ino,
		Stage:    stage,
		Mode:     fileMode,
		Name:     fileName,
		ObjectID: objectID,
		Uid:      uid,
		Gid:      gid,
		FileSize: fileSize,
	}

	return entry, nil
}

func (d *IndexDecoder) readUint16(checksum bool) (uint16, error) {
	// uint16 - 2 bytes
	b, err := d.read(2, checksum)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint16(b), nil
}

func (d *IndexDecoder) readUint32(checksum bool) (uint32, error) {
	// uint32 - 4 bytes
	b, err := d.read(4, checksum)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(b), nil
}

func printByte(b byte) {
	fmt.Printf("%08b\n", b)
}
