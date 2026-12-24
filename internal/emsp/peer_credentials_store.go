package emsp

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"sync"

	"example.com/ocpi-poc/internal/credentials"
	"example.com/ocpi-poc/internal/models"
	"example.com/ocpi-poc/internal/security"
)

// storing credentials of a party that registers with this emsp. Both tokens are encrypted at rest, hashes are retained for integrity checks and Authorization validation after restart.
type PeerCredentialsPersistence interface {
	LoadEMSPPeerCredentials(ctx context.Context) (models.OCPICredentials, []byte, []byte, []byte, []byte, bool, error)
	SaveEMSPPeerCredentials(ctx context.Context, peer models.OCPICredentials, encryptedPeerToken, peerTokenHash, encryptedIssuedToken, issuedTokenHash []byte) error
	DeleteEMSPPeerCredentials(ctx context.Context) error
}

// maintaining emsp side of the symmetric ocpi credentials module. It is independent of the emsp outgoing registration state, which is stored in RuntimeState and emsp_registration.
type PeerCredentialsStore struct {
	mu              sync.RWMutex
	bootstrapToken  string
	peer            *models.OCPICredentials
	peerToken       string
	issuedToken     string
	issuedTokenHash []byte
	persistence     PeerCredentialsPersistence
	encryptionKey   []byte
}

// newpeerCredentialsStore makes an in memory incoming-peer store for emsp
func NewPeerCredentialsStore(bootstrapToken string) *PeerCredentialsStore {
	return &PeerCredentialsStore{bootstrapToken: strings.TrimSpace(bootstrapToken)}
}

// restoring emsp incoming peer registration. The same encryption key must be used on every restart.
func NewPersistentPeerCredentialsStore(ctx context.Context, persistence PeerCredentialsPersistence, encryptionKey []byte, bootstrapToken string) (*PeerCredentialsStore, error) {
	if persistence == nil {
		return nil, fmt.Errorf("eMSP peer Credentials persistence is nil")
	}
	if len(encryptionKey) != security.KeySize {
		return nil, fmt.Errorf("eMSP peer Credentials encryption key must contain exactly %d bytes", security.KeySize)
	}
	store := &PeerCredentialsStore{
		bootstrapToken: strings.TrimSpace(bootstrapToken),
		persistence:    persistence,
		encryptionKey:  append([]byte(nil), encryptionKey...),
	}
	peer, encryptedPeerToken, peerHash, encryptedIssuedToken, issuedHash, found, err := persistence.LoadEMSPPeerCredentials(ctx)
	if err != nil {
		return nil, fmt.Errorf("restore eMSP peer Credentials: %w", err)
	}
	if !found {
		return store, nil
	}
	if len(peerHash) != security.HashSize || len(issuedHash) != security.HashSize {
		return nil, fmt.Errorf("persisted eMSP peer token hashes are incomplete")
	}
	peerToken, err := security.Decrypt(encryptionKey, encryptedPeerToken)
	if err != nil {
		return nil, fmt.Errorf("decrypt persisted peer token: %w", err)
	}
	issuedToken, err := security.Decrypt(encryptionKey, encryptedIssuedToken)
	if err != nil {
		return nil, fmt.Errorf("decrypt persisted eMSP-issued token: %w", err)
	}
	if !security.VerifyToken(peerToken, peerHash) || !security.VerifyToken(issuedToken, issuedHash) {
		return nil, fmt.Errorf("persisted eMSP peer Credentials token integrity check failed")
	}
	peer.Token = peerToken
	if err := credentials.ValidatePeer(peer); err != nil {
		return nil, fmt.Errorf("persisted eMSP peer Credentials are invalid: %w", err)
	}
	store.peer = clonePeerCredentials(&peer)
	store.peerToken = peerToken
	store.issuedToken = issuedToken
	store.issuedTokenHash = append([]byte(nil), issuedHash...)
	return store, nil
}

// reporting whether a peer has completed registration with this emsp
func (s *PeerCredentialsStore) IsRegistered() bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.peer != nil && s.issuedToken != ""
}

// peer returns a defensive copy of party that registered with this emsp
func (s *PeerCredentialsStore) Peer() *models.OCPICredentials {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return clonePeerCredentials(s.peer)
}

