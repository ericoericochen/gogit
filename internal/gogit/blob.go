package gogit

import (
	"fmt"
	"slices"
)

type Blob interface {
	ByteSequence
	fmt.Stringer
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

func (b *gogitBlob) String() string {
	return string(b.bytes)
}

func newBlob(b []byte) Blob {
	return &gogitBlob{bytes: b}
}
