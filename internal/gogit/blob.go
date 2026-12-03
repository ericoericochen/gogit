package gogit

// Blob contains the file bytes.
type Blob interface {
	Object
}

type blobObject struct {
	id    string
	bytes []byte
}

func (b *blobObject) ID() string {
	return b.id
}

func (b *blobObject) ObjectType() ObjectType {
	return BlobType
}

func (b *blobObject) Bytes() []byte {
	return b.bytes
}

func (b *blobObject) String() string {
	return string(b.bytes)
}

func NewBlob(bytes []byte) Blob {
	objectID := computeObjectID(BlobType, bytes)
	return NewVerifiedBlob(objectID, bytes)
}

func NewVerifiedBlob(objectId string, bytes []byte) Blob {
	return &blobObject{
		id:    objectId,
		bytes: bytes,
	}
}
