package gogit

import "slices"

type Blob interface {
	ByteSequence
}

type gogitBlob struct {
	bytes []byte
}

func (b *gogitBlob) Bytes() []byte {
	return slices.Clone(b.bytes)
}

func (b *gogitBlob) Len() int {
	return len(b.bytes)
}

func newBlob(b []byte) Blob {
	return &gogitBlob{bytes: b}
}
