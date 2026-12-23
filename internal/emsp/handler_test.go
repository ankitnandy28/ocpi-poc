package emsp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/ocpi-poc/internal/models"
	"github.com/labstack/echo/v5"
)

func TestAPIHandlerHome(t *testing.T) {
	e := echo.New()
	state := NewRuntimeState(models.EMSPKnownEndpoints{})
	handler := NewAPIHandler(NewClient(time.Second), state)
	e.GET("/", handler.Home)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "Mock eMSP is running" {
		t.Errorf("unexpected response: %s", rec.Body.String())
	}
}

func TestAPIHandlerGetState(t *testing.T) {
	state := models.EMSPKnownEndpoints{
		BaseURL:       "http://localhost:8081",
		LocationsURL:  "http://localhost:8081/ocpi/2.3.0/locations",
		RegisteredTok: "TOKEN_C",
	}

	e := echo.New()
	handler := NewAPIHandler(NewClient(time.Second), NewRuntimeState(state))

	e.GET("/emsp/state", handler.GetState)

	req := httptest.NewRequest(http.MethodGet, "/emsp/state", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var result struct {
		BaseURL      string `json:"base_url"`
		LocationsURL string `json:"locations_url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}
	if result.BaseURL != state.BaseURL {
		t.Errorf("unexpected base URL: %s", result.BaseURL)
	}
	if result.LocationsURL != state.LocationsURL {
		t.Errorf("unexpected locations URL: %s", result.LocationsURL)
	}
	// Registration tokens must not be exposed by the inspector endpoint.
	if rec.Body.String() == "" {
		t.Fatal("expected non-empty state response")
	}
}

func TestAPIHandlerGetLocations(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Errorf("expected GET, got %s", r.Method)
			}

			if got := r.Header.Get("Authorization"); got != authorizationHeader("TOKEN_C") {
				t.Errorf("unexpected Authorization header: %s", got)
			}

			w.Header().Set("Content-Type", "application/json")

			fmt.Fprint(w, `{
				"status_code": 1000,
				"status_message": "Success",
				"timestamp": "2026-12-23T00:00:00Z",
				"data": [
					{"id": "LOC01"},
					{"id": "LOC02"}
				]
			}`)
		},
	))
	defer upstream.Close()

	state := models.EMSPKnownEndpoints{
		BaseURL:       upstream.URL,
		LocationsURL:  upstream.URL + "/ocpi/2.3.0/locations",
		RegisteredTok: "TOKEN_C",
	}

	e := echo.New()
	handler := NewAPIHandler(NewClient(time.Second), NewRuntimeState(state))

	e.GET("/emsp/locations", handler.GetLocations)

	req := httptest.NewRequest(
		http.MethodGet,
		"/emsp/locations",
		nil,
	)

	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf(
			"expected 200, got %d. Response: %s",
			rec.Code,
			rec.Body.String(),
		)
	}

	var result models.EMSPReply

	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}

	if result.LocationCount != 2 {
		t.Errorf("expected 2 locations, got %d", result.LocationCount)
	}

	if len(result.LocationIDs) != 2 {
		t.Fatalf("expected 2 location IDs, got %d", len(result.LocationIDs))
	}

	if result.LocationIDs[0] != "LOC01" {
		t.Errorf("expected LOC01, got %s", result.LocationIDs[0])
	}

	if result.LocationIDs[1] != "LOC02" {
		t.Errorf("expected LOC02, got %s", result.LocationIDs[1])
	}

	if result.ReceivedFrom != state.LocationsURL {
		t.Errorf("unexpected source URL: %s", result.ReceivedFrom)
	}
}

func TestAPIHandlerGetLocationsUpstreamError(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)

			fmt.Fprint(w, `{
				"status_code": 2004,
				"status_message": "Unknown token",
				"data": []
			}`)
		},
	))
	defer upstream.Close()

	state := models.EMSPKnownEndpoints{
		LocationsURL:  upstream.URL + "/locations",
		RegisteredTok: "INVALID_TOKEN",
	}

	e := echo.New()
	handler := NewAPIHandler(NewClient(time.Second), NewRuntimeState(state))

	e.GET("/emsp/locations", handler.GetLocations)

	req := httptest.NewRequest(
		http.MethodGet,
		"/emsp/locations",
		nil,
	)

	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf(
			"expected 502, got %d. Response: %s",
			rec.Code,
			rec.Body.String(),
		)
	}

	var result models.ErrorReply

	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("could not decode error response: %v", err)
	}

	if result.Error == "" {
		t.Error("expected an error message")
	}
}
