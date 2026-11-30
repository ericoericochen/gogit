package gogit

type Object interface {
	ID() string
	Type() string
	Bytes() []byte
}
