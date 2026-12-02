package gogit

import (
	"cmp"
	"slices"
)

type Tree interface {
	ByteSequence
	Objects() []TreeObjectRef
}

// A child pointer in the tree. Points to a blob or another tree.
type TreeObjectRef struct {
	Permission string
	ObjectType ObjectType
	ObjectID   string
	Name       string
}

type gogitTree struct {
	objects []TreeObjectRef
}

func (t *gogitTree) Objects() []TreeObjectRef {
	return t.objects
}

func (t *gogitTree) string() string {
	s := ""
	// for _, object := range t.objects {

	// }
	return s
}

func (t *gogitTree) Bytes() []byte {
	return []byte(t.string())
}

func (t *gogitTree) Len() int {
	return 0
}

func newTree(objects []TreeObjectRef) Tree {
	objects = slices.Clone(objects)
	slices.SortFunc(objects, func(a, b TreeObjectRef) int {
		return cmp.Compare(a.Name, b.Name)
	})
	tree := &gogitTree{objects: objects}
	return tree
}
