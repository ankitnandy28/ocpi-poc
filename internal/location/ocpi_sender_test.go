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
	e.GET("/ocpi/2.2.1/locations", h.List)
	req := httptest.NewRequest(http.MethodGet, "/ocpi/2.2.1/locations?limit=1", nil)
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
	e.GET("/ocpi/2.2.1/locations", h.List)
	req := httptest.NewRequest(http.MethodGet, "/ocpi/2.2.1/locations?date_from=not-a-date", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestOCPISenderGetObjectEndpoints(t *testing.T) {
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
	e := echo.New()
	h := NewOCPISender(locations)
	base := "/ocpi/2.2.1/locations"
	e.GET(base+"/:location_id", h.GetLocation)
	e.GET(base+"/:location_id/:evse_uid", h.GetEVSE)
	e.GET(base+"/:location_id/:evse_uid/:connector_id", h.GetConnector)
	tests := []struct {
		name       string
		path       string
		wantField  string
		wantValue  string
		decodeData func([]byte) error
	}{
		{
			name:      "Location object",
			path:      base + "/loc01",
			wantField: "id",
			wantValue: "LOC01",
			decodeData: func(data []byte) error {
				var got models.OCPILocation
				if err := json.Unmarshal(data, &got); err != nil {
					return err
				}
				if got.ID != "LOC01" || len(got.EVSEs) != 1 {
					t.Fatalf("unexpected Location object: %+v", got)
				}
				return nil
			},
		},
		{
			name:      "EVSE object",
			path:      base + "/LOC01/evse-001-a",
			wantField: "uid",
			wantValue: "EVSE-001-A",
			decodeData: func(data []byte) error {
				var got models.OCPIEVSE
				if err := json.Unmarshal(data, &got); err != nil {
					return err
				}
				if got.UID != "EVSE-001-A" || len(got.Connectors) != 1 {
					t.Fatalf("unexpected EVSE object: %+v", got)
				}
				return nil
			},
		},
		{
			name:      "Connector object",
			path:      base + "/LOC01/EVSE-001-A/1",
			wantField: "id",
			wantValue: "1",
			decodeData: func(data []byte) error {
				var got models.OCPIConnector
				if err := json.Unmarshal(data, &got); err != nil {
					return err
				}
				if got.ID != "1" || got.MaxElectricPower != 22000 {
					t.Fatalf("unexpected Connector object: %+v", got)
				}
				return nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
			}
			var envelope struct {
				StatusCode int             `json:"status_code"`
				Data       json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			if envelope.StatusCode != StatusSuccess {
				t.Fatalf("OCPI status = %d, want %d", envelope.StatusCode, StatusSuccess)
			}
			if err := tt.decodeData(envelope.Data); err != nil {
				t.Fatal(err)
			}
			var generic map[string]any
			if err := json.Unmarshal(envelope.Data, &generic); err != nil {
				t.Fatal(err)
			}
			if generic[tt.wantField] != tt.wantValue {
				t.Fatalf("data.%s = %v, want %q", tt.wantField, generic[tt.wantField], tt.wantValue)
			}
		})
	}
}
func TestOCPISenderGetObjectNotFoundResponses(t *testing.T) {
	e := echo.New()
	h := NewOCPISender([]models.Location{{
		ID: "LOC01",
		EVSEs: []models.EVSE{{
			UID:        "EVSE-001-A",
			Connectors: []models.Connector{{ID: "1"}},
		}},
	}})
	base := "/ocpi/2.2.1/locations"
	e.GET(base+"/:location_id", h.GetLocation)
	e.GET(base+"/:location_id/:evse_uid", h.GetEVSE)
	e.GET(base+"/:location_id/:evse_uid/:connector_id", h.GetConnector)
	tests := []struct {
		path             string
		wantOCPIStatus   int
		wantStatusString string
	}{
		{path: base + "/UNKNOWN", wantOCPIStatus: ocpiUnknownLocation, wantStatusString: "Location not found"},
		{path: base + "/LOC01/UNKNOWN-EVSE", wantOCPIStatus: ocpiGenericClientError, wantStatusString: "EVSE not found"},
		{path: base + "/LOC01/EVSE-001-A/UNKNOWN-CONNECTOR", wantOCPIStatus: ocpiGenericClientError, wantStatusString: "Connector not found"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("expected 404, got %d: %s", rec.Code, rec.Body.String())
			}
			var response models.OCPIResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != tt.wantOCPIStatus {
				t.Fatalf("OCPI status = %d, want %d", response.StatusCode, tt.wantOCPIStatus)
			}
			if response.StatusMessage != tt.wantStatusString {
				t.Fatalf("status message = %q, want %q", response.StatusMessage, tt.wantStatusString)
			}
		})
	}
}
func TestOCPISenderRejectsInvalidPaginationParameters(t *testing.T) {
	e := echo.New()
	h := NewOCPISender([]models.Location{{ID: "LOC01", LastUpdated: "2025-01-01T00:00:00Z"}})
	e.GET("/ocpi/2.2.1/locations", h.List)
	for _, query := range []string{"offset=-1", "offset=abc", "limit=0", "limit=-1", "limit=abc"} {
		t.Run(query, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/ocpi/2.2.1/locations?"+query, nil)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("query %q: expected HTTP 400, got %d: %s", query, rec.Code, rec.Body.String())
			}
			var response models.OCPIResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != ocpiInvalidParams {
				t.Fatalf("query %q: OCPI status = %d, want %d", query, response.StatusCode, ocpiInvalidParams)
			}
		})
	}
}
