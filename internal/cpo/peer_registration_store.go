package cpo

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

// Below func stores cpo initiated registration with an emsp. Both tokens encrypted at rest, i see SHA-256 hashes support integrity checks
type PeerRegistrationPersistence interface {
	LoadCPOSenderRegistration(ctx context.Context) (models.OCPICredentials, []byte, []byte, []byte, []byte, []byte, []byte, bool, bool, error)
	SaveCPOSenderPending(ctx context.Context, peer models.OCPICredentials, sentTokenCiphertext, sentTokenHash []byte) error
	CompleteCPOSenderRegistration(ctx context.Context, peer models.OCPICredentials, peerTokenCiphertext, peerTokenHash []byte) error
	SaveCPOSenderPendingRotation(ctx context.Context, sentTokenCiphertext, sentTokenHash []byte) error
	CompleteCPOSenderRotation(ctx context.Context, peer models.OCPICredentials, peerTokenCiphertext, peerTokenHash []byte) error
	ClearCPOSenderPendingRotation(ctx context.Context) error
	DeleteCPOSenderRegistration(ctx context.Context) error
}

// this func keeps cpo token sent to emsp and the token returned by emsp.
// The first one authenticates emsp requests to this cpo and other one authenticates cpo requests to emsp
type PeerRegistrationStore struct {
	mu                   sync.RWMutex
	sentToken            string
	peerToken            string
	peer                 *models.OCPICredentials
	persistence          PeerRegistrationPersistence
	encryptionKey        []byte
	sentTokenHash        []byte
	peerTokenHash        []byte
	pendingSentToken     string
	pendingSentTokenHash []byte
}

// this creates in memory store for local tests
func NewPeerRegistrationStore() *PeerRegistrationStore {
	return &PeerRegistrationStore{}
}

// this func restores the cpo started registration from database. The supplied aes key should match the key used whentokens were stored.
func NewPersistentPeerRegistrationStore(ctx context.Context, persistence PeerRegistrationPersistence, encryptionKey []byte) (*PeerRegistrationStore, error) {
	if persistence == nil {
		return nil, fmt.Errorf("CPO-to-eMSP registration persistence is nil")
	}
	if len(encryptionKey) != security.KeySize {
		return nil, fmt.Errorf("CPO-to-eMSP registration encryption key must contain exactly %d bytes", security.KeySize)
	}
	store := &PeerRegistrationStore{persistence: persistence, encryptionKey: append([]byte(nil), encryptionKey...)}
	peer, sentCiphertext, sentHash, peerCiphertext, peerHash, pendingCiphertext, pendingHash, registered, found, err := persistence.LoadCPOSenderRegistration(ctx)
	if err != nil {
		return nil, fmt.Errorf("restore CPO-to-eMSP registration: %w", err)
	}
	if !found {
		return store, nil
	}
	if len(sentHash) != security.HashSize {
		return nil, fmt.Errorf("persisted CPO sender token hash is incomplete")
	}
	sentToken, err := security.Decrypt(encryptionKey, sentCiphertext)
	if err != nil {
		return nil, fmt.Errorf("decrypt persisted CPO sender token: %w", err)
	}
	if !security.VerifyToken(sentToken, sentHash) {
		return nil, fmt.Errorf("persisted CPO sender token integrity check failed")
	}
	store.sentToken = sentToken
	store.sentTokenHash = append([]byte(nil), sentHash...)
	if len(pendingCiphertext) > 0 || len(pendingHash) > 0 {
		if len(pendingCiphertext) == 0 || len(pendingHash) != security.HashSize {
			return nil, fmt.Errorf("persisted pending CPO token rotation is incomplete")
		}
		pendingToken, err := security.Decrypt(encryptionKey, pendingCiphertext)
		if err != nil {
			return nil, fmt.Errorf("decrypt persisted pending CPO token: %w", err)
		}
		if !security.VerifyToken(pendingToken, pendingHash) {
			return nil, fmt.Errorf("persisted pending CPO token integrity check failed")
		}
		store.pendingSentToken = pendingToken
		store.pendingSentTokenHash = append([]byte(nil), pendingHash...)
	}
	if registered {
		if len(peerHash) != security.HashSize {
			return nil, fmt.Errorf("persisted eMSP token hash is incomplete")
		}
		peerToken, err := security.Decrypt(encryptionKey, peerCiphertext)
		if err != nil {
			return nil, fmt.Errorf("decrypt persisted eMSP token: %w", err)
		}
		if !security.VerifyToken(peerToken, peerHash) {
			return nil, fmt.Errorf("persisted eMSP token integrity check failed")
		}
		peer.Token = peerToken
		if err := credentials.ValidatePeer(peer); err != nil {
			return nil, fmt.Errorf("persisted eMSP Credentials are invalid: %w", err)
		}
		store.peerToken = peerToken
		store.peerTokenHash = append([]byte(nil), peerHash...)
		store.peer = cloneCredentials(&peer)
	}
	return store, nil
}

