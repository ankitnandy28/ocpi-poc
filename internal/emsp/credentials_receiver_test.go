package emsp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/ocpi-poc/internal/models"
	"github.com/labstack/echo/v5"
)

func TestCredentialsReceiverLifecycle(t *testing.T) {
	var peer *httptest.Server
	peer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("peer discovery method = %s, want GET", r.Method)
		}
		got := r.Header.Get("Authorization")
		if got != testAuthorizationHeader("CPO_TO_EMSP_TOKEN") && got != testAuthorizationHeader("CPO_TO_EMSP_TOKEN_2") {
			t.Errorf("peer discovery Authorization = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/ocpi/versions":
			fmt.Fprintf(w, `{"status_code":1000,"timestamp":"2026-12-24T00:00:00Z","data":[{"version":"2.2.1","url":%q}]}`, peer.URL+"/ocpi/2.2.1")
		case "/ocpi/2.2.1":
			fmt.Fprintf(w, `{"status_code":1000,"timestamp":"2026-12-24T00:00:00Z","data":{"version":"2.2.1","endpoints":[{"identifier":"credentials","role":"RECEIVER","url":%q},{"identifier":"locations","role":"SENDER","url":%q}]}}`, peer.URL+"/ocpi/2.2.1/credentials", peer.URL+"/ocpi/2.2.1/locations")
		default:
			http.NotFound(w, r)
		}
	}))
	defer peer.Close()
	store := NewPeerCredentialsStore(DefaultReceiverToken)
	client := NewClient(time.Second)
	e := echo.New()
	NewCredentialsReceiver(store, "http://localhost:8083", client).RegisterRoutes(e)
	request := func(method string, path string, token string, body any) *httptest.ResponseRecorder {
		t.Helper()
		var raw []byte
		if body != nil {
			var err error
			raw, err = json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
		}
		req := httptest.NewRequest(method, path, strings.NewReader(string(raw)))
		req.Header.Set("Authorization", testAuthorizationHeader(token))
		req.Header.Set("X-Request-ID", "emsp-credentials-request")
		req.Header.Set("X-Correlation-ID", "emsp-credentials-correlation")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec
	}
	credentialsBody := models.OCPICredentials{
		Token: "CPO_TO_EMSP_TOKEN",
		URL:   peer.URL + "/ocpi/versions",
		Roles: []models.OCPIRole{{
			Role:            "CPO",
			BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Test CPO"},
			CountryCode:     "IN",
			PartyID:         "TST",
		}},
	}
	post := request(http.MethodPost, models.OCPIProtocolVersionPath+"/credentials", DefaultReceiverToken, credentialsBody)
	if post.Code != http.StatusOK {
		t.Fatalf("POST credentials status = %d, body=%s", post.Code, post.Body.String())
	}
	if post.Header().Get("X-Request-ID") != "emsp-credentials-request" || post.Header().Get("X-Correlation-ID") != "emsp-credentials-correlation" {
		t.Fatal("successful Credentials POST did not echo message headers")
	}
	var postReply models.OCPICredentialsReply
	if err := json.Unmarshal(post.Body.Bytes(), &postReply); err != nil {
		t.Fatalf("decode POST reply: %v", err)
	}
	if postReply.StatusCode != 1000 || postReply.Data.Token == "" {
		t.Fatalf("unexpected Credentials POST reply: %+v", postReply)
	}
	issuedToken := postReply.Data.Token
	if !store.IsRegistered() || store.PeerToken() != "CPO_TO_EMSP_TOKEN" {
		t.Fatal("peer Credentials were not stored")
	}
	duplicate := request(http.MethodPost, models.OCPIProtocolVersionPath+"/credentials", issuedToken, credentialsBody)
	if duplicate.Code != http.StatusMethodNotAllowed {
		t.Fatalf("duplicate POST status = %d, want 405: %s", duplicate.Code, duplicate.Body.String())
	}
	get := request(http.MethodGet, models.OCPIProtocolVersionPath+"/credentials", issuedToken, nil)
	if get.Code != http.StatusOK {
		t.Fatalf("GET credentials status = %d, body=%s", get.Code, get.Body.String())
	}
	var getReply models.OCPICredentialsReply
	if err := json.Unmarshal(get.Body.Bytes(), &getReply); err != nil {
		t.Fatalf("decode GET reply: %v", err)
	}
	if getReply.Data.Token != issuedToken {
		t.Fatal("GET credentials did not return the currently active eMSP token")
	}
	rotatedPeer := credentialsBody
	rotatedPeer.Token = "CPO_TO_EMSP_TOKEN_2"
	put := request(http.MethodPut, models.OCPIProtocolVersionPath+"/credentials", issuedToken, rotatedPeer)
	if put.Code != http.StatusOK {
		t.Fatalf("PUT credentials status = %d, body=%s", put.Code, put.Body.String())
	}
	var putReply models.OCPICredentialsReply
	if err := json.Unmarshal(put.Body.Bytes(), &putReply); err != nil {
		t.Fatalf("decode PUT reply: %v", err)
	}
	if putReply.Data.Token == "" || putReply.Data.Token == issuedToken {
		t.Fatal("PUT did not rotate the eMSP-issued token")
	}
	if store.PeerToken() != "CPO_TO_EMSP_TOKEN_2" {
		t.Fatal("PUT did not replace the peer token")
	}
	oldTokenGet := request(http.MethodGet, models.OCPIProtocolVersionPath+"/credentials", issuedToken, nil)
	if oldTokenGet.Code != http.StatusUnauthorized {
		t.Fatalf("old token after rotation status = %d, want 401", oldTokenGet.Code)
	}
	newTokenGet := request(http.MethodGet, models.OCPIProtocolVersionPath+"/credentials", putReply.Data.Token, nil)
	if newTokenGet.Code != http.StatusOK {
		t.Fatalf("new token after rotation status = %d, body=%s", newTokenGet.Code, newTokenGet.Body.String())
	}
	deleteReply := request(http.MethodDelete, models.OCPIProtocolVersionPath+"/credentials", putReply.Data.Token, nil)
	if deleteReply.Code != http.StatusOK {
		t.Fatalf("DELETE credentials status = %d, body=%s", deleteReply.Code, deleteReply.Body.String())
	}
	if store.IsRegistered() {
		t.Fatal("DELETE did not clear peer Credentials")
	}
	if got := store.OwnToken(); got != DefaultReceiverToken {
		t.Fatalf("OwnToken after DELETE = %q, want bootstrap token", got)
	}
}

