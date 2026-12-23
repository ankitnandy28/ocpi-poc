// Package credentials contains the CPO-side OCPI Credentials state and validation.
package credentials

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"sync"
	"time"

	"example.com/ocpi-poc/internal/models"
)

// Shared OCPI DTOs live in internal/models. These aliases preserve the
// concise credentials package API for the store and its callers.
type Party = models.OCPIPartyIdentity
type BusinessDetails = models.OCPIPartyBusinessDetails
type Endpoint = models.OCPIEndpoint
type Version = models.OCPIVersion
type Credentials = models.OCPICredentials
type CredentialsRole = models.OCPIRole

const (
	StatusSuccess            = 1000
	StatusAlreadyRegistered  = 2001
	StatusNotEnoughInfo      = 2002
	StatusUnknownToken       = 2004
	StatusUnsupportedVersion = 3002
	StatusMissingEndpoint    = 3003
)

// TokenStore keeps the peer credentials and the token issued by this CPO.
// The in-memory store is intentionally POC-only and resets on restart.
type TokenStore struct {
	mu    sync.RWMutex
	token string
	peer  *Credentials
	party Party
}

func NewTokenStore() *TokenStore { return &TokenStore{} }

func GenerateToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("could not generate random token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func (s *TokenStore) SavePeer(token string, peer Credentials, party Party) error {
	if token == "" {
		return fmt.Errorf("peer token is empty")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = token
	copy := peer
	copy.Roles = append([]models.OCPIRole(nil), peer.Roles...)
	s.peer = &copy
	s.party = party
	return nil
}

// PeerToken returns the token issued by this CPO to the registered peer.
func (s *TokenStore) PeerToken() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.token
}

func (s *TokenStore) Peer() *Credentials {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.peer == nil {
		return nil
	}
	copy := *s.peer
	copy.Roles = append([]models.OCPIRole(nil), s.peer.Roles...)
	return &copy
}

func (s *TokenStore) IsRegistered() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.token != ""
}

func (s *TokenStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = ""
	s.peer = nil
	s.party = Party{}
}

func (s *TokenStore) GenerateAndRemember(peer Credentials, party Party) (string, error) {
	token, err := GenerateToken()
	if err != nil {
		return "", err
	}
	if err := s.SavePeer(token, peer, party); err != nil {
		return "", err
	}
	return token, nil
}

func ValidatePeer(c Credentials) error {
	if c.Token == "" {
		return fmt.Errorf("token is required")
	}
	if c.URL == "" {
		return fmt.Errorf("url is required")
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

func NowUTC() string { return time.Now().UTC().Format(time.RFC3339) }
