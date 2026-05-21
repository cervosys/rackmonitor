package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

const keyPrefix = "rtm_live_"
const keyBodyLen = 32 // random bytes → 64 hex chars

// GenerateAPIKey creates a new random API key in the format rtm_live_<64hex>.
// Returns the plaintext key and its SHA-256 hash (for storage).
func GenerateAPIKey() (plaintext, hash string, err error) {
	buf := make([]byte, keyBodyLen)
	if _, err = rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("crypto: rand.Read: %w", err)
	}
	plaintext = keyPrefix + hex.EncodeToString(buf)
	hash = HashAPIKey(plaintext)
	return plaintext, hash, nil
}

// HashAPIKey returns the SHA-256 hex digest of the given key.
func HashAPIKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// KeyPrefix returns the first 12 characters of the key for display.
func KeyPrefix(key string) string {
	if len(key) < 12 {
		return key
	}
	return key[:12]
}

// HashPassword hashes a plaintext password using bcrypt.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("crypto: bcrypt hash: %w", err)
	}
	return string(hash), nil
}

// CheckPassword compares a plaintext password against a bcrypt hash.
// Returns nil on match, error otherwise.
func CheckPassword(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
