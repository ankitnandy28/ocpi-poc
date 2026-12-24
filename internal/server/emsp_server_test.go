package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	emspservice "example.com/ocpi-poc/internal/emsp"
	"example.com/ocpi-poc/internal/models"
)

func TestNewEMSPServerRoutes(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Token VE9LRU5fQw==" {
			t.Errorf("unexpected Authorization header: %s", got)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status_code":1000,"status_message":"Success","timestamp":"2026-12-23T00:00:00Z","data":[{"country_code":"IN","party_id":"DEM","id":"LOC01","address":"1 Demo Street","city":"Bengaluru","country":"IND","coordinates":{"latitude":"12.900000","longitude":"77.500000"},"time_zone":"Asia/Kolkata","evses":[],"last_updated":"2025-01-01T00:00:00Z"},{"country_code":"IN","party_id":"DEM","id":"LOC02","address":"2 Demo Street","city":"Bengaluru","country":"IND","coordinates":{"latitude":"12.910000","longitude":"77.510000"},"time_zone":"Asia/Kolkata","evses":[],"last_updated":"2025-01-01T00:00:00Z"}]}`)
	}))
	defer upstream.Close()

	state := emspservice.NewRuntimeState(models.EMSPKnownEndpoints{
		BaseURL:       upstream.URL,
		ReceiverToken: emspservice.DefaultReceiverToken,
		LocationsURL:  upstream.URL + "/ocpi/2.2.1/locations",
		RegisteredTok: "TOKEN_C",
	})
	client := emspservice.NewClient(time.Second)
	locationStore := emspservice.NewLocationStore()
	e := NewEMSPServer(client, state, "http://localhost:8083", locationStore)

	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantBody   string
	}{
		{name: "Home page", path: "/", wantStatus: http.StatusOK, wantBody: "Mock eMSP is running"},
		{name: "Registration state", path: "/emsp/state", wantStatus: http.StatusOK, wantBody: upstream.URL},
		{name: "Locations retrieval", path: "/emsp/locations", wantStatus: http.StatusOK, wantBody: "LOC01"},
		{name: "Swagger UI", path: "/swagger/index.html", wantStatus: http.StatusOK, wantBody: "Swagger UI"},
		{name: "OCPI versions discovery", path: "/ocpi/versions", wantStatus: http.StatusOK, wantBody: "2.2.1"},
		{name: "OCPI version details", path: "/ocpi/2.2.1", wantStatus: http.StatusOK, wantBody: "RECEIVER"},
		{name: "Symmetric Credentials GET", path: "/ocpi/2.2.1/credentials", wantStatus: http.StatusOK, wantBody: "TOKEN_B"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if strings.HasPrefix(tt.path, "/ocpi/") {
				encoded := base64.StdEncoding.EncodeToString([]byte(emspservice.DefaultReceiverToken))
				req.Header.Set("Authorization", "Token "+encoded)
				req.Header.Set("X-Request-ID", "emsp-test-request")
				req.Header.Set("X-Correlation-ID", "emsp-test-correlation")
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d. Response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantBody != "" && !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("expected response to contain %q, got %q", tt.wantBody, rec.Body.String())
			}
			if strings.HasPrefix(tt.path, "/ocpi/") {
				if rec.Header().Get("X-Request-ID") != "emsp-test-request" {
					t.Error("eMSP discovery did not echo X-Request-ID")
				}
				if rec.Header().Get("X-Correlation-ID") != "emsp-test-correlation" {
					t.Error("eMSP discovery did not echo X-Correlation-ID")
				}
			}
			if tt.path == "/emsp/locations" {
				var result models.EMSPReply
				if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
					t.Fatalf("could not decode eMSP response: %v", err)
				}
				if result.LocationCount != 2 {
					t.Errorf("expected 2 locations, got %d", result.LocationCount)
				}
			}
			if tt.path == "/emsp/state" && strings.Contains(rec.Body.String(), "TOKEN_C") {
				t.Error("registration token must not be exposed")
			}
			if tt.path == "/ocpi/2.2.1" {
				var details models.OCPIVersionDetailsReply
				if err := json.Unmarshal(rec.Body.Bytes(), &details); err != nil {
					t.Fatalf("decode eMSP Version Details: %v", err)
				}
				foundCredentials, foundLocations := false, false
				for _, endpoint := range details.Data.Endpoints {
					if endpoint.Identifier == "credentials" && endpoint.Role == "RECEIVER" {
						foundCredentials = true
					}
					if endpoint.Identifier == "locations" && endpoint.Role == "RECEIVER" {
						foundLocations = true
					}
				}
				if !foundCredentials || !foundLocations {
					t.Errorf("eMSP Version Details must advertise Credentials and Locations RECEIVER endpoints: %+v", details.Data.Endpoints)
				}
			}
		})
	}
	if locationStore.Count() != 2 {
		t.Fatalf("expected GetLocations to cache 2 received locations, got %d", locationStore.Count())
	}
	if _, exists := locationStore.GetLocation("IN", "DEM", "LOC01"); !exists {
		t.Fatal("expected LOC01 to be cached by the eMSP")
	}
}

