package git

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

func IsObjectType(objectType ObjectType) bool {
	switch objectType {
	case BlobType, TreeType, CommitType:
		return true
	default:
		return false
	}
}

// An immutable object in the repository. It can be a blob, tree, or commit.
// The object store is content addressable meaning that the object id is derived
// from the hash of its content.
type Object interface {
	ID() string             // object id aka oid
	ObjectType() ObjectType // type of object blob | tree | commit
	Data() ObjectData       // contents of the object
	Marshal() []byte        // encode the object to bytes
}

// Contains the actual data of the object.
type ObjectData interface {
	fmt.Stringer            // string rep of object
	ObjectType() ObjectType // the type of object — blob | tree | commit
	Bytes() []byte          // the raw bytes of the object
}

func MarshalObjectData(objectData ObjectData) []byte {
	return getObjectBytes(objectData.ObjectType(), objectData.Bytes())
}

// Convert an object to its encoded bytes.
// The encoded bytes consist of a header + object's content.
// The header has the shape "{type} {length}\0".
func MarshalObject(object Object) []byte {
	return MarshalObjectData(object.Data())
}

func GetObjectID(objectData ObjectData) string {
	encoded := MarshalObjectData(objectData)
	hash := computeSha1Hash(encoded)
	return hash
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
