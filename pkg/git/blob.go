package git

// Blob contains the file bytes.
type Blob interface {
	Object
	BlobData() *BlobData
}

type BlobData struct {
	Data []byte
}

func (bd *BlobData) ObjectType() ObjectType {
	return BlobType
}

func (bd *BlobData) Bytes() []byte {
	return bd.Data
}

func (bd *BlobData) String() string {
	return string(bd.Bytes())
}

// Implementation of Blob
type gitBlob struct {
	id   string
	data *BlobData
}

func (b *gitBlob) ID() string {
	return b.id
}

func (b *gitBlob) ObjectType() ObjectType {
	return b.Data().ObjectType()
}

func (b *gitBlob) Data() ObjectData {
	return b.data
}

func (b *gitBlob) BlobData() *BlobData {
	return b.data
}

func (b *gitBlob) Marshal() []byte {
	return getObjectBytes(b.ObjectType(), b.Data().Bytes())
}

func NewBlob(blobData *BlobData) Blob {
	oid := GetObjectID(blobData)
	return NewVerifiedBlob(oid, blobData)
}

func NewVerifiedBlob(oid string, blobData *BlobData) Blob {
	return &gitBlob{
		id:   oid,
		data: blobData,
	}
}

// Decoder
type BlobDecoder struct {
	b []byte
}

func NewBlobDecoder(b []byte) *BlobDecoder {
	return &BlobDecoder{b: b}
}

func (bd *BlobDecoder) Decode(oid string) (Blob, error) {
	return NewVerifiedBlob(oid, &BlobData{Data: bd.b}), nil
}
