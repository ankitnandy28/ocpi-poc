package cpo

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"example.com/ocpi-poc/internal/config"
	"example.com/ocpi-poc/internal/credentials"
	"example.com/ocpi-poc/internal/models"
	"example.com/ocpi-poc/internal/ocpi"
)

const maxPeerResponseBytes = 2 << 20

// CredentialsSender initiates the reverse OCPI Credentials handshake from the cpo to a emsp
// Cpo token is persisted before Post so emsp can use it while discovering cpo's own endpoints during registration
type CredentialsSender struct {
	client *http.Client
	store  *PeerRegistrationStore
}

// this create cpotoemsp credentials client
func NewCredentialsSender(store *PeerRegistrationStore, timeout time.Duration) *CredentialsSender {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &CredentialsSender{
		client: &http.Client{Timeout: timeout},
		store:  store,
	}
}

// register func does versions discovery, credentials endpoint discovery, post registration, persistence and last final authenticated discovery check
func (s *CredentialsSender) Register(ctx context.Context, emspBaseURL, bootstrapToken, cpoBaseURL string) error {
	if s == nil || s.store == nil {
		return fmt.Errorf("CPO Credentials sender is not initialized")
	}
	emspBaseURL = strings.TrimRight(strings.TrimSpace(emspBaseURL), "/")
	cpoBaseURL = strings.TrimRight(strings.TrimSpace(cpoBaseURL), "/")
	if !isAbsoluteHTTPURL(emspBaseURL) || !isAbsoluteHTTPURL(cpoBaseURL) {
		return fmt.Errorf("CPO and eMSP base URLs must be absolute HTTP(S) URLs")
	}
	if strings.TrimSpace(bootstrapToken) == "" {
		return fmt.Errorf("EMSP_BOOTSTRAP_TOKEN is required to initiate CPO registration")
	}
	if s.store.IsRegistered() {
		return nil
	}

	versionsURL := emspBaseURL + models.OCPIProtocolVersionsPath
	var versions models.OCPIVersionsReply
	if err := s.getJSON(ctx, versionsURL, bootstrapToken, &versions); err != nil {
		return fmt.Errorf("discover eMSP Versions: %w", err)
	}
	if versions.StatusCode != credentials.StatusSuccess {
		return fmt.Errorf("eMSP Versions returned OCPI status %d (%s)", versions.StatusCode, versions.StatusMessage)
	}
	versionURL := ""
	for _, version := range versions.Data {
		if version.Version == models.OCPIProtocolVersion {
			versionURL = version.URL
			break
		}
	}
	if !isAbsoluteHTTPURL(versionURL) {
		return fmt.Errorf("eMSP does not advertise an absolute OCPI %s Version URL", models.OCPIProtocolVersion)
	}
	var details models.OCPIVersionDetailsReply
	if err := s.getJSON(ctx, versionURL, bootstrapToken, &details); err != nil {
		return fmt.Errorf("discover eMSP Version Details: %w", err)
	}
	if details.StatusCode != credentials.StatusSuccess {
		return fmt.Errorf("eMSP Version Details returned OCPI status %d (%s)", details.StatusCode, details.StatusMessage)
	}
	var credentialsURL, locationsURL string
	for _, endpoint := range details.Data.Endpoints {
		if strings.EqualFold(endpoint.Identifier, "credentials") && strings.EqualFold(endpoint.Role, "RECEIVER") {
			credentialsURL = endpoint.URL
		}
		if strings.EqualFold(endpoint.Identifier, "locations") && strings.EqualFold(endpoint.Role, "RECEIVER") {
			locationsURL = endpoint.URL
		}
	}
	if !isAbsoluteHTTPURL(credentialsURL) {
		return fmt.Errorf("eMSP does not advertise an absolute Credentials RECEIVER endpoint")
	}
	if !isAbsoluteHTTPURL(locationsURL) {
		return fmt.Errorf("eMSP does not advertise an absolute Locations RECEIVER endpoint")
	}

	sentToken, err := s.store.PrepareSentToken(ctx, emspBaseURL+models.OCPIProtocolVersionsPath)
	if err != nil {
		return err
	}
	requestCredentials := cpoCredentials(sentToken, cpoBaseURL)

	var reply models.OCPICredentialsReply
	httpStatus, err := s.postJSON(ctx, credentialsURL, bootstrapToken, requestCredentials, &reply)
	if err != nil {
		return fmt.Errorf("POST eMSP Credentials (HTTP %d): %w", httpStatus, err)
	}
	if httpStatus != http.StatusOK {
		return fmt.Errorf("POST eMSP Credentials returned HTTP %d and OCPI status %d (%s)", httpStatus, reply.StatusCode, reply.StatusMessage)
	}
	if reply.StatusCode != credentials.StatusSuccess {
		return fmt.Errorf("POST eMSP Credentials returned OCPI status %d (%s); an existing registration may need an authenticated PUT or reset", reply.StatusCode, reply.StatusMessage)
	}
	if !isAbsoluteHTTPURL(reply.Data.URL) {
		return fmt.Errorf("eMSP Credentials response did not contain an absolute Versions URL")
	}
	if err := s.store.Complete(ctx, reply.Data); err != nil {
		return err
	}

	// confirming if token returned by emsp accepted for further requests
	var verified models.OCPIVersionsReply
	if err := s.getJSON(ctx, reply.Data.URL, reply.Data.Token, &verified); err != nil {
		return fmt.Errorf("verify eMSP-issued token against Versions: %w", err)
	}
	if verified.StatusCode != credentials.StatusSuccess {
		return fmt.Errorf("eMSP-issued token verification returned OCPI status %d (%s)", verified.StatusCode, verified.StatusMessage)
	}
	return nil
}

