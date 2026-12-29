package git

import (
	"errors"
	"io"
	"strconv"
)

type ObjectDecoder struct {
	r io.ReadSeeker
}

var MalformedObjectError = errors.New("Malformed Object Error")

func NewObjectDecoder(r io.ReadSeeker) *ObjectDecoder {
	return &ObjectDecoder{r: r}
}

func (od *ObjectDecoder) Decode(oid string) (Object, error) {
	objectType, err := od.readObjectType()
	if err != nil {
		return nil, err
	}

	if !IsObjectType(objectType) {
		return nil, MalformedObjectError
	}

	objectBytes, err := od.readObjectBytes()
	if err != nil {
		return nil, MalformedObjectError
	}

	var object Object
	if objectType == BlobType {
		decoder := NewBlobDecoder(objectBytes)
		object, err = decoder.Decode(oid)
	} else if objectType == TreeType {
		decoder := NewTreeDecoder(objectBytes)
		object, err = decoder.Decode(oid)
	} else if objectType == CommitType {
		decoder := NewCommitDecoder(objectBytes)
		object, err = decoder.Decode(oid)
	}
	if err != nil {
		return nil, err
	}
	return object, nil
}

func (od *ObjectDecoder) readObjectType() (ObjectType, error) {
	objectTypeBytes := []byte{}
	buf := make([]byte, 1)

	for {
		n, err := od.r.Read(buf)
		if err != nil {
			return "", err
		}
		if n > 0 && string(buf[0]) == " " {
			break
		}
		objectTypeBytes = append(objectTypeBytes, buf[0])
	}

	objectType := ObjectType(objectTypeBytes)
	return objectType, nil
}

func (od *ObjectDecoder) readObjectBytes() ([]byte, error) {
	lengthStr := ""
	buf := make([]byte, 1)
	for {
		n, err := od.r.Read(buf)
		if err != nil {
			return nil, err
		}
		// encounter nil byte, exit loop
		if n > 0 && buf[0] == 0 {
			break
		}
		lengthStr += string(buf[0])
	}

	length, err := strconv.Atoi(lengthStr)
	if err != nil {
		return nil, err
	}

	b := make([]byte, length)
	n, err := od.r.Read(b)
	if err != nil {
		return nil, err
	}
	if n != length {
		return nil, MalformedObjectError
	}

	return b, nil
}
