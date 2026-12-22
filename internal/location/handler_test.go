package location

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"

	"example.com/ocpi-poc/internal/models"
)

func TestListLocations(t *testing.T) {
	locations := []models.Location{
		{
			ID:   "LOC01",
			Name: "Koramangala Fast Charge Hub",
		},
		{
			ID:   "LOC02",
			Name: "Whitefield Tech Park Charger",
		},
	}

	e := echo.New()
	h := NewHandler(locations)

	e.GET("/api/locations", h.ListLocations)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/locations",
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

	var got []models.Location

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf(
			"expected 2 locations, got %d",
			len(got),
		)
	}

	if got[0].ID != "LOC01" {
		t.Errorf("expected LOC01, got %s", got[0].ID)
	}
}

func TestGetLocation(t *testing.T) {
	locations := []models.Location{
		{
			ID:   "LOC01",
			Name: "Koramangala Fast Charge Hub",
		},
	}

	e := echo.New()
	h := NewHandler(locations)

	e.GET("/api/locations/:id", h.GetLocation)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/locations/LOC01",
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

	var got models.Location

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if got.ID != "LOC01" {
		t.Errorf("expected LOC01, got %s", got.ID)
	}
}

func TestGetLocationNotFound(t *testing.T) {
	e := echo.New()
	h := NewHandler([]models.Location{})

	e.GET("/api/locations/:id", h.GetLocation)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/locations/UNKNOWN",
		nil,
	)

	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf(
			"expected status 404, got %d",
			rec.Code,
		)
	}

	var got models.ErrorReply

	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if got.Error != "location not found" {
		t.Errorf("unexpected error message: %s", got.Error)
	}
}
