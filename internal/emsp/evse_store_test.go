package emsp

import (
	"errors"
	"testing"

	"example.com/ocpi-poc/internal/models"
)

func testOCPIEVSE() models.OCPIEVSE {
	return models.OCPIEVSE{
		UID:         "EVSE001",
		Status:      "AVAILABLE",
		LastUpdated: "2026-12-23T10:00:00Z",
		Connectors: []models.OCPIConnector{
			{
				ID:               "1",
				Standard:         "IEC_62196_T2",
				Format:           "CABLE",
				PowerType:        "AC_3_PHASE",
				MaxVoltage:       400,
				MaxAmperage:      32,
				MaxElectricPower: 22000,
				LastUpdated:      "2026-12-23T10:00:00Z",
			},
		},
	}
}

func TestLocationStorePutAndGetEVSE(t *testing.T) {
	store := NewLocationStore()
	location := testOCPIStoreLocation()
	if err := store.PutLocation(location); err != nil {
		t.Fatalf("PutLocation() error = %v", err)
	}
	evse := testOCPIEVSE()

	created, err := store.PutEVSE("IN", "ABC", "LOC001", evse)
	if err != nil {
		t.Fatalf("PutEVSE() error = %v", err)
	}
	if !created {
		t.Fatal("expected a newly created EVSE")
	}
	got, exists := store.GetEVSE("IN", "ABC", "LOC001", "EVSE001")
	if !exists {
		t.Fatal("expected EVSE to exist")
	}
	if got.UID != evse.UID {
		t.Errorf("UID = %q, want %q", got.UID, evse.UID)
	}
	if got.Status != evse.Status {
		t.Errorf("Status = %q, want %q", got.Status, evse.Status)
	}
	if len(got.Connectors) != 1 {
		t.Fatalf("Connector count = %d, want 1", len(got.Connectors))
	}
}

func TestLocationStorePutEVSEUpdatesParentTimestamp(t *testing.T) {
	store := NewLocationStore()
	if err := store.PutLocation(testOCPIStoreLocation()); err != nil {
		t.Fatalf("PutLocation() error = %v", err)
	}
	evse := testOCPIEVSE()

	_, err := store.PutEVSE("IN", "ABC", "LOC001", evse)
	if err != nil {
		t.Fatalf("PutEVSE() error = %v", err)
	}
	updatedLocation, exists := store.GetLocation("IN", "ABC", "LOC001")

	if !exists {
		t.Fatal("expected parent Location to exist")
	}
	if updatedLocation.LastUpdated != evse.LastUpdated {
		t.Errorf(
			"parent last_updated = %q, want %q",
			updatedLocation.LastUpdated,
			evse.LastUpdated,
		)
	}
}

func TestLocationStorePutEVSEReplacesExisting(t *testing.T) {
	store := NewLocationStore()
	if err := store.PutLocation(testOCPIStoreLocation()); err != nil {
		t.Fatalf("PutLocation() error = %v", err)
	}
	evse := testOCPIEVSE()
	created, err := store.PutEVSE("IN", "ABC", "LOC001", evse)
	if err != nil {
		t.Fatalf("initial PutEVSE() error = %v", err)
	}
	if !created {
		t.Fatal("expected initial EVSE to be created")
	}
	evse.Status = "CHARGING"
	evse.LastUpdated = "2026-12-23T11:00:00Z"

	created, err = store.PutEVSE("IN", "ABC", "LOC001", evse)
	if err != nil {
		t.Fatalf("replacement PutEVSE() error = %v", err)
	}
	if created {
		t.Fatal("expected existing EVSE to be replaced, not created")
	}

	got, exists := store.GetEVSE("IN", "ABC", "LOC001", "EVSE001")

	if !exists {
		t.Fatal("expected EVSE to exist")
	}
	if got.Status != "CHARGING" {
		t.Errorf("Status = %q, want CHARGING", got.Status)
	}
}

func TestLocationStorePatchEVSEPreservesUnchangedFields(t *testing.T) {
	store := NewLocationStore()
	if err := store.PutLocation(testOCPIStoreLocation()); err != nil {
		t.Fatalf("PutLocation() error = %v", err)
	}
	evse := testOCPIEVSE()
	if _, err := store.PutEVSE("IN", "ABC", "LOC001", evse); err != nil {
		t.Fatalf("PutEVSE() error = %v", err)
	}
	patch := []byte(`{
		"status": "CHARGING",
		"last_updated": "2026-12-23T12:00:00Z"
	}`)

	updated, err := store.PatchEVSE(
		"IN",
		"ABC",
		"LOC001",
		"EVSE001",
		patch,
	)

	if err != nil {
		t.Fatalf("PatchEVSE() error = %v", err)
	}
	if updated.Status != "CHARGING" {
		t.Errorf("Status = %q, want CHARGING", updated.Status)
	}
	if updated.Connectors[0].ID != evse.Connectors[0].ID {
		t.Error("PATCH unexpectedly changed the Connector")
	}
	location, exists := store.GetLocation("IN", "ABC", "LOC001")
	if !exists {
		t.Fatal("expected parent Location to exist")
	}
	if location.LastUpdated != updated.LastUpdated {
		t.Errorf(
			"parent timestamp = %q, want %q",
			location.LastUpdated,
			updated.LastUpdated,
		)
	}
}

func TestLocationStorePatchEVSERequiresLastUpdated(t *testing.T) {
	store := NewLocationStore()
	if err := store.PutLocation(testOCPIStoreLocation()); err != nil {
		t.Fatalf("PutLocation() error = %v", err)
	}
	if _, err := store.PutEVSE("IN", "ABC", "LOC001", testOCPIEVSE()); err != nil {
		t.Fatalf("PutEVSE() error = %v", err)
	}
	patch := []byte(`{
		"status": "CHARGING"
	}`)
	_, err := store.PatchEVSE(
		"IN",
		"ABC",
		"LOC001",
		"EVSE001",
		patch,
	)
	if !errors.Is(err, ErrInvalidLocation) {
		t.Fatalf("expected ErrInvalidLocation, got %v", err)
	}
}

func TestLocationStorePatchEVSERejectsUIDChange(t *testing.T) {
	store := NewLocationStore()
	if err := store.PutLocation(testOCPIStoreLocation()); err != nil {
		t.Fatalf("PutLocation() error = %v", err)
	}
	if _, err := store.PutEVSE("IN", "ABC", "LOC001", testOCPIEVSE()); err != nil {
		t.Fatalf("PutEVSE() error = %v", err)
	}
	patch := []byte(`{
		"uid": "DIFFERENT_EVSE",
		"last_updated": "2026-12-23T12:00:00Z"
	}`)
	_, err := store.PatchEVSE(
		"IN",
		"ABC",
		"LOC001",
		"EVSE001",
		patch,
	)
	if !errors.Is(err, ErrInvalidLocation) {
		t.Fatalf("expected ErrInvalidLocation, got %v", err)
	}
}

func TestLocationStoreGetEVSEFromMissingLocation(t *testing.T) {
	store := NewLocationStore()
	_, exists := store.GetEVSE("IN", "ABC", "UNKNOWN", "EVSE001")
	if exists {
		t.Fatal("expected EVSE not to exist")
	}
}

func TestLocationStorePutEVSERequiresParentLocation(t *testing.T) {
	store := NewLocationStore()
	_, err := store.PutEVSE("IN", "ABC", "UNKNOWN", testOCPIEVSE())
	if !errors.Is(err, ErrLocationNotFound) {
		t.Fatalf("expected ErrLocationNotFound, got %v", err)
	}
}
