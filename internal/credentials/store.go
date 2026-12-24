// Package credentials contains the CPO-side OCPI Credentials state and validation.
package credentials

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"sync"
	"time"

	"example.com/ocpi-poc/internal/models"
	"example.com/ocpi-poc/internal/security"
)

// shared ocpi dto live in internal/models. These aliases keep concise credentials package api for store and its callers. Party identifies an ocpi party by country code and party id.
type Party = models.OCPIPartyIdentity

// this has display information fora party.
type BusinessDetails = models.OCPIPartyBusinessDetails

// this mean a module url shown by a ocpi party
type Endpoint = models.OCPIEndpoint

// this means one protocol version supported by a peer
type Version = models.OCPIVersion

// Credentials is peer registration payload exchanged by nodule
type Credentials = models.OCPICredentials

// this means 1 role claimed by registering party
type CredentialsRole = models.OCPIRole

// Status constants are OCPI status_code values carried inside response envelopes. These different from http status codes returned by ccho handlers
const (
	StatusSuccess            = 1000
	StatusAlreadyRegistered  = 2001
	StatusNotEnoughInfo      = 2002
	StatusUnknownToken       = 2004
	StatusUnsupportedVersion = 3002
	StatusMissingEndpoint    = 3003
	StatusServerError        = 3000
)

// below function is implemented by the PostgreSQL repository. Plaintext tokens never cross this interface both tokens are encrypted and cpoissued token hash is retained for authentication verification
type TokenPersistence interface {
	LoadCPOTokenState(ctx context.Context) (Credentials, []byte, []byte, []byte, bool, error)
	SaveCPOTokenState(ctx context.Context, peer Credentials, encryptedPeerToken, encryptedIssuedToken, issuedTokenHash []byte) error
	DeleteCPOTokenState(ctx context.Context) error
}

// TokenStore function keeps cpo issued token and peer's credentials. With a persistence adapter, both tokens are encrypted at rest
type TokenStore struct {
	mu              sync.RWMutex
	token           string
	issuedTokenHash []byte
	peer            *Credentials
	party           Party
	persistence     TokenPersistence
	encryptionKey   []byte
}

// newtokenstore func creates an inmemory credentials store, so no restart persistence
func NewTokenStore() *TokenStore { return &TokenStore{} }

// this makes persistent store and restores any existingpeer registration. The same encryption key should be supplied on every restart
func NewPersistentTokenStore(ctx context.Context, persistence TokenPersistence, encryptionKey []byte) (*TokenStore, error) {
	if persistence == nil {
		return nil, fmt.Errorf("CPO Credentials persistence is nil")
	}
	if len(encryptionKey) != security.KeySize {
		return nil, fmt.Errorf("CPO Credentials encryption key must contain exactly %d bytes", security.KeySize)
	}
	store := &TokenStore{
		persistence:   persistence,
		encryptionKey: append([]byte(nil), encryptionKey...),
	}
	peer, encryptedPeerToken, encryptedIssuedToken, issuedTokenHash, found, err := persistence.LoadCPOTokenState(ctx)
	if err != nil {
		return nil, fmt.Errorf("restore CPO Credentials state: %w", err)
	}
	if !found {
		return store, nil
	}
	if len(issuedTokenHash) != 32 {
		return nil, fmt.Errorf("persisted CPO-issued token hash must contain exactly 32 bytes")
	}
	peerToken, err := security.Decrypt(encryptionKey, encryptedPeerToken)
	if err != nil {
		return nil, fmt.Errorf("decrypt persisted eMSP token: %w", err)
	}
	peer.Token = peerToken
	if err := ValidatePeer(peer); err != nil {
		return nil, fmt.Errorf("persisted peer Credentials are invalid: %w", err)
	}
	store.peer = cloneCredentials(&peer)
	store.issuedTokenHash = append([]byte(nil), issuedTokenHash...)
	// migration 005 adds encrypted cpo issued token storage.
	// existing rows created before that migration have only the hash, which remains enough for authentication but cannot be reversed to construct a Credentials Getresponse.
	// i am not rotate a token during startup.
	if len(encryptedIssuedToken) > 0 {
		issuedToken, err := security.Decrypt(encryptionKey, encryptedIssuedToken)
		if err != nil {
			return nil, fmt.Errorf("decrypt persisted CPO-issued token: %w", err)
		}
		if !security.VerifyToken(issuedToken, issuedTokenHash) {
			return nil, fmt.Errorf("persisted CPO-issued token integrity check failed")
		}
		store.token = issuedToken
	}
	if len(peer.Roles) > 0 {
		store.party = Party{CountryCode: peer.Roles[0].CountryCode, PartyID: peer.Roles[0].PartyID}
	}
	return store, nil
}