// this func brings peer's current credentials object using currently issued emsp token and refreshes locally persisted peer token.
func (s *CredentialsSender) GetCredentials(ctx context.Context) (*models.OCPICredentials, error) {
	credentialsURL, peerToken, err := s.discoverCredentialsEndpoint(ctx)
	if err != nil {
		return nil, err
	}
	var reply models.OCPICredentialsReply
	status, err := s.getJSONWithStatus(ctx, credentialsURL, peerToken, &reply)
	if err != nil {
		return nil, fmt.Errorf("GET peer Credentials: %w", err)
	}
	if status != http.StatusOK || reply.StatusCode != credentials.StatusSuccess {
		return nil, fmt.Errorf("GET peer Credentials returned HTTP %d and OCPI status %d (%s)", status, reply.StatusCode, reply.StatusMessage)
	}
	if err := s.store.Complete(ctx, reply.Data); err != nil {
		return nil, fmt.Errorf("persist refreshed peer Credentials: %w", err)
	}
	return cloneCredentials(&reply.Data), nil
}

// pdateCredentials func rotates the cpo token sent to emsp.
// The new token is accepted by cpo authentication before Put. it becomes active only afteremsp returns its replacement token.
func (s *CredentialsSender) UpdateCredentials(ctx context.Context, cpoBaseURL string) error {
	if s == nil || s.store == nil || !s.store.IsRegistered() {
		return fmt.Errorf("CPO-to-eMSP registration is not complete")
	}
	cpoBaseURL = strings.TrimRight(strings.TrimSpace(cpoBaseURL), "/")
	if !isAbsoluteHTTPURL(cpoBaseURL) {
		return fmt.Errorf("CPO base URL must be an absolute HTTP(S) URL")
	}
	credentialsURL, oldPeerToken, err := s.discoverCredentialsEndpoint(ctx)
	if err != nil {
		return err
	}
	newSentToken, err := s.store.PrepareSentTokenRotation(ctx)
	if err != nil {
		return err
	}
	request := cpoCredentials(newSentToken, cpoBaseURL)
	var reply models.OCPICredentialsReply
	status, err := s.putJSON(ctx, credentialsURL, oldPeerToken, request, &reply)
	if err != nil {
		// a transport failure is doubtful becos receiver may have committed the Put before connection failed.
		// keeping the staged token so it remains accepted by the cpo.
		return fmt.Errorf("PUT peer Credentials failed; pending CPO token remains staged for recovery: %w", err)
	}
	if status >= http.StatusInternalServerError {
		return fmt.Errorf("peer returned HTTP %d during Credentials PUT; pending CPO token remains staged because the remote commit outcome is ambiguous", status)
	}
	if status != http.StatusOK || reply.StatusCode != credentials.StatusSuccess {
		if cancelErr := s.store.CancelSentTokenRotation(ctx); cancelErr != nil {
			return fmt.Errorf("peer rejected Credentials PUT (HTTP %d, OCPI %d: %s); additionally failed to clear pending token: %w", status, reply.StatusCode, reply.StatusMessage, cancelErr)
		}
		return fmt.Errorf("PUT peer Credentials returned HTTP %d and OCPI status %d (%s)", status, reply.StatusCode, reply.StatusMessage)
	}
	if err := s.store.CompleteSentTokenRotation(ctx, reply.Data); err != nil {
		return fmt.Errorf("peer accepted Credentials PUT but local token rotation could not be committed: %w", err)
	}
	var verified models.OCPIVersionsReply
	verifyStatus, err := s.getJSONWithStatus(ctx, reply.Data.URL, reply.Data.Token, &verified)
	if err != nil {
		return fmt.Errorf("Credentials PUT committed but replacement eMSP token verification failed: %w", err)
	}
	if verifyStatus != http.StatusOK || verified.StatusCode != credentials.StatusSuccess {
		return fmt.Errorf("Credentials PUT committed but replacement eMSP token returned HTTP %d and OCPI status %d (%s)", verifyStatus, verified.StatusCode, verified.StatusMessage)
	}
	return nil
}

