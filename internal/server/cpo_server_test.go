package server

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/ocpi-poc/internal/config"
	cpo "example.com/ocpi-poc/internal/cpo"
	"example.com/ocpi-poc/internal/models"
)

func TestNewCPOServerRoutes(t *testing.T) {
	locations := []models.Location{
		{
			ID:      "LOC01",
			Name:    "Koramangala Fast Charge Hub",
			City:    "Bengaluru",
			Country: "IND",
		},
		{
			ID:      "LOC02",
			Name:    "Whitefield Tech Park Charger",
			City:    "Bengaluru",
			Country: "IND",
		},
	}

	e := NewCPOServer(locations)

	tests := []struct {
		name          string
		path          string
		wantStatus    int
		wantBody      string
		bootstrapAuth bool
	}{
		{
			name:       "Home page",
			path:       "/",
			wantStatus: http.StatusOK,
			wantBody:   "Mock CPO is running",
		},
		{
			name:       "List locations",
			path:       "/api/locations",
			wantStatus: http.StatusOK,
			wantBody:   "LOC01",
		},
		{
			name:       "Get existing location",
			path:       "/api/locations/LOC01",
			wantStatus: http.StatusOK,
			wantBody:   "Koramangala Fast Charge Hub",
		},
		{
			name:       "Get notexistent location",
			path:       "/api/locations/UNKNOWN",
			wantStatus: http.StatusNotFound,
			wantBody:   "location not found",
		},
		{
			name:       "Swagger UI",
			path:       "/swagger/index.html",
			wantStatus: http.StatusOK,
			wantBody:   "Swagger",
		},
		{
			name:          "OCPI versions discovery",
			path:          "/ocpi/versions",
			wantStatus:    http.StatusOK,
			wantBody:      "2.2.1",
			bootstrapAuth: true,
		},
		{
			name:          "OCPI version details discovery",
			path:          "/ocpi/2.2.1",
			wantStatus:    http.StatusOK,
			wantBody:      "credentials",
			bootstrapAuth: true,
		},
		{
			name:       "OCPI Locations requires token",
			path:       "/ocpi/2.2.1/locations",
			wantStatus: http.StatusUnauthorized,
			wantBody:   "2004",
		},
		{
			name:       "OCPI Credentials requires token",
			path:       "/ocpi/2.2.1/credentials",
			wantStatus: http.StatusUnauthorized,
			wantBody:   "2004",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if strings.HasPrefix(tt.path, "/ocpi/") {
				req.Header.Set("X-Request-ID", "cpo-test-request")
				req.Header.Set("X-Correlation-ID", "cpo-test-correlation")
			}
			if tt.bootstrapAuth {
				req.Header.Set("Authorization", config.AuthHeader())
			}
			rec := httptest.NewRecorder()

			e.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf(
					"expected status %d, got %d. Response: %s",
					tt.wantStatus,
					rec.Code,
					rec.Body.String(),
				)
			}

			if !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf(
					"expected response to contain %q, got %q",
					tt.wantBody,
					rec.Body.String(),
				)
			}
			if tt.bootstrapAuth {
				if rec.Header().Get("X-Request-ID") != "cpo-test-request" {
					t.Error("CPO discovery did not echo X-Request-ID")
				}
				if rec.Header().Get("X-Correlation-ID") != "cpo-test-correlation" {
					t.Error("CPO discovery did not echo X-Correlation-ID")
				}
			}
		})
	}
}

func TestCPODiscoveryRequiresMessageIDHeaders(t *testing.T) {
	e := NewCPOServer(nil)
	req := httptest.NewRequest(http.MethodGet, "/ocpi/versions", nil)
	req.Header.Set("Authorization", config.AuthHeader())
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when OCPI message IDs are missing, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Request-ID") != "" || rec.Header().Get("X-Correlation-ID") != "" {
		t.Fatal("configuration error response must not echo message-ID headers")
	}
}

