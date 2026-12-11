package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

// HashToken returns the hex-encoded SHA-256 digest of token.
// Refresh tokens are stored and looked up by this digest, never in raw form.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// MustGenerateRandomHex32 creates a cryptographically secure 32-byte
// random value encoded as a hex string (64 characters).
// Panics if the random source fails.
func MustGenerateRandomHex32() string {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(bytes)
}
