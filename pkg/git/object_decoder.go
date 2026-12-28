package git

type ObjectDecoder struct {
	b []byte
}

func NewObjectDecoder(b []byte) *ObjectDecoder {
	return &ObjectDecoder{b: b}
}

func (od *ObjectDecoder) Decode(oid string) (Object, error) {
	return nil, nil
}
