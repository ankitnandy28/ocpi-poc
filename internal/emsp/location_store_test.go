package emsp

import (
	"errors"
	"testing"

	"example.com/ocpi-poc/internal/models"
)

func testOCPIStoreLocation() models.OCPILocation {
	return models.OCPILocation{
		CountryCode: "IN",
		PartyID:     "ABC",
		ID:          "LOC001",
		Publish:     true,
		Name:        "Bengaluru Charging Station",
		Address:     "MG Road",
		City:        "Bengaluru",
		Country:     "IND",
		Coordinates: models.OCPICoordinates{
			Latitude:  "12.9716",
			Longitude: "77.5946",
		},
		TimeZone:    "Asia/Kolkata",
		LastUpdated: "2026-12-23T10:00:00Z",
	}
}

func TestLocationStorePutAndGet(t *testing.T) {
	store := NewLocationStore()

	location := testOCPIStoreLocation()

	if err := store.PutLocation(location); err != nil {
		t.Fatalf("PutLocation() error = %v", err)
	}

	got, exists := store.GetLocation("IN", "ABC", "LOC001")

	if !exists {
		t.Fatal("expected Location to exist")
	}

	if got.Name != location.Name {
		t.Errorf("Name = %q, want %q", got.Name, location.Name)
	}

	if got.City != location.City {
		t.Errorf("City = %q, want %q", got.City, location.City)
	}
}

func TestLocationStorePatchPreservesUnchangedFields(t *testing.T) {
	store := NewLocationStore()

	location := testOCPIStoreLocation()

	if err := store.PutLocation(location); err != nil {
		t.Fatalf("PutLocation() error = %v", err)
	}

	patch := []byte(`{
		"name": "Updated Bengaluru Charging Station",
		"last_updated": "2026-12-23T11:00:00Z"
	}`)

	updated, err := store.PatchLocation("IN", "ABC", "LOC001", patch)
	if err != nil {
		t.Fatalf("PatchLocation() error = %v", err)
	}

	if updated.Name != "Updated Bengaluru Charging Station" {
		t.Errorf("unexpected updated name: %q", updated.Name)
	}

	// Address was not included in PATCH, so it must remain unchanged.
	if updated.Address != location.Address {
		t.Errorf("Address changed unexpectedly: got %q, want %q",
			updated.Address, location.Address)
	}

	if updated.LastUpdated != "2026-12-23T11:00:00Z" {
		t.Errorf("unexpected last_updated: %q", updated.LastUpdated)
	}
}

func TestLocationStorePatchRequiresLastUpdated(t *testing.T) {
	store := NewLocationStore()

	if err := store.PutLocation(testOCPIStoreLocation()); err != nil {
		t.Fatalf("PutLocation() error = %v", err)
	}

	patch := []byte(`{
		"name": "Updated Station"
	}`)

	_, err := store.PatchLocation("IN", "ABC", "LOC001", patch)

	if !errors.Is(err, ErrInvalidLocation) {
		t.Fatalf("expected ErrInvalidLocation, got %v", err)
	}
}

func TestLocationStoreGetMissingLocation(t *testing.T) {
	store := NewLocationStore()

	_, exists := store.GetLocation("IN", "ABC", "UNKNOWN")

	if exists {
		t.Fatal("expected Location not to exist")
	}
}

func TestLocationStorePatchRejectsIdentityChange(t *testing.T) {
	store := NewLocationStore()

	if err := store.PutLocation(testOCPIStoreLocation()); err != nil {
		t.Fatalf("PutLocation() error = %v", err)
	}

	patch := []byte(`{
		"id": "DIFFERENT_ID",
		"last_updated": "2026-12-23T11:00:00Z"
	}`)

	_, err := store.PatchLocation("IN", "ABC", "LOC001", patch)

	if !errors.Is(err, ErrInvalidLocation) {
		t.Fatalf("expected ErrInvalidLocation, got %v", err)
	}
}
