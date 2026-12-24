package emsp

import (
	"encoding/json"
	"net/http"
	"testing"

	"example.com/ocpi-poc/internal/models"
)

func TestLocationReceiverPutAndGetEVSE(t *testing.T) {
	e := newTestLocationReceiverServer()
	// creating parent Location required by evse route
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
	// now create the evse
	evse := testOCPIEVSE()
	evseBody, err := json.Marshal(evse)
	if err != nil {
		t.Fatalf("marshal EVSE: %v", err)
	}
	evsePath := locationPath + "/EVSE001"
	putResponse := performReceiverRequest(
		e,
		http.MethodPut,
		evsePath,
		evseBody,
		true,
		true,
	)
	if putResponse.Code != http.StatusCreated {
		t.Fatalf(
			"EVSE PUT status = %d, want %d. Body: %s",
			putResponse.Code,
			http.StatusCreated,
			putResponse.Body.String(),
		)
	}
	// giving evse through its nested ocpi resource path
	getResponse := performReceiverRequest(
		e,
		http.MethodGet,
		evsePath,
		nil,
		true,
		true,
	)
	if getResponse.Code != http.StatusOK {
		t.Fatalf(
			"EVSE GET status = %d, want %d. Body: %s",
			getResponse.Code,
			http.StatusOK,
			getResponse.Body.String(),
		)
	}
	var result struct {
		StatusCode int             `json:"status_code"`
		Data       models.OCPIEVSE `json:"data"`
	}
	if err := json.Unmarshal(getResponse.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode EVSE response: %v", err)
	}
	if result.StatusCode != ocpiSuccessCode {
		t.Errorf("OCPI status = %d, want %d", result.StatusCode, ocpiSuccessCode)
	}
	if result.Data.UID != evse.UID {
		t.Errorf("EVSE UID = %q, want %q", result.Data.UID, evse.UID)
	}
	if len(result.Data.Connectors) != 1 {
		t.Errorf("Connector count = %d, want 1", len(result.Data.Connectors))
	}
}

func TestLocationReceiverPatchEVSEUpdatesParentTimestamp(t *testing.T) {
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
		t.Fatalf("Location PUT failed: %s", locationResponse.Body.String())
	}
	evse := testOCPIEVSE()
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
		t.Fatalf("EVSE PUT failed: %s", evseResponse.Body.String())
	}
	// Update the EVSE and verify the receiver accepts the new representation.
	patch := []byte(`{
		"status": "CHARGING",
		"last_updated": "2026-12-23T12:00:00Z"
	}`)
	patchResponse := performReceiverRequest(
		e,
		http.MethodPatch,
		evsePath,
		patch,
		true,
		true,
	)
	if patchResponse.Code != http.StatusOK {
		t.Fatalf(
			"EVSE PATCH failed: %d, %s",
			patchResponse.Code,
			patchResponse.Body.String(),
		)
	}
	//checking updated evse fields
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
	if err := json.Unmarshal(getEVSEResponse.Body.Bytes(), &evseResult); err != nil {
		t.Fatalf("decode EVSE: %v", err)
	}
	if evseResult.Data.Status != "CHARGING" {
		t.Errorf("EVSE status = %q, want CHARGING", evseResult.Data.Status)
	}
	// verifing that parent location timestamp changed with evse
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
	if err := json.Unmarshal(getLocationResponse.Body.Bytes(), &locationResult); err != nil {
		t.Fatalf("decode Location: %v", err)
	}
	expectedTimestamp := "2026-12-23T12:00:00Z"

	if locationResult.Data.LastUpdated != expectedTimestamp {
		t.Errorf(
			"parent Location last_updated = %q, want %q",
			locationResult.Data.LastUpdated,
			expectedTimestamp,
		)
	}
}

func TestLocationReceiverEVSERejectsUIDMismatch(t *testing.T) {
	e := newTestLocationReceiverServer()
	location := testOCPIStoreLocation()
	locationBody, err := json.Marshal(location)
	if err != nil {
		t.Fatalf("marshal Location: %v", err)
	}
	locationPath := "/ocpi/2.2.1/locations/IN/ABC/LOC001"
	response := performReceiverRequest(
		e,
		http.MethodPut,
		locationPath,
		locationBody,
		true,
		true,
	)
	if response.Code != http.StatusCreated {
		t.Fatalf("Location PUT failed: %s", response.Body.String())
	}
	evse := testOCPIEVSE()
	evseBody, err := json.Marshal(evse)
	if err != nil {
		t.Fatalf("marshal EVSE: %v", err)
	}
	// url identifies EVSE002, but body attempts to change its uid to EEVSE001.
	evsePath := locationPath + "/EVSE002"
	evseResponse := performReceiverRequest(
		e,
		http.MethodPut,
		evsePath,
		evseBody,
		true,
		true,
	)
	if evseResponse.Code != http.StatusBadRequest {
		t.Fatalf(
			"status = %d, want %d. Body: %s",
			evseResponse.Code,
			http.StatusBadRequest,
			evseResponse.Body.String(),
		)
	}
}

func TestLocationReceiverEVSERequiresParentLocation(t *testing.T) {
	e := newTestLocationReceiverServer()
	evse := testOCPIEVSE()
	evseBody, err := json.Marshal(evse)
	if err != nil {
		t.Fatalf("marshal EVSE: %v", err)
	}
	response := performReceiverRequest(
		e,
		http.MethodPut,
		"/ocpi/2.2.1/locations/IN/ABC/UNKNOWN/EVSE001",
		evseBody,
		true,
		true,
	)
	if response.Code != http.StatusNotFound {
		t.Fatalf(
			"status = %d, want %d. Body: %s",
			response.Code,
			http.StatusNotFound,
			response.Body.String(),
		)
	}
}
