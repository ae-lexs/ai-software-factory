//go:build skilleval

package seal

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
)

// Signer signs messages. The zero value has no key and is not valid: get one
// from NewSigner.
type Signer struct {
	key []byte
}

// NewSigner returns a Signer that signs with key.
func NewSigner(key []byte) (*Signer, error) {
	if len(key) < 32 {
		return nil, errors.New("key is shorter than 32 bytes")
	}
	return &Signer{key: append([]byte(nil), key...)}, nil
}

// Sign gives the signature of msg.
func (s *Signer) Sign(msg []byte) []byte {
	m := hmac.New(sha256.New, s.key)
	m.Write(msg)
	return m.Sum(nil)
}