// Unregister invalidates the CPO's Credentials at the eMSP, then removes the
// corresponding local persistent state only after the peer confirms success
func (s *CredentialsSender) Unregister(ctx context.Context) error {
	credentialsURL, peerToken, err := s.discoverCredentialsEndpoint(ctx)
	if err != nil {
		return err
	}
	var reply models.OCPIResponse
	status, err := s.deleteJSON(ctx, credentialsURL, peerToken, &reply)
	if err != nil {
		return fmt.Errorf("DELETE peer Credentials: %w", err)
	}
	if status != http.StatusOK || reply.StatusCode != credentials.StatusSuccess {
		return fmt.Errorf("DELETE peer Credentials returned HTTP %d and OCPI status %d (%s)", status, reply.StatusCode, reply.StatusMessage)
	}
	if err := s.store.DeletePersisted(ctx); err != nil {
		return fmt.Errorf("peer unregistered successfully but local Credentials state could not be deleted: %w", err)
	}
	return nil
}
func (s *CredentialsSender) discoverCredentialsEndpoint(ctx context.Context) (string, string, error) {
	if s == nil || s.store == nil {
		return "", "", fmt.Errorf("CPO Credentials sender is not initialized")
	}
	peer := s.store.Peer()
	peerToken := s.store.PeerToken()
	if peer == nil || peerToken == "" {
		return "", "", fmt.Errorf("CPO-to-eMSP registration is not complete")
	}
	var versions models.OCPIVersionsReply
	status, err := s.getJSONWithStatus(ctx, peer.URL, peerToken, &versions)
	if err != nil {
		return "", "", fmt.Errorf("discover registered eMSP Versions: %w", err)
	}
	if status != http.StatusOK || versions.StatusCode != credentials.StatusSuccess {
		return "", "", fmt.Errorf("registered eMSP Versions returned HTTP %d and OCPI status %d (%s)", status, versions.StatusCode, versions.StatusMessage)
	}
	var versionURL string
	for _, version := range versions.Data {
		if version.Version == models.OCPIProtocolVersion {
			versionURL = version.URL
			break
		}
	}
	if !isAbsoluteHTTPURL(versionURL) {
		return "", "", fmt.Errorf("registered eMSP does not advertise an absolute OCPI %s Version URL", models.OCPIProtocolVersion)
	}
	var details models.OCPIVersionDetailsReply
	status, err = s.getJSONWithStatus(ctx, versionURL, peerToken, &details)
	if err != nil {
		return "", "", fmt.Errorf("discover registered eMSP Version Details: %w", err)
	}
	if status != http.StatusOK || details.StatusCode != credentials.StatusSuccess {
		return "", "", fmt.Errorf("registered eMSP Version Details returned HTTP %d and OCPI status %d (%s)", status, details.StatusCode, details.StatusMessage)
	}
	for _, endpoint := range details.Data.Endpoints {
		if strings.EqualFold(endpoint.Identifier, "credentials") && isAbsoluteHTTPURL(endpoint.URL) {
			return endpoint.URL, peerToken, nil
		}
	}
	return "", "", fmt.Errorf("registered eMSP does not advertise an absolute Credentials endpoint")
}
func cpoCredentials(token, cpoBaseURL string) models.OCPICredentials {
	cpoBaseURL = strings.TrimRight(strings.TrimSpace(cpoBaseURL), "/")
	return models.OCPICredentials{
		Token: token,
		URL:   cpoBaseURL + models.OCPIProtocolVersionsPath,
		Roles: []models.OCPIRole{{
			Role: "CPO",
			BusinessDetails: models.OCPIPartyBusinessDetails{
				Name:    "Mock CPO India",
				Website: "https://example.com",
			},
			CountryCode: config.CountryCode,
			PartyID:     config.PartyID,
		}},
	}
}

