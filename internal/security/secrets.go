// security package gives small helpers for protecting ocpi tokens at rest
package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"io"
	"strings"
)

// AES-256-GCM needs 32-byte key, the key is loaded from configuration, never generated implicitly at startup, because the same key is needed to decrypt tokens after process restart.
const (
	KeySize  = 32
	HashSize = 32
)

// decoding an OCPI_ENCRYPTION_KEY value. The decoded key is to be 32 bytes
func ParseKey(encoded string) ([]byte, error) {
	encoded = strings.TrimSpace(encoded)
	if encoded == "" {
		return nil, fmt.Errorf("OCPI_ENCRYPTION_KEY is required when PostgreSQL persistence is enabled")
	}
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("OCPI_ENCRYPTION_KEY must be standard-base64 encoded: %w", err)
	}
	if len(key) != KeySize {
		return nil, fmt.Errorf("OCPI_ENCRYPTION_KEY must decode to exactly %d bytes", KeySize)
	}
	return key, nil
}

// encrypting plaintext with AES-256-GCM. The returned bytes contain the random nonce followed by the authenticated ciphertext
func Encrypt(key []byte, plaintext string) ([]byte, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("AES-256 key must contain exactly %d bytes", KeySize)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create AES cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create AES-GCM: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generate encryption nonce: %w", err)
	}
	// GCM authentication is detect both a wrong key and tampering, the nonce is random for each encryption
	sealed := gcm.Seal(nil, nonce, []byte(plaintext), nil)
	return append(nonce, sealed...), nil
}

// decrypting data produced by Encrypt
func Decrypt(key, ciphertext []byte) (string, error) {
	if len(key) != KeySize {
		return "", fmt.Errorf("AES-256 key must contain exactly %d bytes", KeySize)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("create AES cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create AES-GCM: %w", err)
	}
	if len(ciphertext) < gcm.NonceSize()+gcm.Overhead() {
		return "", fmt.Errorf("encrypted token is too short")
	}
	// encrypting prepends the nonce, so split the stored byte sequence before gcm.open
	nonce := ciphertext[:gcm.NonceSize()]
	sealed := ciphertext[gcm.NonceSize():]
	plaintext, err := gcm.Open(nil, nonce, sealed, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt token: %w", err)
	}
	return string(plaintext), nil
}

// this func giving a SHA-256 digest suitable for token verification without keeping original token in plaintext
func HashToken(token string) []byte {
	digest := sha256.Sum256([]byte(token))
	return digest[:]
}

// this func compares a token with working SHA-256 digest in constant time
func VerifyToken(token string, digest []byte) bool {
	if len(digest) != sha256.Size {
		return false
	}
	candidate := HashToken(token)
	return subtle.ConstantTimeCompare(candidate, digest) == 1
}
