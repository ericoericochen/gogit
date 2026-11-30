package gogit

import (
	"crypto/sha1"
	"encoding/hex"
)

func computeSha1Hash(b []byte) string {
	hash := sha1.Sum(b)
	s := hex.EncodeToString(hash[:])
	return s
}
