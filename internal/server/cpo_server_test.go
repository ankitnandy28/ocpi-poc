package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
		name       string
		path       string
		wantStatus int
		wantBody   string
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
			name:       "OCPI versions discovery",
			path:       "/ocpi/versions",
			wantStatus: http.StatusOK,
			wantBody:   "2.3.0",
		},
		{
			name:       "OCPI version details discovery",
			path:       "/ocpi/2.3.0",
			wantStatus: http.StatusOK,
			wantBody:   "credentials",
		},
		{
			name:       "OCPI Locations requires token",
			path:       "/ocpi/2.3.0/locations",
			wantStatus: http.StatusUnauthorized,
			wantBody:   "2004",
		},
		{
			name:       "OCPI Credentials requires token",
			path:       "/ocpi/2.3.0/credentials",
			wantStatus: http.StatusUnauthorized,
			wantBody:   "2004",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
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
		})
	}
}