// returning current token peer must use to access this emsp. Before registration it returns the bootstrap token.
func (s *PeerCredentialsStore) OwnToken() string {
	if s == nil {
		return ""
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.issuedToken != "" {
		return s.issuedToken
	}
	return s.bootstrapToken
}

// return the token this emsp received from its registering peer. It is intended for future outbound emsp to peer module calls
func (s *PeerCredentialsStore) PeerToken() string {
	if s == nil {
		return ""
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.peerToken
}

// validating a Token authorization header against token issued by this emsp. It intentionally does not accept the bootstrap token after registration.
func (s *PeerCredentialsStore) MatchesIssuedAuthorization(header string) bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	issuedToken := s.issuedToken
	issuedHash := append([]byte(nil), s.issuedTokenHash...)
	s.mu.RUnlock()
	raw, ok := decodeAuthorizationToken(header)
	if !ok {
		return false
	}
	if issuedToken != "" {
		return len(raw) == len(issuedToken) && subtle.ConstantTimeCompare([]byte(raw), []byte(issuedToken)) == 1
	}
	return security.VerifyToken(raw, issuedHash)
}

// accepting the bootstrap token only before a peer is registered, subsequent Credentials operations require the active issued token, matching the ocpi registration lifecycle
func (s *PeerCredentialsStore) AuthorizesCredentials(header string) bool {
	if s == nil {
		return false
	}
	if s.MatchesIssuedAuthorization(header) {
		return true
	}
	s.mu.RLock()
	registered := s.peer != nil
	bootstrap := s.bootstrapToken
	s.mu.RUnlock()
	if registered || bootstrap == "" {
		return false
	}
	raw, ok := decodeAuthorizationToken(header)
	return ok && len(raw) == len(bootstrap) && subtle.ConstantTimeCompare([]byte(raw), []byte(bootstrap)) == 1
}

// below func authorise bootstrap token before a peer registers and currently issued token afterwards.
// This retires the bootstrap token for emsp's inbound ocpi interfaces once the reverse credentials handshake ends.
func (s *PeerCredentialsStore) AuthorizesData(header string) bool {
	if s == nil {
		return false
	}
	if s.MatchesIssuedAuthorization(header) {
		return true
	}
	s.mu.RLock()
	registered := s.peer != nil
	bootstrap := s.bootstrapToken
	s.mu.RUnlock()
	if registered || bootstrap == "" {
		return false
	}
	raw, ok := decodeAuthorizationToken(header)
	return ok && len(raw) == len(bootstrap) && subtle.ConstantTimeCompare([]byte(raw), []byte(bootstrap)) == 1
}

// validating and allowing a peer before publishing new token in memory. It returns token the peer must use to access this emsp
func (s *PeerCredentialsStore) RegisterPeerContext(ctx context.Context, peer models.OCPICredentials, replace bool) (string, error) {
	if s == nil {
		return "", fmt.Errorf("eMSP peer Credentials store is not initialized")
	}
	if err := credentials.ValidatePeer(peer); err != nil {
		return "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !replace && s.peer != nil {
		return "", fmt.Errorf("peer is already registered")
	}
	if replace && s.peer == nil {
		return "", fmt.Errorf("peer is not registered")
	}
	issuedToken, err := credentials.GenerateToken()
	if err != nil {
		return "", fmt.Errorf("generate eMSP-issued token: %w", err)
	}
	peerCopy := clonePeerCredentials(&peer)
	if s.persistence != nil {
		// keeping peer and emsp issued tokens out of the json credentials record.
		// ciphertext is stored separately, hashes allow verification without decrypting.
		encryptedPeerToken, err := security.Encrypt(s.encryptionKey, peer.Token)
		if err != nil {
			return "", fmt.Errorf("encrypt peer token: %w", err)
		}
		encryptedIssuedToken, err := security.Encrypt(s.encryptionKey, issuedToken)
		if err != nil {
			return "", fmt.Errorf("encrypt eMSP-issued token: %w", err)
		}
		peerForStorage := *clonePeerCredentials(peerCopy)
		peerForStorage.Token = ""
		if err := s.persistence.SaveEMSPPeerCredentials(ctx, peerForStorage, encryptedPeerToken, security.HashToken(peer.Token), encryptedIssuedToken, security.HashToken(issuedToken)); err != nil {
			return "", fmt.Errorf("persist eMSP peer Credentials: %w", err)
		}
	}
	s.peer = peerCopy
	s.peerToken = peer.Token
	s.issuedToken = issuedToken
	s.issuedTokenHash = security.HashToken(issuedToken)
	return issuedToken, nil
}

// removing the incoming peer registration from PostgreSQL before memory
func (s *PeerCredentialsStore) DeletePeerContext(ctx context.Context) error {
	if s == nil {
		return fmt.Errorf("eMSP peer Credentials store is not initialized")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.persistence != nil {
		if err := s.persistence.DeleteEMSPPeerCredentials(ctx); err != nil {
			return fmt.Errorf("delete persisted eMSP peer Credentials: %w", err)
		}
	}
	s.peer = nil
	s.peerToken = ""
	s.issuedToken = ""
	s.issuedTokenHash = nil
	return nil
}

func decodeAuthorizationToken(header string) (string, bool) {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Token") {
		return "", false
	}
	raw, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return "", false
	}
	return string(raw), true
}

func clonePeerCredentials(peer *models.OCPICredentials) *models.OCPICredentials {
	if peer == nil {
		return nil
	}
	copy := *peer
	copy.Roles = append([]models.OCPIRole(nil), peer.Roles...)
	return &copy
}
