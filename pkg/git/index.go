package git

import "io"

type Index interface {
	Version() int
	NumEntries() int
	Entries() []*IndexEntry
	Checksum() string
	Write(w io.Writer) error
}

type IndexEntry struct {
	CtimeSec   int
	CtimeNsec  int
	MtimeSec   int
	MtimeNsec  int
	Dev        int
	Ino        int
	Mode       int
	ObjectType ObjectType
	Name       string
	Oid        string
	Uid        int32
	Gid        int32
	FileSize   int32
}

type IndexDecoder struct {
	reader io.Reader
}

func (d *IndexDecoder) Decode() (Index, error) {
	return nil, nil
}
