// Package auth owns the Owner password, the sessions and the login throttle of
// an Instance (A-8, P-17). internal/app starts it and internal/httpapi uses its
// handlers; the package itself knows no HTTP route.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"

	"golang.org/x/crypto/argon2"
)

// argon2id parameters of A-8: t=2, m=19 MiB (19456 KiB for the library), p=1,
// a 32-byte key.
const (
	argon2Time    = 2
	argon2Memory  = 19 * 1024
	argon2Threads = 1
	argon2KeyLen  = 32
)

// Fingerprint returns argon2id(password, salt) with the A-8 parameters. The
// result is the value of settings.password_fingerprint, stored base64.
func Fingerprint(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, argon2Time, argon2Memory, argon2Threads, argon2KeyLen)
}

// newToken returns 32 random bytes from crypto/rand, the session token of A-8.
func newToken() ([]byte, error) {
	token := make([]byte, sessionTokenBytes)

	if _, err := rand.Read(token); err != nil {
		return nil, err
	}

	return token, nil
}

// hashToken is the SHA-256 the sessions table stores instead of the token.
func hashToken(token []byte) []byte {
	sum := sha256.Sum256(token)

	return sum[:]
}

// encodeToken and decodeToken are the base64url form of the cookie value, 43
// characters for a 32-byte token.
func encodeToken(token []byte) string {
	return base64.RawURLEncoding.EncodeToString(token)
}

func decodeToken(value string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(value)
}
