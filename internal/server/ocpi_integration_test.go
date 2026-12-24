package server

// These integration tests start both echo apps on loopback ports and do registration plus authenticated module calls end to end

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/ocpi-poc/internal/config"
	"example.com/ocpi-poc/internal/cpo"
	"example.com/ocpi-poc/internal/credentials"
	emspservice "example.com/ocpi-poc/internal/emsp"
	"example.com/ocpi-poc/internal/models"
)

const integrationCPOBootstrap = "CPO_INTEGRATION_BOOTSTRAP_2026"

func reserveIntegrationListener(t *testing.T) (net.Listener, string, string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve integration listener: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatalf("read integration listener port: %v", err)
	}
	return listener, "http://" + listener.Addr().String(), port
}

func startIntegrationServer(t *testing.T, listener net.Listener, handler http.Handler) *httptest.Server {
	t.Helper()
	server := httptest.NewUnstartedServer(handler)
	server.Listener = listener
	server.Start()
	t.Cleanup(server.Close)
	return server
}

// this func below covering the default demo direction: the emsp registers with cpo and then gets its locations
func TestTwoServerEMSPInitiatedRegistrationAndLocationPull(t *testing.T) {
	t.Setenv("CPO_HOST", "127.0.0.1")
	t.Setenv("OCPI_TOKEN", integrationCPOBootstrap)
	cpoListener, _, cpoPort := reserveIntegrationListener(t)
	t.Setenv("CPO_PORT", cpoPort)
	cpoTokenStore := credentials.NewTokenStore()
	cpoHandler := NewCPOServer(cpo.BuildLocations(5), cpoTokenStore)
	cpoHTTP := startIntegrationServer(t, cpoListener, cpoHandler)
	locationStore := emspservice.NewLocationStore()
	peerStore := emspservice.NewPeerCredentialsStore(emspservice.DefaultReceiverToken)
	emspListener, emspURL, _ := reserveIntegrationListener(t)
	emspState := emspservice.NewRuntimeState(models.EMSPKnownEndpoints{
		BaseURL:       cpoHTTP.URL,
		BootstrapTok:  integrationCPOBootstrap,
		ReceiverToken: emspservice.DefaultReceiverToken,
	})
	client := emspservice.NewClient(3 * time.Second)
	emspHandler := NewEMSPServerWithPeerCredentials(client, emspState, emspURL, locationStore, peerStore)
	emspHTTP := startIntegrationServer(t, emspListener, emspHandler)

	registered, err := client.RegisterWith(cpoHTTP.URL, integrationCPOBootstrap, emspHTTP.URL)
	if err != nil {
		t.Fatalf("eMSP-to-CPO Credentials registration failed: %v", err)
	}
	emspState.Set(registered)

	response, err := http.Get(emspHTTP.URL + "/emsp/locations")
	if err != nil {
		t.Fatalf("call eMSP local Locations demo endpoint: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("eMSP Locations endpoint returned HTTP %d", response.StatusCode)
	}
	var result models.EMSPReply
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("decode eMSP Locations result: %v", err)
	}
	if result.LocationCount != 5 {
		t.Fatalf("eMSP received %d locations; want 5", result.LocationCount)
	}
	if !cpoTokenStore.IsRegistered() {
		t.Fatal("CPO did not persist the incoming eMSP registration in its token store")
	}
	if _, found := locationStore.GetLocation("IN", config.PartyID, "LOC01"); !found {
		t.Fatal("eMSP did not store the first retrieved Location")
	}
	if registered.LocationsURL != cpoHTTP.URL+models.OCPIProtocolVersionPath+"/locations" {
		t.Fatalf("discovered Locations URL = %q", registered.LocationsURL)
	}
}

