package location

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/ocpi-poc/internal/models"
	"github.com/labstack/echo/v5"
)

func TestOCPISenderReturnsAuthenticatedPagedLocations(t *testing.T) {
	locations := []models.Location{
		{ID: "LOC01", Name: "One", Country: "IND", Latitude: 12.9, Longitude: 77.5, LastUpdated: "2025-01-01T00:00:00Z"},
		{ID: "LOC02", Name: "Two", Country: "IND", Latitude: 12.91, Longitude: 77.51, LastUpdated: "2025-01-02T00:00:00Z"},
	}
	e := echo.New()
	h := NewOCPISender(locations)
	e.GET("/ocpi/2.3.0/locations", h.List)

	req := httptest.NewRequest(http.MethodGet, "/ocpi/2.3.0/locations?limit=1", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Total-Count"); got != "2" {
		t.Fatalf("X-Total-Count = %q, want 2", got)
	}
	if !strings.Contains(rec.Header().Get("Link"), `rel="next"`) {
		t.Fatalf("expected next pagination link, got %q", rec.Header().Get("Link"))
	}
	var response models.OCPIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 1000 {
		t.Fatalf("OCPI status = %d, want 1000", response.StatusCode)
	}
}

func TestOCPISenderRejectsInvalidDate(t *testing.T) {
	e := echo.New()
	h := NewOCPISender(nil)
	e.GET("/ocpi/2.3.0/locations", h.List)
	req := httptest.NewRequest(http.MethodGet, "/ocpi/2.3.0/locations?date_from=not-a-date", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
}
