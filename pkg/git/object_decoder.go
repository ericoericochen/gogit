package git

import "io"

type ObjectDecoder struct {
	r io.ReadSeeker
}

func NewObjectDecoder(r io.ReadSeeker) *ObjectDecoder {
	return &ObjectDecoder{r: r}
}

func (od *ObjectDecoder) Decode(oid string) (Object, error) {
	return nil, nil
}
