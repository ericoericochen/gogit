package gogit

import "fmt"

// A tree represents a directory. It points to blobs (files) and other
// trees (sub directories)
type Tree interface {
	Object
	Objects() []TreeObjectRef
}

// A child pointer in the tree. Points to a blob or another tree.
type TreeObjectRef struct {
	Permission string     // 100644, 100755, 040000
	ObjectType ObjectType // must be blob or tree
	ObjectID   string     // object id
	Name       string     // name of the file or directory
}

type treeObject struct {
	id      string
	objects []TreeObjectRef
}

func (t *treeObject) ID() string {
	return t.id
}

func (t *treeObject) ObjectType() ObjectType {
	return TreeType
}

func (t *treeObject) Objects() []TreeObjectRef {
	return t.objects
}

func (t *treeObject) String() string {
	s := ""
	for i, object := range t.objects {
		s += fmt.Sprintf("%v %v %v    %v", object.Permission, object.ObjectType, object.ObjectID, object.Name)
		if i != len(t.objects)-1 {
			s += "\n"
		}
	}
	return s
}

func (t *treeObject) Bytes() []byte {
	return []byte(t.String())
}

func NewTree(objects []TreeObjectRef) Tree {
	tree := &treeObject{
		objects: objects,
	}
	objectID := computeObjectID(TreeType, tree.Bytes())
	tree.id = objectID
	return tree
}

func NewVerifiedTree(objectID string, objects []TreeObjectRef) Tree {
	return &treeObject{
		id:      objectID,
		objects: objects,
	}
}
