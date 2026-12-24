package emsp

import (
	"encoding/json"
	"net/http"
	"testing"

	"example.com/ocpi-poc/internal/models"
	"github.com/labstack/echo/v5"
)

// creating parent location and evse, this test supplies the connector
func setupConnectorReceiverTest(t *testing.T) (*echo.Echo, string) {
	t.Helper()
	e := newTestLocationReceiverServer()
	location := testOCPIStoreLocation()

	locationBody, err := json.Marshal(location)
	if err != nil {
		t.Fatalf("marshal Location: %v", err)
	}
	locationPath := "/ocpi/2.2.1/locations/IN/ABC/LOC001"

	locationResponse := performReceiverRequest(
		e,
		http.MethodPut,
		locationPath,
		locationBody,
		true,
		true,
	)
	if locationResponse.Code != http.StatusCreated {
		t.Fatalf(
			"Location PUT failed: %s",
			locationResponse.Body.String(),
		)
	}

	// remove seeded Connectors so the test controls the exact starting state
	evse := testOCPIEVSE()
	evse.Connectors = nil
	evseBody, err := json.Marshal(evse)
	if err != nil {
		t.Fatalf("marshal EVSE: %v", err)
	}
	evsePath := locationPath + "/EVSE001"
	evseResponse := performReceiverRequest(
		e,
		http.MethodPut,
		evsePath,
		evseBody,
		true,
		true,
	)
	if evseResponse.Code != http.StatusCreated {
		t.Fatalf(
			"EVSE PUT failed: %s",
			evseResponse.Body.String(),
		)
	}

	return e, evsePath
}
func TestLocationReceiverPutAndGetConnector(t *testing.T) {
	e, evsePath := setupConnectorReceiverTest(t)

	connector := testOCPIConnector()

	body, err := json.Marshal(connector)
	if err != nil {
		t.Fatalf("marshal Connector: %v", err)
	}
	connectorPath := evsePath + "/1"
	putResponse := performReceiverRequest(
		e,
		http.MethodPut,
		connectorPath,
		body,
		true,
		true,
	)
	if putResponse.Code != http.StatusCreated {
		t.Fatalf(
			"Connector PUT status = %d, want %d. Body: %s",
			putResponse.Code,
			http.StatusCreated,
			putResponse.Body.String(),
		)
	}
	getResponse := performReceiverRequest(
		e,
		http.MethodGet,
		connectorPath,
		nil,
		true,
		true,
	)
	if getResponse.Code != http.StatusOK {
		t.Fatalf(
			"Connector GET status = %d, want %d. Body: %s",
			getResponse.Code,
			http.StatusOK,
			getResponse.Body.String(),
		)
	}
	var result struct {
		StatusCode int                  `json:"status_code"`
		Data       models.OCPIConnector `json:"data"`
	}
	if err := json.Unmarshal(getResponse.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode Connector response: %v", err)
	}
	if result.StatusCode != ocpiSuccessCode {
		t.Errorf(
			"OCPI status = %d, want %d",
			result.StatusCode,
			ocpiSuccessCode,
		)
	}
	if result.Data.ID != connector.ID {
		t.Errorf("Connector ID = %q, want %q", result.Data.ID, connector.ID)
	}
	if result.Data.MaxAmperage != connector.MaxAmperage {
		t.Errorf(
			"MaxAmperage = %d, want %d",
			result.Data.MaxAmperage,
			connector.MaxAmperage,
		)
	}
}

