package gogit

import (
	"bytes"
	"fmt"
)

type ObjectType string

const (
	BlobType   ObjectType = "blob"
	TreeType   ObjectType = "tree"
	CommitType ObjectType = "commit"
)

// An immutable object in the repository. It can be a blob, tree, or commit.
// The object store is content addressable meaning that the object id is derived
// from the hash of its content.
type Object interface {
	// Bytes() returns the underlying bytes of the object stripped of the header
	// Len() returns the length of bytes
	fmt.Stringer
	ID() string
	ObjectType() ObjectType
	Bytes() []byte
}

// TODO: ObjectData interface
// type ObjectData interface {
// 	fmt.Stringer
// 	Bytes() []byte
// }

// Convert an object to its encoded bytes.
// The encoded bytes consist of a header + object's content.
// The header has the shape "{type} {length}\0".
func marshalObject(object Object) []byte {
	return getObjectBytes(object.ObjectType(), object.Bytes())
}

func getObjectBytes(objectType ObjectType, body []byte) []byte {
	var b bytes.Buffer
	length := len(body)
	header := fmt.Sprintf("%v %v\x00", string(objectType), length)
	b.Write([]byte(header))
	b.Write(body)
	return b.Bytes()
}

func computeObjectID(objectType ObjectType, body []byte) string {
	return computeSha1Hash(getObjectBytes(objectType, body))
}