// this func creating a random url safe token for a peer
func GenerateToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("could not generate random token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// this func replaces in memory registration, other continuing apps can use GenerateAndRememberContext
func (s *TokenStore) SavePeer(token string, peer Credentials, party Party) error {
	if token == "" {
		return fmt.Errorf("peer token is empty")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = token
	s.issuedTokenHash = nil
	s.peer = cloneCredentials(&peer)
	s.party = party
	return nil
}

// this func outputs cpo issued token when it is available. New continued registrations restore it from ciphertext after restart.
// legacy registrations made before encrypted token storage can authenticate by hash but cant recover the raw token until a credentials Put rotation happens.
func (s *TokenStore) PeerToken() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.token
}

// this checks candidate against active cpo issue token or its sha-256 digest
func (s *TokenStore) MatchesIssuedToken(candidate string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.token != "" {
		return len(candidate) == len(s.token) && subtle.ConstantTimeCompare([]byte(candidate), []byte(s.token)) == 1
	}
	return security.VerifyToken(candidate, s.issuedTokenHash)
}

// this func load ocpi Token authorization header and checks its raw token against in memory token
func (s *TokenStore) MatchesIssuedAuthorization(header string) bool {
	const prefix = "Token "
	if !strings.HasPrefix(header, prefix) {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(strings.TrimPrefix(header, prefix)))
	if err != nil {
		return false
	}
	return s.MatchesIssuedToken(string(raw))
}

// below function return defensive copy of role slice so callers cannot modify store's internal state
func (s *TokenStore) Peer() *Credentials {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneCredentials(s.peer)
}

// reporting if peer details andverifiable cpo issue token exist
func (s *TokenStore) IsRegistered() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.peer != nil && (s.token != "" || len(s.issuedTokenHash) == 32)
}

// forgetting the in memory state.
func (s *TokenStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clearLocked()
}

func (s *TokenStore) clearLocked() {
	s.token = ""
	s.issuedTokenHash = nil
	s.peer = nil
	s.party = Party{}
}

// removing registration from postgres before clearing memory, so a database failure do not stop the live state
func (s *TokenStore) DeletePersisted(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.persistence != nil {
		if err := s.persistence.DeleteCPOTokenState(ctx); err != nil {
			return fmt.Errorf("delete persisted CPO Credentials state: %w", err)
		}
	}
	s.clearLocked()
	return nil
}

// this is convenience wrapper for in memory callers
func (s *TokenStore) GenerateAndRemember(peer Credentials, party Party) (string, error) {
	return s.GenerateAndRememberContext(context.Background(), peer, party)
}

// this func for replacement before publishing it in memory. This ordering avoids a stopped live token after database error.
func (s *TokenStore) GenerateAndRememberContext(ctx context.Context, peer Credentials, party Party) (string, error) {
	if peer.Token == "" {
		return "", fmt.Errorf("peer token is empty")
	}
	issuedToken, err := GenerateToken()
	if err != nil {
		return "", err
	}
	issuedTokenHash := security.HashToken(issuedToken)
	if s.persistence != nil {
		encryptedPeerToken, err := security.Encrypt(s.encryptionKey, peer.Token)
		if err != nil {
			return "", fmt.Errorf("encrypt peer token: %w", err)
		}
		encryptedIssuedToken, err := security.Encrypt(s.encryptionKey, issuedToken)
		if err != nil {
			return "", fmt.Errorf("encrypt CPO-issued token: %w", err)
		}
		peerForStorage := *cloneCredentials(&peer)
		peerForStorage.Token = ""
		if err := s.persistence.SaveCPOTokenState(ctx, peerForStorage, encryptedPeerToken, encryptedIssuedToken, issuedTokenHash); err != nil {
			return "", fmt.Errorf("persist CPO Credentials state: %w", err)
		}
	}
	s.mu.Lock()
	s.token = issuedToken
	s.issuedTokenHash = issuedTokenHash
	s.peer = cloneCredentials(&peer)
	s.party = party
	s.mu.Unlock()
	return issuedToken, nil
}
func cloneCredentials(peer *Credentials) *Credentials {
	if peer == nil {
		return nil
	}
	copy := *peer
	copy.Roles = append([]models.OCPIRole(nil), peer.Roles...)
	return &copy
}

// this func checking fields needed before a credentials peer is going on.
func ValidatePeer(c Credentials) error {
	if c.Token == "" {
		return fmt.Errorf("token is required")
	}
	if len(c.Token) > 64 {
		return fmt.Errorf("token must not exceed 64 characters")
	}
	for i := 0; i < len(c.Token); i++ {
		if c.Token[i] < 0x21 || c.Token[i] > 0x7E {
			return fmt.Errorf("token must contain only printable non-whitespace ASCII characters")
		}
	}
	if c.URL == "" {
		return fmt.Errorf("url is required")
	}
	if len(c.URL) > 255 {
		return fmt.Errorf("url must not exceed 255 characters")
	}
	if len(c.Roles) == 0 {
		return fmt.Errorf("at least one role is required")
	}
	seen := make(map[string]struct{}, len(c.Roles))
	for i, role := range c.Roles {
		if role.Role == "" {
			return fmt.Errorf("role %d: role is required", i)
		}
		if role.BusinessDetails.Name == "" {
			return fmt.Errorf("role %d: business_details.name is required", i)
		}
		if role.PartyID == "" {
			return fmt.Errorf("role %d: party_id is required", i)
		}
		if role.CountryCode == "" {
			return fmt.Errorf("role %d: country_code is required", i)
		}
		key := role.Role + "|" + role.PartyID + "|" + role.CountryCode
		if _, exists := seen[key]; exists {
			return fmt.Errorf("role %d: duplicate role identity", i)
		}
		seen[key] = struct{}{}
	}
	return nil
}

// this func will give current utv timestamp in rfc3339 format for ocpi envelopes
func NowUTC() string { return time.Now().UTC().Format(time.RFC3339) }