func TestLocationReceiverPatchConnector(t *testing.T) {
	e, evsePath := setupConnectorReceiverTest(t)

	connector := testOCPIConnector()
	body, err := json.Marshal(connector)
	if err != nil {
		t.Fatalf("marshal Connector: %v", err)
	}
	connectorPath := evsePath + "/1"
	putResponse := performReceiverRequest(
		e,
		http.MethodPut,
		connectorPath,
		body,
		true,
		true,
	)
	if putResponse.Code != http.StatusCreated {
		t.Fatalf("Connector PUT failed: %s", putResponse.Body.String())
	}

	patch := []byte(`{
		"max_amperage": 16,
		"last_updated": "2026-12-23T12:00:00Z"
	}`)

	patchResponse := performReceiverRequest(
		e,
		http.MethodPatch,
		connectorPath,
		patch,
		true,
		true,
	)

	if patchResponse.Code != http.StatusOK {
		t.Fatalf(
			"Connector PATCH status = %d, want %d. Body: %s",
			patchResponse.Code,
			http.StatusOK,
			patchResponse.Body.String(),
		)
	}
	// i check that connector was stored with expected fields
	getConnectorResponse := performReceiverRequest(
		e,
		http.MethodGet,
		connectorPath,
		nil,
		true,
		true,
	)
	var connectorResult struct {
		Data models.OCPIConnector `json:"data"`
	}
	if err := json.Unmarshal(
		getConnectorResponse.Body.Bytes(),
		&connectorResult,
	); err != nil {
		t.Fatalf("decode Connector: %v", err)
	}
	if connectorResult.Data.MaxAmperage != 16 {
		t.Errorf(
			"MaxAmperage = %d, want 16",
			connectorResult.Data.MaxAmperage,
		)
	}
	// checking the parent evse timestamp
	getEVSEResponse := performReceiverRequest(
		e,
		http.MethodGet,
		evsePath,
		nil,
		true,
		true,
	)
	var evseResult struct {
		Data models.OCPIEVSE `json:"data"`
	}
	if err := json.Unmarshal(
		getEVSEResponse.Body.Bytes(),
		&evseResult,
	); err != nil {
		t.Fatalf("decode EVSE: %v", err)
	}
	expectedTimestamp := "2026-12-23T12:00:00Z"
	if evseResult.Data.LastUpdated != expectedTimestamp {
		t.Errorf(
			"EVSE timestamp = %q, want %q",
			evseResult.Data.LastUpdated,
			expectedTimestamp,
		)
	}

	// check that parent Location timestamp was updated
	locationPath := "/ocpi/2.2.1/locations/IN/ABC/LOC001"
	getLocationResponse := performReceiverRequest(
		e,
		http.MethodGet,
		locationPath,
		nil,
		true,
		true,
	)
	var locationResult struct {
		Data models.OCPILocation `json:"data"`
	}
	if err := json.Unmarshal(
		getLocationResponse.Body.Bytes(),
		&locationResult,
	); err != nil {
		t.Fatalf("decode Location: %v", err)
	}
	if locationResult.Data.LastUpdated != expectedTimestamp {
		t.Errorf(
			"Location timestamp = %q, want %q",
			locationResult.Data.LastUpdated,
			expectedTimestamp,
		)
	}
}

func TestLocationReceiverConnectorRejectsIDMismatch(t *testing.T) {
	e, evsePath := setupConnectorReceiverTest(t)
	connector := testOCPIConnector()
	body, err := json.Marshal(connector)
	if err != nil {
		t.Fatalf("marshal Connector: %v", err)
	}
	// url says connector 2, body says connector 1.
	response := performReceiverRequest(
		e,
		http.MethodPut,
		evsePath+"/2",
		body,
		true,
		true,
	)
	if response.Code != http.StatusBadRequest {
		t.Fatalf(
			"status = %d, want %d. Body: %s",
			response.Code,
			http.StatusBadRequest,
			response.Body.String(),
		)
	}
}

func TestLocationReceiverConnectorRequiresParentEVSE(t *testing.T) {
	e := newTestLocationReceiverServer()
	location := testOCPIStoreLocation()
	body, err := json.Marshal(location)
	if err != nil {
		t.Fatalf("marshal Location: %v", err)
	}
	locationPath := "/ocpi/2.2.1/locations/IN/ABC/LOC001"
	response := performReceiverRequest(
		e,
		http.MethodPut,
		locationPath,
		body,
		true,
		true,
	)
	if response.Code != http.StatusCreated {
		t.Fatalf("Location PUT failed: %s", response.Body.String())
	}
	connector := testOCPIConnector()
	connectorBody, err := json.Marshal(connector)
	if err != nil {
		t.Fatalf("marshal Connector: %v", err)
	}
	// connector cannot be created when its parent evse is missing
	connectorPath := locationPath + "/UNKNOWN_EVSE/1"
	connectorResponse := performReceiverRequest(
		e,
		http.MethodPut,
		connectorPath,
		connectorBody,
		true,
		true,
	)
	if connectorResponse.Code != http.StatusNotFound {
		t.Fatalf(
			"status = %d, want %d. Body: %s",
			connectorResponse.Code,
			http.StatusNotFound,
			connectorResponse.Body.String(),
		)
	}
}