func TestCredentialsReceiverRejectsMissingMessageHeaders(t *testing.T) {
	store := NewPeerCredentialsStore(DefaultReceiverToken)
	e := echo.New()
	NewCredentialsReceiver(store, "http://localhost:8083", NewClient(time.Second)).RegisterRoutes(e)
	req := httptest.NewRequest(http.MethodGet, models.OCPIProtocolVersionPath+"/credentials", nil)
	req.Header.Set("Authorization", testAuthorizationHeader(DefaultReceiverToken))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Request-ID") != "" || rec.Header().Get("X-Correlation-ID") != "" {
		t.Fatal("configuration error must not echo missing message headers")
	}
}

func TestCredentialsReceiverRejectsInvalidPeerURL(t *testing.T) {
	store := NewPeerCredentialsStore(DefaultReceiverToken)
	e := echo.New()
	NewCredentialsReceiver(store, "http://localhost:8083", NewClient(time.Second)).RegisterRoutes(e)
	peer := models.OCPICredentials{
		Token: "PEER_TOKEN",
		URL:   "not-a-url",
		Roles: []models.OCPIRole{{Role: "CPO", BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Test"}, CountryCode: "IN", PartyID: "TST"}},
	}
	body, _ := json.Marshal(peer)
	req := httptest.NewRequest(http.MethodPost, models.OCPIProtocolVersionPath+"/credentials", strings.NewReader(string(body)))
	req.Header.Set("Authorization", testAuthorizationHeader(DefaultReceiverToken))
	req.Header.Set("X-Request-ID", "request-1")
	req.Header.Set("X-Correlation-ID", "correlation-1")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
}
func testAuthorizationHeader(token string) string {
	return "Token " + base64.StdEncoding.EncodeToString([]byte(token))
}

type fakePeerCredentialsPersistence struct {
	peer            models.OCPICredentials
	encryptedPeer   []byte
	peerHash        []byte
	encryptedIssued []byte
	issuedHash      []byte
	found           bool
}

func (f *fakePeerCredentialsPersistence) LoadEMSPPeerCredentials(_ context.Context) (models.OCPICredentials, []byte, []byte, []byte, []byte, bool, error) {
	peer := models.OCPICredentials{}
	if f.found {
		peer = *clonePeerCredentials(&f.peer)
	}
	return peer, append([]byte(nil), f.encryptedPeer...), append([]byte(nil), f.peerHash...), append([]byte(nil), f.encryptedIssued...), append([]byte(nil), f.issuedHash...), f.found, nil
}
func (f *fakePeerCredentialsPersistence) SaveEMSPPeerCredentials(_ context.Context, peer models.OCPICredentials, encryptedPeerToken, peerTokenHash, encryptedIssuedToken, issuedTokenHash []byte) error {
	f.peer = peer
	f.encryptedPeer = append([]byte(nil), encryptedPeerToken...)
	f.peerHash = append([]byte(nil), peerTokenHash...)
	f.encryptedIssued = append([]byte(nil), encryptedIssuedToken...)
	f.issuedHash = append([]byte(nil), issuedTokenHash...)
	f.found = true
	return nil
}
func (f *fakePeerCredentialsPersistence) DeleteEMSPPeerCredentials(_ context.Context) error {
	f.peer = models.OCPICredentials{}
	f.encryptedPeer = nil
	f.peerHash = nil
	f.encryptedIssued = nil
	f.issuedHash = nil
	f.found = false
	return nil
}
func TestPersistentPeerCredentialsStoreRestoresAndDeletes(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	persistence := &fakePeerCredentialsPersistence{}
	store, err := NewPersistentPeerCredentialsStore(context.Background(), persistence, key, DefaultReceiverToken)
	if err != nil {
		t.Fatalf("create persistent store: %v", err)
	}
	peer := models.OCPICredentials{
		Token: "CPO_TO_EMSP_TOKEN",
		URL:   "http://localhost:8081/ocpi/versions",
		Roles: []models.OCPIRole{{Role: "CPO", BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Test CPO"}, CountryCode: "IN", PartyID: "TST"}},
	}
	issuedToken, err := store.RegisterPeerContext(context.Background(), peer, false)
	if err != nil {
		t.Fatalf("register peer: %v", err)
	}
	if !persistence.found || persistence.peer.Token != "" {
		t.Fatal("peer Credentials were not persisted without plaintext token")
	}
	if bytes.Contains(persistence.encryptedPeer, []byte(peer.Token)) || bytes.Contains(persistence.encryptedIssued, []byte(issuedToken)) {
		t.Fatal("persisted ciphertext contains a plaintext token")
	}
	restored, err := NewPersistentPeerCredentialsStore(context.Background(), persistence, key, DefaultReceiverToken)
	if err != nil {
		t.Fatalf("restore persistent store: %v", err)
	}
	if !restored.IsRegistered() || restored.OwnToken() != issuedToken || restored.PeerToken() != peer.Token {
		t.Fatal("persisted eMSP peer Credentials were not restored")
	}
	if !restored.AuthorizesCredentials(testAuthorizationHeader(issuedToken)) {
		t.Fatal("restored issued token did not authorize Credentials requests")
	}
	if restored.AuthorizesCredentials(testAuthorizationHeader(DefaultReceiverToken)) {
		t.Fatal("bootstrap token must be invalidated for Credentials after registration")
	}
	if err := restored.DeletePeerContext(context.Background()); err != nil {
		t.Fatalf("delete persisted peer: %v", err)
	}
	if restored.IsRegistered() || persistence.found || restored.OwnToken() != DefaultReceiverToken {
		t.Fatal("DELETE did not clear persisted peer state and restore bootstrap token")
	}
}