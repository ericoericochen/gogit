package gogit

type ByteSequence interface {
	Bytes() []byte
	Len() int
}
