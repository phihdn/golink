// Package random generates random strings, such as passwords and short link codes.
package random

import (
	"crypto/rand"
	"math/big"
)

// Charset is the set of characters String picks from.
const Charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

type Generator interface {
	// String returns a random string of length characters from Charset.
	String(length int) (string, error)
}

type generator struct{}

// New returns a Generator backed by crypto/rand, which is safe for concurrent
// use and cannot be predicted from the time it was seeded.
func New() Generator {
	return &generator{}
}

func (g *generator) String(length int) (string, error) {
	s := make([]byte, length)

	for i := range length {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(Charset))))
		if err != nil {
			return "", err
		}

		s[i] = Charset[n.Int64()]
	}

	return string(s), nil
}
