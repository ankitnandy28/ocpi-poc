package emsp

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/ocpi-poc/internal/models"

	"github.com/labstack/echo/v5"
)

func newTestLocationReceiverServer() *echo.Echo {
	e := echo.New()
	receiver := NewLocationReceiver(
		NewLocationStore(),
		"TOKEN_B",
	)
	receiver.RegisterRoutes(e)
	return e
}

func performReceiverRequest(
	e *echo.Echo,
	method string,
	path string,
	body []byte,
	authenticated bool,
	includeRequestIDs bool,
) *httptest.ResponseRecorder {
	req := httptest.NewRequest(
		method,
		path,
		bytes.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")
	if authenticated {
		encodedToken := base64.StdEncoding.EncodeToString(
			[]byte("TOKEN_B"),
		)
		req.Header.Set(
			"Authorization",
			"Token "+encodedToken,
		)
	}
	if includeRequestIDs {
		req.Header.Set("X-Request-ID", "request-123")
		req.Header.Set("X-Correlation-ID", "correlation-456")
	}
	recorder := httptest.NewRecorder()
	e.ServeHTTP(recorder, req)
	return recorder
}

func TestLocationReceiverPutAndGet(t *testing.T) {
	e := newTestLocationReceiverServer()
	location := testOCPIStoreLocation()
	body, err := json.Marshal(location)
	if err != nil {
		t.Fatalf("could not marshal Location: %v", err)
	}
	path := "/ocpi/2.2.1/locations/IN/ABC/LOC001"
	putResponse := performReceiverRequest(
		e,
		http.MethodPut,
		path,
		body,
		true,
		true,
	)
	if putResponse.Code != http.StatusCreated {
		t.Fatalf(
			"PUT status = %d, want %d. Body: %s",
			putResponse.Code,
			http.StatusCreated,
			putResponse.Body.String(),
		)
	}
	if putResponse.Header().Get("X-Request-ID") != "request-123" {
		t.Error("PUT response did not echo X-Request-ID")
	}
	if putResponse.Header().Get("X-Correlation-ID") != "correlation-456" {
		t.Error("PUT response did not echo X-Correlation-ID")
	}
	getResponse := performReceiverRequest(
		e,
		http.MethodGet,
		path,
		nil,
		true,
		true,
	)
	if getResponse.Code != http.StatusOK {
		t.Fatalf(
			"GET status = %d, want %d. Body: %s",
			getResponse.Code,
			http.StatusOK,
			getResponse.Body.String(),
		)
	}

	var result struct {
		StatusCode int                 `json:"status_code"`
		Data       models.OCPILocation `json:"data"`
	}
	if err := json.Unmarshal(getResponse.Body.Bytes(), &result); err != nil {
		t.Fatalf("could not decode GET response: %v", err)
	}
	if result.StatusCode != 1000 {
		t.Errorf("OCPI status code = %d, want 1000", result.StatusCode)
	}
	if result.Data.ID != "LOC001" {
		t.Errorf("Location ID = %q, want LOC001", result.Data.ID)
	}
	if result.Data.Name != location.Name {
		t.Errorf("Location name = %q, want %q", result.Data.Name, location.Name)
	}
}

func TestLocationReceiverPatch(t *testing.T) {
	e := newTestLocationReceiverServer()
	location := testOCPIStoreLocation()

	body, err := json.Marshal(location)
	if err != nil {
		t.Fatalf("could not marshal Location: %v", err)
	}
	path := "/ocpi/2.2.1/locations/IN/ABC/LOC001"

	putResponse := performReceiverRequest(
		e,
		http.MethodPut,
		path,
		body,
		true,
		true,
	)
	if putResponse.Code != http.StatusCreated {
		t.Fatalf("initial PUT failed: %s", putResponse.Body.String())
	}
	patch := []byte(`{
		"name": "Updated Bengaluru Station",
		"last_updated": "2026-12-23T12:00:00Z"
	}`)
	patchResponse := performReceiverRequest(
		e,
		http.MethodPatch,
		path,
		patch,
		true,
		true,
	)
	if patchResponse.Code != http.StatusOK {
		t.Fatalf(
			"PATCH status = %d, want %d. Body: %s",
			patchResponse.Code,
			http.StatusOK,
			patchResponse.Body.String(),
		)
	}
	getResponse := performReceiverRequest(
		e,
		http.MethodGet,
		path,
		nil,
		true,
		true,
	)
	var result struct {
		Data models.OCPILocation `json:"data"`
	}
	if err := json.Unmarshal(getResponse.Body.Bytes(), &result); err != nil {
		t.Fatalf("could not decode updated Location: %v", err)
	}
	if result.Data.Name != "Updated Bengaluru Station" {
		t.Errorf("PATCH did not update name: %q", result.Data.Name)
	}
	if result.Data.Address != location.Address {
		t.Errorf("PATCH unexpectedly changed address: %q", result.Data.Address)
	}
}

func TestLocationReceiverRejectsInvalidToken(t *testing.T) {
	e := newTestLocationReceiverServer()
	response := performReceiverRequest(
		e,
		http.MethodGet,
		"/ocpi/2.2.1/locations/IN/ABC/LOC001",
		nil,
		false,
		true,
	)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf(
			"status = %d, want %d",
			response.Code,
			http.StatusUnauthorized,
		)
	}
	if response.Header().Get("X-Request-ID") != "request-123" || response.Header().Get("X-Correlation-ID") != "correlation-456" {
		t.Fatal("Locations 401 response did not echo the request message IDs")
	}
	var envelope models.OCPIResponse
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode invalid-token response: %v", err)
	}
	if envelope.StatusCode != ocpiUnknownToken {
		t.Fatalf("invalid-token OCPI status = %d, want %d", envelope.StatusCode, ocpiUnknownToken)
	}
}

func TestLocationReceiverRequiresRequestIDs(t *testing.T) {
	e := newTestLocationReceiverServer()

	response := performReceiverRequest(
		e,
		http.MethodGet,
		"/ocpi/2.2.1/locations/IN/ABC/LOC001",
		nil,
		true,
		false,
	)
	if response.Code != http.StatusBadRequest {
		t.Fatalf(
			"status = %d, want %d",
			response.Code,
			http.StatusBadRequest,
		)
	}
}

func TestLocationReceiverRejectsMismatchedLocationIdentity(t *testing.T) {
	e := newTestLocationReceiverServer()
	location := testOCPIStoreLocation()
	body, err := json.Marshal(location)
	if err != nil {
		t.Fatalf("could not marshal Location: %v", err)
	}
	response := performReceiverRequest(
		e,
		http.MethodPut,
		"/ocpi/2.2.1/locations/IN/ABC/DIFFERENT_ID",
		body,
		true,
		true,
	)
	if response.Code != http.StatusBadRequest {
		t.Fatalf(
			"status = %d, want %d",
			response.Code,
			http.StatusBadRequest,
		)
	}
}
