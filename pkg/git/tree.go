package git

import (
	"bytes"
	"encoding/hex"
	"fmt"
)

// A tree represents a directory. It points to blobs (files) and other
// trees (sub directories)
type Tree interface {
	Object
	TreeData() *TreeData
}

type TreeData struct {
	Entries []TreeEntry
}

// Entry in the tree. Points to a blob or a tree.
// Contains the file or directory name, its permissions, object type (blob | tree),
// and the object id.
type TreeEntry struct {
	Mode       FileMode
	ObjectType ObjectType
	ObjectID   string
	Name       string
}

func (t *TreeData) ObjectType() ObjectType {
	return TreeType
}

func (t *TreeData) Bytes() []byte {
	var buf bytes.Buffer

	for _, entry := range t.Entries {
		buf.Write([]byte(fmt.Sprintf("%o %v\x00", entry.Mode, entry.Name)))
		hash, _ := hex.DecodeString(entry.ObjectID)
		buf.Write(hash)
	}

	return buf.Bytes()
}

func (t *TreeData) String() string {
	s := ""
	numEntries := len(t.Entries)
	for i, entry := range t.Entries {
		s += fmt.Sprintf("%o %v %v\t%v", entry.Mode, entry.ObjectType, entry.ObjectID, entry.Name)
		if i != numEntries-1 {
			s += "\n"
		}
	}
	return s
}

// Implementation of Tree
type gitTree struct {
	id   string
	data *TreeData
}

func (t *gitTree) ID() string {
	return t.id
}

func (t *gitTree) ObjectType() ObjectType {
	return t.Data().ObjectType()
}

func (t *gitTree) Data() ObjectData {
	return t.data
}

func (t *gitTree) TreeData() *TreeData {
	return t.data
}

func (t *gitTree) Marshal() []byte {
	return getObjectBytes(t.ObjectType(), t.Data().Bytes())
}

func NewTree(treeData *TreeData) Tree {
	objectID := GetObjectID(treeData)
	return NewVerifiedTree(objectID, treeData)
}

func NewVerifiedTree(oid string, treeData *TreeData) Tree {
	return &gitTree{
		id:   oid,
		data: treeData,
	}
}