func TestCPODiscoveryRejectsInvalidTokenWithoutMessageHeaders(t *testing.T) {
	e := NewCPOServer(nil)
	req := httptest.NewRequest(http.MethodGet, "/ocpi/versions", nil)
	req.Header.Set("Authorization", "Token aW52YWxpZA==")
	req.Header.Set("X-Request-ID", "cpo-invalid-request")
	req.Header.Set("X-Correlation-ID", "cpo-invalid-correlation")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid discovery token, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Request-ID") != "" || rec.Header().Get("X-Correlation-ID") != "" {
		t.Fatal("configuration 401 response must not echo message-ID headers")
	}
}

func TestCPOServerOCPIGetObjectRoutes(t *testing.T) {
	locations := []models.Location{{
		ID:          "LOC01",
		Name:        "Demo Location",
		Address:     "10 Demo Street",
		City:        "Bengaluru",
		Country:     "IND",
		Latitude:    12.9,
		Longitude:   77.5,
		LastUpdated: "2025-01-01T00:00:00Z",
		EVSEs: []models.EVSE{{
			UID:         "EVSE-001-A",
			Status:      "AVAILABLE",
			LastUpdated: "2025-01-01T00:00:00Z",
			Connectors: []models.Connector{{
				ID:          "1",
				Standard:    "IEC_62196_T2",
				Format:      "SOCKET",
				PowerType:   "AC_3_PHASE",
				MaxVoltage:  230,
				MaxAmperage: 32,
				MaxKW:       22,
				LastUpdated: "2025-01-01T00:00:00Z",
			}},
		}},
	}}
	e := NewCPOServer(locations)

	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantData   string
	}{
		{
			name:       "Location object",
			path:       "/ocpi/2.2.1/locations/LOC01",
			wantStatus: http.StatusOK,
			wantData:   `"id":"LOC01"`,
		},
		{
			name:       "EVSE object",
			path:       "/ocpi/2.2.1/locations/LOC01/EVSE-001-A",
			wantStatus: http.StatusOK,
			wantData:   `"uid":"EVSE-001-A"`,
		},
		{
			name:       "Connector object",
			path:       "/ocpi/2.2.1/locations/LOC01/EVSE-001-A/1",
			wantStatus: http.StatusOK,
			wantData:   `"max_electric_power":22000`,
		},
		{
			name:       "Unknown location",
			path:       "/ocpi/2.2.1/locations/UNKNOWN",
			wantStatus: http.StatusNotFound,
			wantData:   `"status_code":2003`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			req.Header.Set("Authorization", config.AuthHeader())
			req.Header.Set("X-Request-ID", "cpo-object-request")
			req.Header.Set("X-Correlation-ID", "cpo-object-correlation")
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected HTTP %d, got %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tt.wantData) {
				t.Fatalf("response does not contain %q: %s", tt.wantData, rec.Body.String())
			}
			if rec.Header().Get("X-Request-ID") != "cpo-object-request" {
				t.Errorf("X-Request-ID = %q, want echoed request ID", rec.Header().Get("X-Request-ID"))
			}
			if rec.Header().Get("X-Correlation-ID") != "cpo-object-correlation" {
				t.Errorf("X-Correlation-ID = %q, want echoed correlation ID", rec.Header().Get("X-Correlation-ID"))
			}
		})
	}
}

func TestCPOServerAcceptsCPOInitiatedSenderToken(t *testing.T) {
	senderStore := cpo.NewPeerRegistrationStore()
	sentToken, err := senderStore.PrepareSentToken(context.Background(), "http://emsp.example.test/ocpi/versions")
	if err != nil {
		t.Fatalf("prepare CPO sender token: %v", err)
	}
	e := NewCPOServerWithPeerRegistration(nil, nil, senderStore)
	req := httptest.NewRequest(http.MethodGet, "/ocpi/versions", nil)
	req.Header.Set("Authorization", "Token "+base64.StdEncoding.EncodeToString([]byte(sentToken)))
	req.Header.Set("X-Request-ID", "cpo-sender-test-request")
	req.Header.Set("X-Correlation-ID", "cpo-sender-test-correlation")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected CPO sender token to authorize Versions, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "2.2.1") {
		t.Fatalf("expected OCPI 2.2.1 response, got %s", rec.Body.String())
	}
}
