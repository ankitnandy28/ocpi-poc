package discovery

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/ocpi-poc/internal/models"

	"github.com/labstack/echo/v5"
)

func TestGetVersions(t *testing.T) {
	e := echo.New()
	h := NewHandler("http://localhost:8081/")
	e.GET("/ocpi/versions", h.GetVersions)
	req := httptest.NewRequest(
		http.MethodGet,
		"/ocpi/versions",
		nil,
	)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf(
			"expected status 200, got %d",
			rec.Code,
		)
	}

	var got models.OCPIVersionsReply
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf(
			"failed to decode response: %v",
			err,
		)
	}

	if got.StatusCode != 1000 {
		t.Errorf(
			"expected OCPI status code 1000, got %d",
			got.StatusCode,
		)
	}

	if len(got.Data) != 1 {
		t.Fatalf(
			"expected 1 supported version, got %d",
			len(got.Data),
		)
	}

	if got.Data[0].Version != "2.3.0" {
		t.Errorf(
			"expected version 2.3.0, got %s",
			got.Data[0].Version,
		)
	}

	expectedURL := "http://localhost:8081/ocpi/2.3.0"

	if got.Data[0].URL != expectedURL {
		t.Errorf(
			"expected URL %s, got %s",
			expectedURL,
			got.Data[0].URL,
		)
	}
	if _, err := time.Parse(time.RFC3339, got.Timestamp); err != nil {
		t.Errorf(
			"expected valid RFC3339 timestamp, got %q",
			got.Timestamp,
		)
	}
}

func TestGetVersionDetails(t *testing.T) {
	e := echo.New()
	h := NewHandler("http://localhost:8081/")
	e.GET("/ocpi/2.3.0", h.GetVersionDetails)
	req := httptest.NewRequest(
		http.MethodGet,
		"/ocpi/2.3.0",
		nil,
	)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf(
			"expected status 200, got %d",
			rec.Code,
		)
	}

	var got models.OCPIVersionDetailsReply
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf(
			"failed to decode response: %v",
			err,
		)
	}
	if got.StatusCode != 1000 {
		t.Errorf(
			"expected OCPI status code 1000, got %d",
			got.StatusCode,
		)
	}
	if got.Data.Version != "2.3.0" {
		t.Errorf(
			"expected version 2.3.0, got %s",
			got.Data.Version,
		)
	}
	if len(got.Data.Endpoints) != 2 {
		t.Fatalf(
			"expected 2 endpoints, got %d",
			len(got.Data.Endpoints),
		)
	}
	expectedEndpoints := []models.OCPIEndpoint{
		{
			Identifier: "credentials",
			Role:       "RECEIVER",
			URL:        "http://localhost:8081/ocpi/2.3.0/credentials",
		},
		{
			Identifier: "locations",
			Role:       "SENDER",
			URL:        "http://localhost:8081/ocpi/2.3.0/locations",
		},
	}

	for i, expected := range expectedEndpoints {
		actual := got.Data.Endpoints[i]
		if actual.Identifier != expected.Identifier {
			t.Errorf(
				"endpoint %d: expected identifier %s, got %s",
				i,
				expected.Identifier,
				actual.Identifier,
			)
		}
		if actual.Role != expected.Role {
			t.Errorf(
				"endpoint %d: expected role %s, got %s",
				i,
				expected.Role,
				actual.Role,
			)
		}
		if actual.URL != expected.URL {
			t.Errorf(
				"endpoint %d: expected URL %s, got %s",
				i,
				expected.URL,
				actual.URL,
			)
		}
	}
	if _, err := time.Parse(time.RFC3339, got.Timestamp); err != nil {
		t.Errorf(
			"expected valid RFC3339 timestamp, got %q",
			got.Timestamp,
		)
	}
}