// this creates and continues po token before it is sent to emsp. It should available to cpo authentication while emsp corrects the cpo's version& version details during Post handshake
func (s *PeerRegistrationStore) PrepareSentToken(ctx context.Context, peerVersionURL string) (string, error) {
	if s == nil {
		return "", fmt.Errorf("CPO peer registration store is nil")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sentToken != "" {
		return s.sentToken, nil
	}
	token, err := credentials.GenerateToken()
	if err != nil {
		return "", err
	}
	hash := security.HashToken(token)
	if s.persistence != nil {
		ciphertext, err := security.Encrypt(s.encryptionKey, token)
		if err != nil {
			return "", fmt.Errorf("encrypt CPO sender token: %w", err)
		}
		peer := models.OCPICredentials{URL: strings.TrimSpace(peerVersionURL)}
		if err := s.persistence.SaveCPOSenderPending(ctx, peer, ciphertext, hash); err != nil {
			return "", fmt.Errorf("persist pending CPO sender token: %w", err)
		}
	}
	s.sentToken = token
	s.sentTokenHash = hash
	return token, nil
}

// complete func is storring token returned by emsp after success registration
func (s *PeerRegistrationStore) Complete(ctx context.Context, peer models.OCPICredentials) error {
	if s == nil {
		return fmt.Errorf("CPO peer registration store is nil")
	}
	if err := credentials.ValidatePeer(peer); err != nil {
		return fmt.Errorf("validate eMSP Credentials response: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sentToken == "" {
		return fmt.Errorf("CPO sender token has not been prepared")
	}
	if s.pendingSentToken != "" {
		return fmt.Errorf("cannot refresh peer Credentials while a CPO token rotation is pending")
	}
	if s.persistence != nil {
		ciphertext, err := security.Encrypt(s.encryptionKey, peer.Token)
		if err != nil {
			return fmt.Errorf("encrypt eMSP-issued token: %w", err)
		}
		peerForStorage := cloneCredentials(&peer)
		peerForStorage.Token = ""
		if err := s.persistence.CompleteCPOSenderRegistration(ctx, *peerForStorage, ciphertext, security.HashToken(peer.Token)); err != nil {
			return fmt.Errorf("persist completed CPO-to-eMSP registration: %w", err)
		}
	}
	s.peerToken = peer.Token
	s.peerTokenHash = security.HashToken(peer.Token)
	s.peer = cloneCredentials(&peer)
	return nil
}

// SentToken func outputs the token sent by cpo to its registerd emsp.
func (s *PeerRegistrationStore) SentToken() string {
	if s == nil {
		return ""
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sentToken
}

// this func creates and continues a replacement CPO token before Put.
// during peer discovery, cpo accepts both the active and pending token, so emsp can correct the new token before committing rotation.
func (s *PeerRegistrationStore) PrepareSentTokenRotation(ctx context.Context) (string, error) {
	if s == nil {
		return "", fmt.Errorf("CPO peer registration store is nil")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sentToken == "" || s.peerToken == "" || s.peer == nil {
		return "", fmt.Errorf("CPO-to-eMSP registration is not complete")
	}
	if s.pendingSentToken != "" {
		return s.pendingSentToken, nil
	}
	token, err := credentials.GenerateToken()
	if err != nil {
		return "", err
	}
	hash := security.HashToken(token)
	if s.persistence != nil {
		ciphertext, err := security.Encrypt(s.encryptionKey, token)
		if err != nil {
			return "", fmt.Errorf("encrypt pending CPO token: %w", err)
		}
		if err := s.persistence.SaveCPOSenderPendingRotation(ctx, ciphertext, hash); err != nil {
			return "", fmt.Errorf("persist pending CPO token rotation: %w", err)
		}
	}
	s.pendingSentToken = token
	s.pendingSentTokenHash = hash
	return token, nil
}

// this func atomically promotes the pending cpo token and stores the new emsp isued token after a success credentials "Put".
func (s *PeerRegistrationStore) CompleteSentTokenRotation(ctx context.Context, peer models.OCPICredentials) error {
	if s == nil {
		return fmt.Errorf("CPO peer registration store is nil")
	}
	if err := credentials.ValidatePeer(peer); err != nil {
		return fmt.Errorf("validate rotated eMSP Credentials response: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pendingSentToken == "" {
		return fmt.Errorf("no pending CPO token rotation exists")
	}
	peerForStorage := cloneCredentials(&peer)
	peerForStorage.Token = ""
	peerHash := security.HashToken(peer.Token)
	if s.persistence != nil {
		ciphertext, err := security.Encrypt(s.encryptionKey, peer.Token)
		if err != nil {
			return fmt.Errorf("encrypt rotated eMSP token: %w", err)
		}
		if err := s.persistence.CompleteCPOSenderRotation(ctx, *peerForStorage, ciphertext, peerHash); err != nil {
			return fmt.Errorf("persist completed CPO token rotation: %w", err)
		}
	}
	s.sentToken = s.pendingSentToken
	s.sentTokenHash = append([]byte(nil), s.pendingSentTokenHash...)
	s.pendingSentToken = ""
	s.pendingSentTokenHash = nil
	s.peerToken = peer.Token
	s.peerTokenHash = peerHash
	s.peer = cloneCredentials(&peer)
	return nil
}

// ths func removes a pending token after peer rejects Put.
func (s *PeerRegistrationStore) CancelSentTokenRotation(ctx context.Context) error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.persistence != nil {
		if err := s.persistence.ClearCPOSenderPendingRotation(ctx); err != nil {
			return fmt.Errorf("clear pending CPO token rotation: %w", err)
		}
	}
	s.pendingSentToken = ""
	s.pendingSentTokenHash = nil
	return nil
}

// this outputs if reverse cpo to emsp handshake complete
func (s *PeerRegistrationStore) IsRegistered() bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sentToken != "" && s.peerToken != "" && s.peer != nil
}

// thid will tell if a token has been staged but not committed.
func (s *PeerRegistrationStore) HasPendingRegistration() bool {
	if s == nil {
		return false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sentToken != "" && s.peerToken == ""
}

// PeerToken return emsp issued token used by cpo for outbound calls
func (s *PeerRegistrationStore) PeerToken() string {
	if s == nil {
		return ""
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.peerToken
}

// peer func gives defensive copy of the emsp credentials object
func (s *PeerRegistrationStore) Peer() *models.OCPICredentials {
	if s == nil {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneCredentials(s.peer)
}

// this validates the token the CPO sent to the emsp. This lets the emsp authenticate requests against the cpo during registration and normal operation, independently of the emsp token returned to the cpo
func (s *PeerRegistrationStore) MatchesSenderTokenAuthorization(header string) bool {
	if s == nil {
		return false
	}
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Token") {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	s.mu.RLock()
	token := s.sentToken
	hash := append([]byte(nil), s.sentTokenHash...)
	pendingToken := s.pendingSentToken
	pendingHash := append([]byte(nil), s.pendingSentTokenHash...)
	s.mu.RUnlock()
	activeMatches := token != "" && len(raw) == len(token) && subtle.ConstantTimeCompare(raw, []byte(token)) == 1
	pendingMatches := pendingToken != "" && len(raw) == len(pendingToken) && subtle.ConstantTimeCompare(raw, []byte(pendingToken)) == 1
	return activeMatches || pendingMatches || security.VerifyToken(string(raw), hash) || security.VerifyToken(string(raw), pendingHash)
}

// thid removes database record before clearing in-memory state.
func (s *PeerRegistrationStore) DeletePersisted(ctx context.Context) error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.persistence != nil {
		if err := s.persistence.DeleteCPOSenderRegistration(ctx); err != nil {
			return err
		}
	}
	s.sentToken = ""
	s.peerToken = ""
	s.peer = nil
	s.sentTokenHash = nil
	s.peerTokenHash = nil
	s.pendingSentToken = ""
	s.pendingSentTokenHash = nil
	return nil
}

func cloneCredentials(peer *models.OCPICredentials) *models.OCPICredentials {
	if peer == nil {
		return nil
	}
	copy := *peer
	copy.Roles = append([]models.OCPIRole(nil), peer.Roles...)
	return &copy
}
