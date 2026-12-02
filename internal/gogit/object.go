package gogit

import (
	"bytes"
	"fmt"
)

type ObjectType string

const (
	ObjectTypeBlob ObjectType = "blob"
	ObjectTypeTree ObjectType = "tree"
)

// An immutable object in the repository. It can be a blob, tree, or commit.
// The object store is content addressable meaning that the object id is derived
// from the hash of its content.
type Object interface {
	// Bytes() returns the underlying bytes of the object stripped of the header
	// Len() returns the length of bytes
	ByteSequence
	fmt.Stringer
	ID() string
	ObjectType() ObjectType
	Blob() Blob
	Tree() Tree
}

// Implementation of Object interface
type gogitObject struct {
	id         string
	objectType ObjectType
	blob       Blob
	tree       Tree
}

// Public Methods
func (o *gogitObject) ID() string {
	return o.id
}

func (o *gogitObject) ObjectType() ObjectType {
	return o.objectType
}

func (o *gogitObject) Blob() Blob {
	return o.blob
}

func (o *gogitObject) Tree() Tree {
	return o.tree
}

func (o *gogitObject) Bytes() []byte {
	object := o.internalObject()
	return object.Bytes()
}

func (o *gogitObject) String() string {
	if o.objectType == ObjectTypeBlob {
		return o.Blob().String()
	}
	return ""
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

	case ObjectTypeTree:
		{
			object = o.tree
		}
	}
	return object
}

func NewBlobObject(id string, blob Blob) Object {
	if blob == nil {
		panic("blob cannot be nil")
	}
	object := &gogitObject{
		id:         id,
		objectType: ObjectTypeBlob,
		blob:       blob,
	}
	return object
}

func NewBlobObjectFromBytes(b []byte) Object {
	// compute object id
	blob := newBlob(b)
	objectID := computeObjectID(ObjectTypeBlob, blob)
	object := NewBlobObject(objectID, blob)
	return object
}

// Constructors
func NewTreeObject(tree Tree, objectID *string) Object {
	if objectID == nil {
		id := computeObjectID(ObjectTypeTree, tree)
		objectID = &id
	}
	object := &gogitObject{
		id:         *objectID,
		objectType: ObjectTypeTree,
		tree:       tree,
	}
	return object
}

// Convert an object to its encoded bytes.
// The encoded bytes consist of a header + object's content.
// The header has the shape "{type} {length}\0".
func marshalObject(object Object) []byte {
	return getObjectBytes(object.ObjectType(), object)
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
