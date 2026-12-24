package emsp

import (
	"errors"
	"testing"

	"example.com/ocpi-poc/internal/models"
)

func testOCPIConnector() models.OCPIConnector {
	return models.OCPIConnector{
		ID:               "1",
		Standard:         "IEC_62196_T2",
		Format:           "CABLE",
		PowerType:        "AC_3_PHASE",
		MaxVoltage:       400,
		MaxAmperage:      32,
		MaxElectricPower: 22000,
		LastUpdated:      "2026-12-23T10:00:00Z",
	}
}

func setupConnectorTestStore(t *testing.T) *LocationStore {
	t.Helper()
	store := NewLocationStore()
	if err := store.PutLocation(testOCPIStoreLocation()); err != nil {
		t.Fatalf("PutLocation() error = %v", err)
	}
	// create parent evse without Connectors so the store test controls the child data. Connector tests will insert their own connectors
	evse := testOCPIEVSE()
	evse.Connectors = nil
	if _, err := store.PutEVSE(
		"IN",
		"ABC",
		"LOC001",
		evse,
	); err != nil {
		t.Fatalf("PutEVSE() error = %v", err)
	}
	return store
}

func TestLocationStorePutAndGetConnector(t *testing.T) {
	store := setupConnectorTestStore(t)
	connector := testOCPIConnector()
	created, err := store.PutConnector(
		"IN", "ABC", "LOC001", "EVSE001", connector,
	)
	if err != nil {
		t.Fatalf("PutConnector() error = %v", err)
	}
	if !created {
		t.Fatal("expected a newly created Connector")
	}
	got, exists := store.GetConnector(
		"IN", "ABC", "LOC001", "EVSE001", "1",
	)
	if !exists {
		t.Fatal("expected Connector to exist")
	}
	if got.ID != connector.ID {
		t.Errorf("ID = %q, want %q", got.ID, connector.ID)
	}
	if got.Standard != connector.Standard {
		t.Errorf("Standard = %q, want %q", got.Standard, connector.Standard)
	}
}

func TestLocationStorePutConnectorUpdatesParentTimestamps(t *testing.T) {
	store := setupConnectorTestStore(t)
	connector := testOCPIConnector()
	if _, err := store.PutConnector(
		"IN", "ABC", "LOC001", "EVSE001", connector,
	); err != nil {
		t.Fatalf("PutConnector() error = %v", err)
	}
	expectedTimestamp := connector.LastUpdated
	evse, exists := store.GetEVSE(
		"IN", "ABC", "LOC001", "EVSE001",
	)
	if !exists {
		t.Fatal("expected EVSE to exist")
	}
	if evse.LastUpdated != expectedTimestamp {
		t.Errorf(
			"EVSE timestamp = %q, want %q",
			evse.LastUpdated,
			expectedTimestamp,
		)
	}
	location, exists := store.GetLocation("IN", "ABC", "LOC001")
	if !exists {
		t.Fatal("expected Location to exist")
	}
	if location.LastUpdated != expectedTimestamp {
		t.Errorf(
			"Location timestamp = %q, want %q",
			location.LastUpdated,
			expectedTimestamp,
		)
	}
}

func TestLocationStorePutConnectorReplacesExisting(t *testing.T) {
	store := setupConnectorTestStore(t)
	connector := testOCPIConnector()
	created, err := store.PutConnector(
		"IN", "ABC", "LOC001", "EVSE001", connector,
	)
	if err != nil {
		t.Fatalf("initial PutConnector() error = %v", err)
	}
	if !created {
		t.Fatal("expected initial Connector to be created")
	}
	connector.MaxAmperage = 16
	connector.LastUpdated = "2026-12-23T11:00:00Z"
	created, err = store.PutConnector(
		"IN", "ABC", "LOC001", "EVSE001", connector,
	)
	if err != nil {
		t.Fatalf("replacement PutConnector() error = %v", err)
	}
	if created {
		t.Fatal("expected existing Connector to be replaced")
	}
	got, exists := store.GetConnector(
		"IN", "ABC", "LOC001", "EVSE001", "1",
	)
	if !exists {
		t.Fatal("expected Connector to exist")
	}
	if got.MaxAmperage != 16 {
		t.Errorf("MaxAmperage = %d, want 16", got.MaxAmperage)
	}
}

