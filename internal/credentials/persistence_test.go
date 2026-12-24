package credentials

import (
	"context"
	"encoding/base64"
	"testing"

	"example.com/ocpi-poc/internal/security"
)

type fakeTokenPersistence struct {
	peer         Credentials
	peerCipher   []byte
	issuedCipher []byte
	issuedHash   []byte
	found        bool
	deleted      bool
}

func (f *fakeTokenPersistence) LoadCPOTokenState(context.Context) (Credentials, []byte, []byte, []byte, bool, error) {
	return f.peer, append([]byte(nil), f.peerCipher...), append([]byte(nil), f.issuedCipher...), append([]byte(nil), f.issuedHash...), f.found, nil
}

func (f *fakeTokenPersistence) SaveCPOTokenState(_ context.Context, peer Credentials, encryptedPeerToken, encryptedIssuedToken, issuedTokenHash []byte) error {
	f.peer = peer
	f.peerCipher = append([]byte(nil), encryptedPeerToken...)
	f.issuedCipher = append([]byte(nil), encryptedIssuedToken...)
	f.issuedHash = append([]byte(nil), issuedTokenHash...)
	f.found = true
	return nil
}

func (f *fakeTokenPersistence) DeleteCPOTokenState(context.Context) error {
	f.peer = Credentials{}
	f.peerCipher = nil
	f.issuedCipher = nil
	f.issuedHash = nil
	f.found = false
	f.deleted = true
	return nil
}

func TestPersistentTokenStoreRestoresPeerAndIssuedTokenHash(t *testing.T) {
	ctx := context.Background()
	key := make([]byte, security.KeySize)
	for i := range key {
		key[i] = byte(i + 1)
	}
	persistence := &fakeTokenPersistence{}
	store, err := NewPersistentTokenStore(ctx, persistence, key)
	if err != nil {
		t.Fatalf("NewPersistentTokenStore: %v", err)
	}

	peer := validTestCredentials()
	issuedToken, err := store.GenerateAndRememberContext(ctx, peer, Party{CountryCode: "IN", PartyID: "MSP"})
	if err != nil {
		t.Fatalf("GenerateAndRememberContext: %v", err)
	}
	if !persistence.found {
		t.Fatal("registration was not persisted")
	}
	if persistence.peer.Token != "" {
		t.Fatal("peer token was persisted in plaintext JSON data")
	}
	if len(persistence.peerCipher) == 0 {
		t.Fatal("encrypted peer token was not persisted")
	}
	if len(persistence.issuedCipher) == 0 || string(persistence.issuedCipher) == issuedToken {
		t.Fatal("CPO-issued token was not stored as ciphertext")
	}
	if !security.VerifyToken(issuedToken, persistence.issuedHash) {
		t.Fatal("persisted issued-token hash does not match generated token")
	}

	restored, err := NewPersistentTokenStore(ctx, persistence, key)
	if err != nil {
		t.Fatalf("restore NewPersistentTokenStore: %v", err)
	}
	if !restored.IsRegistered() {
		t.Fatal("restored store is not marked registered")
	}
	if !restored.MatchesIssuedToken(issuedToken) {
		t.Fatal("restored store does not recognize the issued token")
	}
	if restored.MatchesIssuedToken("wrong-token") {
		t.Fatal("restored store accepted an incorrect issued token")
	}
	if restored.Peer() == nil || restored.Peer().Token != peer.Token {
		t.Fatal("restored peer token was not decrypted correctly")
	}
	if restored.PeerToken() != issuedToken {
		t.Fatal("restored store did not recover the encrypted CPO-issued token")
	}
	if !restored.MatchesIssuedAuthorization("Token " + base64.StdEncoding.EncodeToString([]byte(issuedToken))) {
		t.Fatal("restored store rejected a valid OCPI Authorization header")
	}
}

func TestPersistentTokenStoreDeleteRemovesDatabaseState(t *testing.T) {
	persistence := &fakeTokenPersistence{found: false}
	key := make([]byte, security.KeySize)
	store, err := NewPersistentTokenStore(context.Background(), persistence, key)
	if err != nil {
		t.Fatalf("NewPersistentTokenStore: %v", err)
	}
	if err := store.DeletePersisted(context.Background()); err != nil {
		t.Fatalf("DeletePersisted: %v", err)
	}
	if !persistence.deleted {
		t.Fatal("persistent registration was not deleted")
	}
	if store.IsRegistered() {
		t.Fatal("store remains registered after deletion")
	}
}

func TestNewPersistentTokenStoreRejectsWrongEncryptionKeySize(t *testing.T) {
	_, err := NewPersistentTokenStore(context.Background(), &fakeTokenPersistence{}, []byte("short"))
	if err == nil {
		t.Fatal("expected invalid encryption key to be rejected")
	}
}

func TestPersistentTokenStoreRestoresLegacyHashOnlyRegistration(t *testing.T) {
	ctx := context.Background()
	key := make([]byte, security.KeySize)
	for i := range key {
		key[i] = byte(i + 1)
	}
	issuedToken := "legacy-issued-token"
	peer := validTestCredentials()
	peer.Token = ""
	peerCipher, err := security.Encrypt(key, "legacy-peer-token")
	if err != nil {
		t.Fatal(err)
	}
	persistence := &fakeTokenPersistence{
		peer:       peer,
		peerCipher: peerCipher,
		issuedHash: security.HashToken(issuedToken),
		found:      true,
	}
	restored, err := NewPersistentTokenStore(ctx, persistence, key)
	if err != nil {
		t.Fatalf("restore legacy registration: %v", err)
	}
	if !restored.IsRegistered() || !restored.MatchesIssuedToken(issuedToken) {
		t.Fatal("legacy hash-only registration should remain active for authentication")
	}
	if restored.PeerToken() != "" {
		t.Fatal("legacy registration unexpectedly recovered a token that was never encrypted")
	}
}
