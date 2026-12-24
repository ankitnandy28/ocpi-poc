package emsp

import (
	"context"
	"testing"

	"example.com/ocpi-poc/internal/models"
)

type fakeLocationPersistence struct {
	locations map[string]models.OCPILocation
}

func newFakeLocationPersistence() *fakeLocationPersistence {
	return &fakeLocationPersistence{locations: make(map[string]models.OCPILocation)}
}
func (f *fakeLocationPersistence) LoadEMSPLocations(context.Context) ([]models.OCPILocation, error) {
	out := make([]models.OCPILocation, 0, len(f.locations))
	for _, location := range f.locations {
		out = append(out, cloneLocation(location))
	}
	return out, nil
}
func (f *fakeLocationPersistence) UpsertEMSPLocation(_ context.Context, location models.OCPILocation) error {
	f.locations[locationKey(location.CountryCode, location.PartyID, location.ID)] = cloneLocation(location)
	return nil
}
func TestPersistentLocationStoreRestoresAndWritesLocations(t *testing.T) {
	persistence := newFakeLocationPersistence()
	seed := models.OCPILocation{
		CountryCode: "IN",
		PartyID:     "DEM",
		ID:          "LOC-PERSIST-1",
		LastUpdated: "2025-01-01T00:00:00Z",
		EVSEs: []models.OCPIEVSE{{
			UID:         "EVSE-1",
			Status:      "AVAILABLE",
			LastUpdated: "2025-01-01T00:00:00Z",
			Connectors: []models.OCPIConnector{{
				ID:          "1",
				Standard:    "IEC_62196_T2",
				Format:      "SOCKET",
				PowerType:   "AC_3_PHASE",
				LastUpdated: "2025-01-01T00:00:00Z",
			}},
		}},
	}
	persistence.locations[locationKey(seed.CountryCode, seed.PartyID, seed.ID)] = seed

	store, err := NewPersistentLocationStore(context.Background(), persistence)
	if err != nil {
		t.Fatalf("NewPersistentLocationStore returned error: %v", err)
	}
	if store.Count() != 1 {
		t.Fatalf("expected one restored location, got %d", store.Count())
	}
	if _, ok := store.GetLocation("IN", "DEM", "LOC-PERSIST-1"); !ok {
		t.Fatal("expected persisted location to be restored")
	}
	newLocation := models.OCPILocation{
		CountryCode: "IN",
		PartyID:     "DEM",
		ID:          "LOC-PERSIST-2",
		LastUpdated: "2025-01-02T00:00:00Z",
	}
	if err := store.PutLocation(newLocation); err != nil {
		t.Fatalf("PutLocation returned error: %v", err)
	}
	if _, exists := persistence.locations[locationKey("IN", "DEM", "LOC-PERSIST-2")]; !exists {
		t.Fatal("expected PutLocation to write through to persistence")
	}
}

func TestPersistentLocationStoreRequiresPersistence(t *testing.T) {
	if _, err := NewPersistentLocationStore(context.Background(), nil); err == nil {
		t.Fatal("expected nil persistence to be rejected")
	}
}
