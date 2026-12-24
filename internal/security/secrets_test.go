package security

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestParseKeyRequiresBase64Encoded32Bytes(t *testing.T) {
	want := bytes.Repeat([]byte{0x42}, KeySize)
	got, err := ParseKey(base64.StdEncoding.EncodeToString(want))
	if err != nil {
		t.Fatalf("ParseKey returned error: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("ParseKey returned unexpected key bytes")
	}
	if _, err := ParseKey("not-base64"); err == nil {
		t.Fatal("expected invalid base64 key to be rejected")
	}
	if _, err := ParseKey(base64.StdEncoding.EncodeToString([]byte("too short"))); err == nil {
		t.Fatal("expected short key to be rejected")
	}
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	key := bytes.Repeat([]byte{0x13}, KeySize)
	ciphertext, err := Encrypt(key, "registered-ocpi-token")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if bytes.Contains(ciphertext, []byte("registered-ocpi-token")) {
		t.Fatal("ciphertext contains plaintext token")
	}
	got, err := Decrypt(key, ciphertext)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if got != "registered-ocpi-token" {
		t.Fatalf("Decrypt returned %q", got)
	}
	wrongKey := bytes.Repeat([]byte{0x14}, KeySize)
	if _, err := Decrypt(wrongKey, ciphertext); err == nil {
		t.Fatal("expected decryption with wrong key to fail")
	}
}
func TestVerifyToken(t *testing.T) {
	digest := HashToken("token-value")
	if !VerifyToken("token-value", digest) {
		t.Fatal("expected matching token to verify")
	}
	if VerifyToken("different-token", digest) {
		t.Fatal("unexpected token verified")
	}
}
