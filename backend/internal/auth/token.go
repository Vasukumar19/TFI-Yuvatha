package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

// GenerateSessionToken creates a 256-bit CSPRNG opaque token and its SHA-256 hash.
// Only the hash is ever persisted in PostgreSQL.
func GenerateSessionToken() (raw string, hash []byte, err error) {
	var buf [32]byte
	if _, err = rand.Read(buf[:]); err != nil {
		return "", nil, err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf[:])
	sum := sha256.Sum256([]byte(raw))
	return raw, sum[:], nil
}

func HashSessionToken(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}