func TestNewEMSPServerLocationsUnavailableBeforeRegistration(t *testing.T) {
	state := emspservice.NewRuntimeState(models.EMSPKnownEndpoints{
		ReceiverToken: emspservice.DefaultReceiverToken,
	})
	e := NewEMSPServer(emspservice.NewClient(time.Second), state, "http://localhost:8083")
	req := httptest.NewRequest(http.MethodGet, "/emsp/locations", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 before registration, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestEMSPDiscoveryRejectsInvalidToken(t *testing.T) {
	state := emspservice.NewRuntimeState(models.EMSPKnownEndpoints{ReceiverToken: emspservice.DefaultReceiverToken})
	e := NewEMSPServer(emspservice.NewClient(time.Second), state, "http://localhost:8083")
	req := httptest.NewRequest(http.MethodGet, "/ocpi/versions", nil)
	req.Header.Set("Authorization", "Token aW52YWxpZA==")
	req.Header.Set("X-Request-ID", "emsp-invalid-request")
	req.Header.Set("X-Correlation-ID", "emsp-invalid-correlation")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid discovery token, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Request-ID") != "" || rec.Header().Get("X-Correlation-ID") != "" {
		t.Fatal("configuration 401 response must not echo message-ID headers")
	}
}

func TestEMSPDiscoveryAcceptsPeerIssuedTokenAfterCredentialsRegistration(t *testing.T) {
	peerStore := emspservice.NewPeerCredentialsStore(emspservice.DefaultReceiverToken)
	peer := models.OCPICredentials{
		Token: "CPO_TO_EMSP_TOKEN",
		URL:   "http://localhost:8081/ocpi/versions",
		Roles: []models.OCPIRole{{
			Role:            "CPO",
			BusinessDetails: models.OCPIPartyBusinessDetails{Name: "Test CPO"},
			CountryCode:     "IN",
			PartyID:         "TST",
		}},
	}
	issuedToken, err := peerStore.RegisterPeerContext(context.Background(), peer, false)
	if err != nil {
		t.Fatalf("register peer Credentials: %v", err)
	}
	state := emspservice.NewRuntimeState(models.EMSPKnownEndpoints{ReceiverToken: emspservice.DefaultReceiverToken})
	e := NewEMSPServerWithPeerCredentials(
		emspservice.NewClient(time.Second),
		state,
		"http://localhost:8083",
		emspservice.NewLocationStore(),
		peerStore,
	)
	req := httptest.NewRequest(http.MethodGet, "/ocpi/versions", nil)
	req.Header.Set("Authorization", "Token "+base64.StdEncoding.EncodeToString([]byte(issuedToken)))
	req.Header.Set("X-Request-ID", "peer-token-request")
	req.Header.Set("X-Correlation-ID", "peer-token-correlation")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("discovery request with peer-issued token returned %d: %s", rec.Code, rec.Body.String())
	}
}