// this func covering the reverse handshake, cpo credentials Get/Put token rotation and DELETE cleanup.
func TestTwoServerCPOInitiatedCredentialsLifecycle(t *testing.T) {
	t.Setenv("CPO_HOST", "127.0.0.1")
	t.Setenv("OCPI_TOKEN", integrationCPOBootstrap)
	cpoListener, _, cpoPort := reserveIntegrationListener(t)
	t.Setenv("CPO_PORT", cpoPort)
	senderStore := cpo.NewPeerRegistrationStore()
	cpoTokenStore := credentials.NewTokenStore()
	cpoHandler := NewCPOServerWithPeerRegistration(cpo.BuildLocations(3), cpoTokenStore, senderStore)
	cpoHTTP := startIntegrationServer(t, cpoListener, cpoHandler)
	peerStore := emspservice.NewPeerCredentialsStore(emspservice.DefaultReceiverToken)
	locationStore := emspservice.NewLocationStore()
	emspListener, emspURL, _ := reserveIntegrationListener(t)
	emspState := models.EMSPKnownEndpoints{
		BaseURL:       cpoHTTP.URL,
		BootstrapTok:  integrationCPOBootstrap,
		ReceiverToken: emspservice.DefaultReceiverToken,
	}
	client := emspservice.NewClient(3 * time.Second)
	emspHandler := NewEMSPServerWithPeerCredentials(client, emspservice.NewRuntimeState(emspState), emspURL, locationStore, peerStore)
	emspHTTP := startIntegrationServer(t, emspListener, emspHandler)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	sender := cpo.NewCredentialsSender(senderStore, 3*time.Second)
	if err := sender.Register(ctx, emspHTTP.URL, emspservice.DefaultReceiverToken, cpoHTTP.URL); err != nil {
		t.Fatalf("CPO-to-eMSP Credentials registration failed: %v", err)
	}
	if !senderStore.IsRegistered() || !peerStore.IsRegistered() {
		t.Fatal("both parties should retain the completed CPO-initiated registration")
	}

	// cpo has to return the token it issued to emsp from its own credentials GET endpoint, even when cpo started registration
	getRequest, err := http.NewRequest(http.MethodGet, cpoHTTP.URL+models.OCPIProtocolVersionPath+"/credentials", nil)
	if err != nil {
		t.Fatalf("create CPO Credentials GET request: %v", err)
	}
	getRequest.Header.Set("Authorization", "Token "+base64.StdEncoding.EncodeToString([]byte(senderStore.SentToken())))
	getRequest.Header.Set("X-Request-ID", "cpo-initiated-get-request")
	getRequest.Header.Set("X-Correlation-ID", "cpo-initiated-get-correlation")
	getResponse, err := http.DefaultClient.Do(getRequest)
	if err != nil {
		t.Fatalf("CPO Credentials GET request failed: %v", err)
	}
	var ownCredentials models.OCPICredentialsReply
	decodeErr := json.NewDecoder(getResponse.Body).Decode(&ownCredentials)
	_ = getResponse.Body.Close()
	if decodeErr != nil {
		t.Fatalf("decode CPO Credentials GET: %v", decodeErr)
	}
	if getResponse.StatusCode != http.StatusOK || ownCredentials.StatusCode != credentials.StatusSuccess || ownCredentials.Data.Token != senderStore.SentToken() {
		t.Fatalf("CPO Credentials GET returned wrong token or status: HTTP %d, OCPI %d", getResponse.StatusCode, ownCredentials.StatusCode)
	}

	peerCredentials, err := sender.GetCredentials(ctx)
	if err != nil {
		t.Fatalf("CPO GET peer Credentials failed: %v", err)
	}
	if len(peerCredentials.Roles) != 1 || !strings.EqualFold(peerCredentials.Roles[0].Role, "EMSP") {
		t.Fatalf("unexpected eMSP Credentials roles: %+v", peerCredentials.Roles)
	}

	oldSentToken := senderStore.SentToken()
	oldPeerToken := senderStore.PeerToken()
	if err := sender.UpdateCredentials(ctx, cpoHTTP.URL); err != nil {
		t.Fatalf("CPO PUT peer Credentials/token rotation failed: %v", err)
	}
	if senderStore.SentToken() == oldSentToken || senderStore.PeerToken() == oldPeerToken {
		t.Fatal("Credentials PUT did not rotate both tokens")
	}
	if !peerStore.IsRegistered() {
		t.Fatal("eMSP lost incoming peer registration after successful token rotation")
	}

	if _, err := sender.GetCredentials(ctx); err != nil {
		t.Fatalf("CPO GET Credentials after token rotation failed: %v", err)
	}
	if err := sender.Unregister(ctx); err != nil {
		t.Fatalf("CPO DELETE peer Credentials failed: %v", err)
	}
	if senderStore.IsRegistered() || peerStore.IsRegistered() {
		t.Fatal("DELETE should remove the peer registration from both parties")
	}
}