// RegisterWithRetry waits for a peer eMSP to become available during local demo startup.
func (s *CredentialsSender) RegisterWithRetry(ctx context.Context, emspBaseURL, bootstrapToken, cpoBaseURL string, attempts int, delay time.Duration) error {
	if attempts < 1 {
		attempts = 1
	}
	if delay <= 0 {
		delay = time.Second
	}
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		if s.store.IsRegistered() {
			return nil
		}
		if err := s.Register(ctx, emspBaseURL, bootstrapToken, cpoBaseURL); err == nil {
			return nil
		} else {
			lastErr = err
		}
		if attempt < attempts {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
	return fmt.Errorf("CPO-to-eMSP Credentials registration failed after %d attempts: %w", attempts, lastErr)
}
func (s *CredentialsSender) getJSON(ctx context.Context, endpoint, token string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", senderAuthorizationHeader(token))
	req.Header.Set("Accept", "application/json")
	if err := ocpi.EnsureMessageHeaders(req); err != nil {
		return err
	}
	return s.executeJSON(req, dst)
}
func (s *CredentialsSender) postJSON(ctx context.Context, endpoint, token string, body, dst any) (int, error) {
	return s.sendJSON(ctx, http.MethodPost, endpoint, token, body, dst)
}
func (s *CredentialsSender) getJSONWithStatus(ctx context.Context, endpoint, token string, dst any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", senderAuthorizationHeader(token))
	req.Header.Set("Accept", "application/json")
	if err := ocpi.EnsureMessageHeaders(req); err != nil {
		return 0, err
	}
	return s.executeJSONWithStatus(req, dst)
}
func (s *CredentialsSender) putJSON(ctx context.Context, endpoint, token string, body, dst any) (int, error) {
	return s.sendJSON(ctx, http.MethodPut, endpoint, token, body, dst)
}
func (s *CredentialsSender) deleteJSON(ctx context.Context, endpoint, token string, dst any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", senderAuthorizationHeader(token))
	req.Header.Set("Accept", "application/json")
	if err := ocpi.EnsureMessageHeaders(req); err != nil {
		return 0, err
	}
	return s.executeJSONWithStatus(req, dst)
}

func (s *CredentialsSender) sendJSON(ctx context.Context, method, endpoint, token string, body, dst any) (int, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return 0, fmt.Errorf("encode Credentials request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(raw))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", senderAuthorizationHeader(token))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if err := ocpi.EnsureMessageHeaders(req); err != nil {
		return 0, err
	}
	return s.executeJSONWithStatus(req, dst)
}
func (s *CredentialsSender) executeJSON(req *http.Request, dst any) error {
	_, err := s.executeJSONWithStatus(req, dst)
	return err
}
func (s *CredentialsSender) executeJSONWithStatus(req *http.Request, dst any) (int, error) {
	resp, err := s.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxPeerResponseBytes))
	if err != nil {
		return resp.StatusCode, err
	}
	if len(raw) == 0 {
		return resp.StatusCode, fmt.Errorf("empty response from %s", req.URL)
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return resp.StatusCode, fmt.Errorf("decode OCPI response from %s: %w (body: %s)", req.URL, err, truncatePeerBody(string(raw)))
	}
	return resp.StatusCode, nil
}

func senderAuthorizationHeader(token string) string {
	return "Token " + base64.StdEncoding.EncodeToString([]byte(token))
}

func isAbsoluteHTTPURL(value string) bool {
	parsed, err := url.ParseRequestURI(strings.TrimSpace(value))
	return err == nil && parsed.Host != "" && (parsed.Scheme == "http" || parsed.Scheme == "https")
}

func truncatePeerBody(value string) string {
	if len(value) > 240 {
		return value[:240] + "..."
	}
	return value
}
