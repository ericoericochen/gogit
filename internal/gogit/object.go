package gogit

import (
	"bytes"
	"fmt"
)

type ObjectType string

const (
	ObjectTypeBlob ObjectType = "blob"
)

// An immutable object in the repository. It can be a blob, tree, or commit.
// The object store is content addressable meaning that the object id is derived
// from the hash of its content. The Bytes() method returns the bytes of the blob, tree
// or commit without the header.
type Object interface {
	ByteSequence
	ID() string
	ObjectType() ObjectType
	Blob() Blob
}

// Implementation of Object interface
type gogitObject struct {
	id         string
	objectType ObjectType
	blob       Blob
}

func (o *gogitObject) ID() string {
	return o.id
}

func (o *gogitObject) ObjectType() ObjectType {
	return o.objectType
}

func (o *gogitObject) Blob() Blob {
	return o.blob
}

func (o *gogitObject) Bytes() []byte {
	object := o.internalObject()
	return object.Bytes()
}

func (o *gogitObject) Len() int {
	object := o.internalObject()
	return object.Len()
}

func (o *gogitObject) internalObject() ByteSequence {
	var object ByteSequence
	switch o.objectType {
	case ObjectTypeBlob:
		{
			object = o.blob
		}
	}
	return object
}

func NewBlobObject(b []byte) Object {
	// compute object id
	blob := newBlob(b)
	objectID := computeObjectID(ObjectTypeBlob, blob)
	object := &gogitObject{
		id:         objectID,
		objectType: ObjectTypeBlob,
		blob:       blob,
	}
	return object
}

func getObjectBytes(objectType ObjectType, object ByteSequence) []byte {
	var b bytes.Buffer
	header := fmt.Sprintf("%v %v\x00", string(objectType), object.Len())
	b.Write([]byte(header))
	b.Write(object.Bytes())
	return b.Bytes()
}

func computeObjectID(objectType ObjectType, object ByteSequence) string {
	return computeSha1Hash(getObjectBytes(objectType, object))
}
