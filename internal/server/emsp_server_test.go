package server

import (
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
		fmt.Fprint(w, `{"status_code":1000,"status_message":"Success","timestamp":"2026-12-23T00:00:00Z","data":[{"id":"LOC01"},{"id":"LOC02"}]}`)
	}))
	defer upstream.Close()

	state := emspservice.NewRuntimeState(models.EMSPKnownEndpoints{
		BaseURL:       upstream.URL,
		ReceiverToken: emspservice.DefaultReceiverToken,
		LocationsURL:  upstream.URL + "/ocpi/2.3.0/locations",
		RegisteredTok: "TOKEN_C",
	})
	client := emspservice.NewClient(time.Second)
	e := NewEMSPServer(client, state, "http://localhost:8083")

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
		{name: "OCPI versions discovery", path: "/ocpi/versions", wantStatus: http.StatusOK, wantBody: "2.3.0"},
		{name: "OCPI version details", path: "/ocpi/2.3.0", wantStatus: http.StatusOK, wantBody: "RECEIVER"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d. Response: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantBody != "" && !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("expected response to contain %q, got %q", tt.wantBody, rec.Body.String())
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
		})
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
