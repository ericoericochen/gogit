package gogit

type Tree interface {
	ByteSequence
	Objects() []TreeObjectRef
}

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
	return ""
}
