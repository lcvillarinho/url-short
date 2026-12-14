// Package code generates short random codes for URL shortening.
package code

import (
	"crypto/rand"
	"fmt"
)

const (
	// Alphabet is the base62 character set (0-9, A-Z, a-z).
	Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	// DefaultLength is the generated code length.
	DefaultLength = 7
)

// Generate returns a random base62 code of the given length using crypto/rand.
// It retries with rejection sampling to avoid modulo bias.
func Generate(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("code: length must be positive, got %d", length)
	}
	const (
		maxByte  = 256
		alphabet = len(Alphabet)
		// largest multiple of alphabet size that fits in a byte
		maxValid = byte(maxByte - (maxByte % alphabet))
	)
	buf := make([]byte, length)
	for i := 0; i < length; i++ {
		var b [1]byte
		for {
			if _, err := rand.Read(b[:]); err != nil {
				return "", fmt.Errorf("code: failed to read random bytes: %w", err)
			}
			if b[0] < maxValid {
				break
			}
		}
		buf[i] = Alphabet[int(b[0])%alphabet]
	}
	return string(buf), nil
}

// Default generates a code of DefaultLength.
func Default() (string, error) {
	return Generate(DefaultLength)
}