func TestLocationStorePatchConnectorPreservesUnchangedFields(t *testing.T) {
	store := setupConnectorTestStore(t)
	connector := testOCPIConnector()
	if _, err := store.PutConnector(
		"IN", "ABC", "LOC001", "EVSE001", connector,
	); err != nil {
		t.Fatalf("PutConnector() error = %v", err)
	}
	patch := []byte(`{
		"max_amperage": 16,
		"last_updated": "2026-12-23T12:00:00Z"
	}`)
	updated, err := store.PatchConnector(
		"IN",
		"ABC",
		"LOC001",
		"EVSE001",
		"1",
		patch,
	)
	if err != nil {
		t.Fatalf("PatchConnector() error = %v", err)
	}
	if updated.MaxAmperage != 16 {
		t.Errorf("MaxAmperage = %d, want 16", updated.MaxAmperage)
	}

	if updated.Standard != connector.Standard {
		t.Errorf("Standard unexpectedly changed: %q", updated.Standard)
	}
	if updated.MaxVoltage != connector.MaxVoltage {
		t.Errorf(
			"MaxVoltage unexpectedly changed: %d",
			updated.MaxVoltage,
		)
	}
}

func TestLocationStorePatchConnectorUpdatesParentTimestamps(t *testing.T) {
	store := setupConnectorTestStore(t)
	if _, err := store.PutConnector(
		"IN", "ABC", "LOC001", "EVSE001", testOCPIConnector(),
	); err != nil {
		t.Fatalf("PutConnector() error = %v", err)
	}
	patch := []byte(`{
		"max_amperage": 16,
		"last_updated": "2026-12-23T12:00:00Z"
	}`)
	updated, err := store.PatchConnector(
		"IN",
		"ABC",
		"LOC001",
		"EVSE001",
		"1",
		patch,
	)
	if err != nil {
		t.Fatalf("PatchConnector() error = %v", err)
	}
	evse, exists := store.GetEVSE(
		"IN", "ABC", "LOC001", "EVSE001",
	)
	if !exists {
		t.Fatal("expected EVSE to exist")
	}
	location, exists := store.GetLocation("IN", "ABC", "LOC001")

	if !exists {
		t.Fatal("expected Location to exist")
	}
	if evse.LastUpdated != updated.LastUpdated {
		t.Errorf("EVSE timestamp was not updated")
	}
	if location.LastUpdated != updated.LastUpdated {
		t.Errorf("Location timestamp was not updated")
	}
}

func TestLocationStorePatchConnectorRequiresLastUpdated(t *testing.T) {
	store := setupConnectorTestStore(t)
	if _, err := store.PutConnector(
		"IN", "ABC", "LOC001", "EVSE001", testOCPIConnector(),
	); err != nil {
		t.Fatalf("PutConnector() error = %v", err)
	}
	patch := []byte(`{
		"max_amperage": 16
	}`)
	_, err := store.PatchConnector(
		"IN",
		"ABC",
		"LOC001",
		"EVSE001",
		"1",
		patch,
	)
	if !errors.Is(err, ErrInvalidLocation) {
		t.Fatalf("expected ErrInvalidLocation, got %v", err)
	}
}
func TestLocationStorePatchConnectorRejectsIDChange(t *testing.T) {
	store := setupConnectorTestStore(t)
	if _, err := store.PutConnector(
		"IN", "ABC", "LOC001", "EVSE001", testOCPIConnector(),
	); err != nil {
		t.Fatalf("PutConnector() error = %v", err)
	}
	patch := []byte(`{
		"id": "DIFFERENT_ID",
		"last_updated": "2026-12-23T12:00:00Z"
	}`)
	_, err := store.PatchConnector(
		"IN",
		"ABC",
		"LOC001",
		"EVSE001",
		"1",
		patch,
	)
	if !errors.Is(err, ErrInvalidLocation) {
		t.Fatalf("expected ErrInvalidLocation, got %v", err)
	}
}

func TestLocationStorePutConnectorRequiresParentEVSE(t *testing.T) {
	store := NewLocationStore()
	if err := store.PutLocation(testOCPIStoreLocation()); err != nil {
		t.Fatalf("PutLocation() error = %v", err)
	}
	_, err := store.PutConnector(
		"IN", "ABC", "LOC001", "UNKNOWN_EVSE", testOCPIConnector(),
	)

	if !errors.Is(err, ErrEVSENotFound) {
		t.Fatalf("expected ErrEVSENotFound, got %v", err)
	}
}

func TestLocationStorePatchConnectorRequiresExistingConnector(t *testing.T) {
	store := setupConnectorTestStore(t)
	_, err := store.PatchConnector(
		"IN",
		"ABC",
		"LOC001",
		"EVSE001",
		"UNKNOWN_CONNECTOR",
		[]byte(`{"last_updated":"2026-12-23T12:00:00Z"}`),
	)
	if !errors.Is(err, ErrConnectorNotFound) {
		t.Fatalf("expected ErrConnectorNotFound, got %v", err)
	}
}
